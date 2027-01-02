package corpus_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/jobs/corpus"
	"github.com/st-mich43l/apexvoid-refault/internal/jobs/extract"
)

func open(t *testing.T) (*corpus.Store, string) {
	t.Helper()
	rules, err := extract.LoadTitles(refault.TitleRules, []string{"devops", "sre", "platform", "voice", "architect"})
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(t.TempDir(), "jobs")
	store, err := corpus.Open(home, rules)
	if err != nil {
		t.Fatal(err)
	}
	return store, home
}

func day(d int) time.Time { return time.Date(2027, 1, d, 0, 0, 0, 0, time.UTC) }

// Every ad here is invented, for companies that do not exist.
func ad(sourceID, place string) corpus.Ad {
	return corpus.Ad{
		Source: "lever", Board: "lanternfreight", SourceID: sourceID, Employer: "Lantern Freight",
		Title: "DevOps Engineer", Locations: []corpus.Location{{Name: place}},
		Text: "Requirements\n- Linux\n- Docker",
	}
}

func save(t *testing.T, store *corpus.Store, a corpus.Ad, on time.Time) corpus.Result {
	t.Helper()
	result, err := store.Save(a, on)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func ads(t *testing.T, store *corpus.Store) []corpus.Ad {
	t.Helper()
	list, err := store.Ads()
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestOnlyTheOwnerCanRead(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no such modes")
	}
	store, home := open(t)
	save(t, store, ad("1", "Hanoi"), day(1))
	for path, want := range map[string]os.FileMode{
		home: 0o700, filepath.Join(home, "ads"): 0o700,
		filepath.Join(home, "ads", ads(t, store)[0].ID+".json"): 0o600,
	} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s has mode %o, want %o", path, got, want)
		}
	}
}

func TestSameIDIsAnUpdate(t *testing.T) {
	store, _ := open(t)
	if got := save(t, store, ad("1", "Hanoi"), day(1)); got != corpus.New {
		t.Fatalf("first save: %v", got)
	}
	if got := save(t, store, ad("1", "Hanoi"), day(3)); got != corpus.Unchanged {
		t.Fatalf("second save: %v", got)
	}
	changed := ad("1", "Hanoi")
	changed.Text += "\n- Kubernetes"
	if got := save(t, store, changed, day(5)); got != corpus.Updated {
		t.Fatalf("changed: %v", got)
	}
	list := ads(t, store)
	if len(list) != 1 || list[0].FirstSeen != "2027-01-01" || list[0].LastSeen != "2027-01-05" || !strings.Contains(list[0].Text, "Kubernetes") {
		t.Fatalf("got %+v", list)
	}
	if list[0].Locations[0].Region != extract.Vietnam {
		t.Errorf("region %q", list[0].Locations[0].Region)
	}
}

func TestOneAdInSeveralCities(t *testing.T) {
	store, _ := open(t)
	save(t, store, ad("1", "Hanoi"), day(1))
	copied := ad("2", "Remote - APAC")
	copied.Employer, copied.Text = "Lantern Freight Ltd.", "requirements\n-  linux\n- docker"
	save(t, store, copied, day(2))
	other := ad("3", "Hanoi")
	other.Employer = "Quillstone Labs" // The same words from somebody else are another ad.
	save(t, store, other, day(2))

	list := ads(t, store)
	if len(list) != 2 {
		t.Fatalf("got %d ads", len(list))
	}
	var both corpus.Ad
	for _, a := range list {
		if len(a.Same) == 2 {
			both = a
		}
	}
	if len(both.Locations) != 2 || both.Locations[0].Region != extract.Vietnam || both.Locations[1].Region != extract.AsiaRemote {
		t.Fatalf("got %+v", both)
	}
	// Removing it removes its copies.
	n, err := store.Remove(both.Same[1])
	if err != nil || n != 2 || len(ads(t, store)) != 1 {
		t.Fatalf("removed %d, %v", n, err)
	}
	if _, err := store.Remove("nothing"); err == nil {
		t.Error("removing an unknown ad passed")
	}
}

func TestPrune(t *testing.T) {
	store, _ := open(t)
	save(t, store, ad("1", "Hanoi"), day(1))
	later := ad("2", "Hanoi")
	later.Text = "Another job"
	save(t, store, later, day(20))
	n, err := store.Prune(day(10))
	if err != nil || n != 1 || len(ads(t, store)) != 1 {
		t.Fatalf("pruned %d, %v", n, err)
	}
}

func TestPersonalDataIsNeverSaved(t *testing.T) {
	store, home := open(t)
	a := ad("1", "Hanoi")
	a.Title = "DevOps Engineer - apply to hiring@example.com"
	a.Text = strings.Join([]string{
		"Requirements",
		"- Linux",
		"Send your CV to mai.tran@example.com or mai [at] example [dot] com.",
		"Call +84 900 000 000 or 0900 000 000 today.",
		"Our office line is (212) 555-0199.",
		"Recruiter: Mai Tran",
		"Please contact Bao for details",
		"Liên hệ chị Ngoc để biết thêm",
		"Ms. Ngoc will answer your questions",
		"Zalo: ngoc_hr",
		"Profile https://www.linkedin.com/in/somebody-123 here",
		"Meet the hiring team",
		"Duc Pham",
		"Senior Talent Partner",
		"About the job",
		"- 5 years of experience, 2019-2024",
		"- Salary 20.000.000 - 30.000.000 VND",
		"- Networks such as 10.0.0.0/24 and TLS 1.3",
	}, "\n")
	save(t, store, a, day(1))
	data, err := os.ReadFile(filepath.Join(home, "ads", corpus.ID("lever", "lanternfreight", "1")+".json"))
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	for _, gone := range []string{"example.com", "[at]", "900 000 000", "0900", "555-0199", "Mai", "Bao", "Ngoc", "ngoc_hr", "somebody-123", "Duc", "Talent Partner"} {
		if strings.Contains(saved, gone) {
			t.Errorf("%q was saved", gone)
		}
	}
	for _, kept := range []string{"Linux", "Send your CV", "About the job", "2019-2024", "20.000.000 - 30.000.000", "10.0.0.0/24", "TLS 1.3"} {
		if !strings.Contains(saved, kept) {
			t.Errorf("%q was lost", kept)
		}
	}
}

func TestAnAdNeedsWords(t *testing.T) {
	store, _ := open(t)
	empty := ad("1", "Hanoi")
	empty.Text = "Recruiter: Mai Tran" // Nothing is left of it.
	if _, err := store.Save(empty, day(1)); err == nil {
		t.Error("an ad with no text was saved")
	}
}
