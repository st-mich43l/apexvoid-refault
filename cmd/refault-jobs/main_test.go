package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/jobs/corpus"
	"github.com/st-mich43l/apexvoid-refault/internal/jobs/fetch"
)

// The learner's command must never be able to download ads.
func TestRefaultCannotFetchAds(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "../refault").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	deps := strings.Fields(string(out))
	if len(deps) < 10 {
		t.Fatalf("that is not a list of packages:\n%s", out)
	}
	for _, dep := range deps {
		if strings.HasSuffix(dep, "/internal/jobs/fetch") || strings.HasSuffix(dep, "/internal/jobs/corpus") {
			t.Errorf("cmd/refault depends on %s", dep)
		}
	}
}

// Every employer and ad below is invented.
type fake map[string]func() ([]corpus.Ad, error)

func (f fake) Postings(_ context.Context, b fetch.Board) ([]corpus.Ad, error) {
	return f[b.Board]()
}

func job(board, id, title string) corpus.Ad {
	return corpus.Ad{
		Source: "lever", Board: board, SourceID: id, Employer: board, Title: title,
		Locations: []corpus.Location{{Name: "Hanoi"}}, Text: "Requirements\n- Linux, job " + id,
	}
}

func testApp(t *testing.T, in string) (*app, *bytes.Buffer) {
	t.Helper()
	titles, err := loadTitles()
	if err != nil {
		t.Fatal(err)
	}
	out := &bytes.Buffer{}
	return &app{
		in: strings.NewReader(in), out: out, line: typedLimit("linux"), home: filepath.Join(t.TempDir(), "jobs"), titles: titles,
		now: func() time.Time { return time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC) },
	}, out
}

func run(t *testing.T, a *app, out *bytes.Buffer, args ...string) (string, error) {
	t.Helper()
	out.Reset()
	err := a.run(context.Background(), args)
	return out.String(), err
}

func boardsFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "boards.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFetch(t *testing.T) {
	a, out := testApp(t, "")
	a.boards = fake{
		"broken": func() ([]corpus.Ad, error) { return nil, errors.New("HTTP 500") },
		"lantern": func() ([]corpus.Ad, error) {
			return []corpus.Ad{job("lantern", "1", "DevOps Engineer"), job("lantern", "2", "Office Nurse"), job("lantern", "3", "Cloud Sales Engineer\x1b[2J")}, nil
		},
	}
	boards := boardsFile(t, `[{"source":"greenhouse","board":"broken"},{"source":"lever","board":"lantern"}]`)
	got, err := run(t, a, out, "fetch", "--boards", boards)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"greenhouse broken: failed: HTTP 500",
		"lever lantern: 1 of 3 ads are for a role, 1 new or changed",
		"Saved 1, unchanged 0, skipped 2, failed boards 1.",
		"  Cloud Sales Engineer[2J\n  Office Nurse\n", // Nearest misses first, and no escape codes.
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	got, _ = run(t, a, out, "fetch", "--boards", boards, "--board", "lantern")
	if !strings.Contains(got, "Saved 0, unchanged 1, skipped 2, failed boards 0.") {
		t.Errorf("second fetch:\n%s", got)
	}
}

func TestARefusingSourceIsLeftAlone(t *testing.T) {
	a, out := testApp(t, "")
	asked := 0
	refuse := func() ([]corpus.Ad, error) { asked++; return nil, fetch.ErrBlocked }
	a.boards = fake{"one": refuse, "two": refuse, "three": func() ([]corpus.Ad, error) { return nil, nil }}
	boards := boardsFile(t, `[{"source":"lever","board":"one"},{"source":"lever","board":"two"},{"source":"greenhouse","board":"three"}]`)
	got, err := run(t, a, out, "fetch", "--boards", boards)
	if err == nil || !strings.Contains(err.Error(), "lever refused access") {
		t.Errorf("error %v", err)
	}
	if asked != 1 || !strings.Contains(got, "lever two: not asked") || !strings.Contains(got, "greenhouse three: 0 of 0") {
		t.Errorf("asked %d:\n%s", asked, got)
	}
}

func TestAddFromAPipe(t *testing.T) {
	a, out := testApp(t, "Requirements\n- Linux\nRecruiter: Mai Tran\n")
	if _, err := run(t, a, out, "add", "--title", "DevOps Engineer"); err == nil || !strings.Contains(err.Error(), "--employer") {
		t.Fatalf("missing options: %v", err)
	}
	got, err := run(t, a, out, "add", "--site", "linkedin", "--title", "DevOps Engineer", "--employer", "Quillstone Labs", "--location", "Hanoi; Remote - APAC", "--seen", "2026-12-30")
	if err != nil || !strings.HasPrefix(got, "Saved ad ") {
		t.Fatalf("%q, %v", got, err)
	}
	got, err = run(t, a, out, "list", "--role", "devops", "--region", "asia-remote")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"DevOps Engineer", "Quillstone Labs", "devops", "unknown", "asia-remote, vietnam", "3d", "1 ads from 1 employers."} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Mai") {
		t.Error("a name was kept")
	}
	if got, _ = run(t, a, out, "list", "--role", "sre"); !strings.Contains(got, "0 ads") {
		t.Errorf("filter: %s", got)
	}
}

func TestAddByAsking(t *testing.T) {
	a, out := testApp(t, "SRE\nQuillstone Labs\nHanoi\n\nKeep things up.\n")
	a.terminal = true
	got, err := run(t, a, out, "add")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Title: ", "Employer: ", "Location", "Date seen", "Ctrl+D", "Saved ad "} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
}

// A terminal hands over only the start of a long line, and says nothing.
func TestAddRefusesALineTheTerminalCut(t *testing.T) {
	head := "SRE\nQuillstone Labs\nHanoi\n\n"
	cut := strings.Repeat("k", 4095)
	a, out := testApp(t, head+"Requirements\n"+cut+"\nDocker\n")
	a.terminal = true
	if _, err := run(t, a, out, "add"); err == nil || !strings.Contains(err.Error(), "--file") || !strings.Contains(err.Error(), "Nothing was saved") {
		t.Fatalf("a cut line: %v", err)
	}
	if got, _ := run(t, a, out, "list"); !strings.Contains(got, "0 ads") {
		t.Errorf("something was saved: %s", got)
	}

	// One byte short of the limit is whole. The limit counts bytes, so fewer
	// Vietnamese letters fill it.
	for name, c := range map[string]struct {
		line string
		ok   bool
	}{"short": {strings.Repeat("k", 4093), true}, "at": {strings.Repeat("k", 4094), false}, "Vietnamese": {strings.Repeat("ệ", 1365), false}} {
		a, out := testApp(t, head+c.line+"\n")
		a.terminal = true
		if _, err := run(t, a, out, "add"); (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}

	// A file and a pipe are not cut.
	file := boardsFile(t, cut)
	a, out = testApp(t, "")
	a.terminal = true
	if _, err := run(t, a, out, "add", "--file", file, "--title", "SRE", "--employer", "A", "--location", "B", "--seen", "2027-01-01"); err != nil {
		t.Errorf("from a file: %v", err)
	}
	a, out = testApp(t, cut)
	if _, err := run(t, a, out, "add", "--title", "SRE", "--employer", "A", "--location", "B"); err != nil {
		t.Errorf("from a pipe: %v", err)
	}
	if typedLimit("darwin") >= 1024 {
		t.Error("macOS cuts at 1,024 bytes")
	}
}

func TestAddFromAFileAndRemove(t *testing.T) {
	a, out := testApp(t, "")
	file := boardsFile(t, "Own the delivery pipeline.")
	args := []string{"add", "--file", file, "--employer", "Quillstone Labs", "--location", "Hanoi", "--seen", "2027-01-01"}
	if _, err := run(t, a, out, append(args, "--title", "Systems Wizard")...); err == nil || !strings.Contains(err.Error(), "--role") {
		t.Fatalf("an unknown title: %v", err)
	}
	first, err := run(t, a, out, append(args, "--title", "Systems Wizard", "--role", "devops")...)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := run(t, a, out, append(args, "--title", "Systems Wizard", "--role", "devops")...)
	if !strings.HasPrefix(again, "Already had ad ") {
		t.Errorf("pasted again: %q", again)
	}
	id := strings.TrimSuffix(strings.Fields(first)[2], ".")
	if _, err := run(t, a, out, "remove", id); err != nil {
		t.Fatal(err)
	}
	if got, _ := run(t, a, out, "list"); !strings.Contains(got, "0 ads") {
		t.Errorf("after remove: %s", got)
	}
}

func TestBadOptions(t *testing.T) {
	a, out := testApp(t, "")
	for _, args := range [][]string{
		{"scrape"}, {"prune"}, {"prune", "--older-than", "6m"}, {"prune", "--older-than", "-3d"}, {"remove"},
		{"add", "--site", "../x"}, {"list", "extra"},
		{"add", "--title", "SRE", "--employer", "A", "--location", "B", "--seen", "2027-02-01"},
		{"add", "--title", "SRE", "--employer", "A", "--location", "B", "--role", "wizard"},
	} {
		if _, err := run(t, a, out, args...); err == nil {
			t.Errorf("%v passed", args)
		}
	}
	if got, err := run(t, a, out); err != nil || !strings.Contains(got, "refault-jobs fetch") {
		t.Errorf("no help: %q, %v", got, err)
	}
	if got, err := run(t, a, out, "prune", "--older-than", "180d"); err != nil || !strings.Contains(got, "Deleted 0") {
		t.Errorf("prune: %q, %v", got, err)
	}
}

func TestTheFolderStaysOutOfARepository(t *testing.T) {
	t.Setenv("REFAULT_JOBS_HOME", filepath.Join("..", "..", "jobs", "private"))
	if _, err := jobsHome(); err == nil || !strings.Contains(err.Error(), "repository") {
		t.Errorf("got %v", err)
	}
	t.Setenv("REFAULT_JOBS_HOME", t.TempDir())
	if _, err := jobsHome(); err != nil {
		t.Error(err)
	}
}
