package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/interview"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

func (d *desk) list(args ...string) (string, error) {
	d.t.Helper()
	var out strings.Builder
	app := &App{In: strings.NewReader(""), Out: &out, Version: "test"}
	err := app.Run(d.t.Context(), append([]string{"list"}, args...))
	return out.String(), err
}

func (d *desk) record(id int) *interview.Record {
	d.t.Helper()
	r, err := (interview.Store{Home: d.home}).Load(id)
	if err != nil {
		d.t.Fatal(err)
	}
	return r
}

func path(t *testing.T, id string) interview.Role {
	t.Helper()
	labs, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	roles, err := interview.LoadRoles(refault.Interviews, labs)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(roles, func(r interview.Role) bool { return r.ID == id })
	return roles[i]
}

func TestListingAPath(t *testing.T) {
	d := newDesk(t)
	out, err := d.list("--role", "devops")
	if err != nil {
		t.Fatal(err)
	}
	last := 0
	for _, id := range path(t, "devops").Labs {
		at := strings.Index(out, ". "+id+"  ")
		if at <= last {
			t.Fatalf("%s is missing or out of order:\n%s", id, out)
		}
		last = at
	}
	for _, want := range []string{"DevOps Engineer", "Passed 0 of 8. Next: refault start tills-offline-at-midnight", "no interview practice"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "too few") {
		t.Errorf("a path of eight labs is called thin:\n%s", out)
	}
	if out, err = d.list("--role", "voice"); err != nil || !strings.Contains(out, "This path has 1 lab, too few to prepare for this role from.") {
		t.Errorf("the voice path does not say it is thin: %v\n%s", err, out)
	}
	if _, err = d.list("--role", "chef"); err == nil || !strings.Contains(err.Error(), "devops, sre, platform, voice, architect") {
		t.Errorf("an unknown role: %v", err)
	}
	if _, err = d.list("--role"); err == nil {
		t.Error("--role without a role was accepted")
	}
}

// Every draw from a path is a lab of that path, and the rounds take turns.
func TestAnInterviewForARole(t *testing.T) {
	for _, id := range []string{"devops", "sre", "platform", "voice", "architect"} {
		t.Run(id, func(t *testing.T) {
			d := newDesk(t)
			role := path(t, id)
			var rounds []string
			for n := 1; n <= 3; n++ {
				d.pick = n
				d.must("y\ny\n", "--role", id, "--level", "mid")
				r := d.record(n)
				if r.Role != id {
					t.Fatalf("the role was not saved: %+v", r)
				}
				if r.Lab != "" && !slices.Contains(role.Labs, r.Lab) {
					t.Fatalf("%s is not on the %s path", r.Lab, id)
				}
				if !slices.Contains(role.Rounds, r.Round) {
					t.Fatalf("%s is not a round of the %s path", r.Round, id)
				}
				rounds = append(rounds, r.Round)
				if status := d.must("", "status"); !strings.Contains(status, "Path: "+role.Name+".") {
					t.Errorf("status does not name the path:\n%s", status)
				}
				d.must("", "finish")
				if report := d.must("", "report"); !strings.Contains(report, "Path: "+role.Name+".") {
					t.Errorf("the report does not name the path:\n%s", report)
				}
			}
			if !strings.Contains(d.must("", "list"), "("+id+" path)") {
				t.Error("the list of interviews does not name the path")
			}
			// Nothing is finished, so there is no story to tell: that round is passed over.
			if slices.Contains(rounds, "incident-story") {
				t.Errorf("an incident story without a finished lab: %v", rounds)
			}
			if first := role.Rounds[0]; rounds[0] != first {
				t.Errorf("the first round is %s, want %s", rounds[0], first)
			}
			if rounds[0] == rounds[1] && len(role.Rounds) > 1 && id != "voice" {
				t.Errorf("the rounds do not take turns: %v", rounds)
			}
		})
	}
}

func TestARoleRespectsTheRoundAndLevel(t *testing.T) {
	d := newDesk(t)
	// Design review is not for entry, so the path's next round is taken.
	d.must("y\n", "--role", "platform", "--level", "entry")
	if r := d.record(1); r.Round != "troubleshooting" {
		t.Fatalf("got %s", r.Round)
	}
	d.must("", "finish")
	d.must("y\n", "--role", "platform", "--level", "entry")
	if r := d.record(2); r.Round != "code-change" || r.Lab != "everyone-signed-out" {
		t.Fatalf("got %s in %s", r.Lab, r.Round)
	}
	d.must("", "finish")
	d.must("y\n", "--role", "architect", "--level", "senior", "--round", "design-review")
	if r := d.record(3); !slices.Contains(path(t, "architect").Labs, r.Lab) {
		t.Fatalf("%s is not on the path", r.Lab)
	}
	d.must("", "finish")
	if _, err := d.run("", "--role", "voice", "--level", "mid", "--round", "code-change"); err == nil || !strings.Contains(err.Error(), "no lab on the Voice/VoIP Engineer path") {
		t.Errorf("voice has no code to change: %v", err)
	}
	if _, err := d.run("", "--role", "chef", "--level", "mid"); err == nil {
		t.Error("an unknown role was accepted")
	}
}

// Naming a role narrows the choice. It must not say which lab was chosen.
func TestAOneLabPathKeepsItsSecret(t *testing.T) {
	d := newDesk(t)
	out := d.must("", "--role", "voice", "--level", "mid")
	if !strings.Contains(out, "too few labs") {
		t.Errorf("the thin path is not named:\n%s", out)
	}
	d.must("", "status")
	d.must("", "finish")
	// The only lab is passed now, so the same system comes back, and is said to.
	passed := `{"labs":{"cut-off-in-mid-sentence":{"startedAt":"2026-01-01T00:00:00Z","passedAt":"2026-01-01T00:00:00Z"}}}`
	if err := os.WriteFile(filepath.Join(d.home, "state.json"), []byte(passed), 0o600); err != nil {
		t.Fatal(err)
	}
	if again := d.must("", "--role", "voice", "--level", "mid", "--round", "troubleshooting"); !strings.Contains(again, "every lab on this path") {
		t.Errorf("a lab seen before is not said to be:\n%s", again)
	}
	labs, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range labs {
		if strings.Contains(d.seen.String(), l.Title) || strings.Contains(d.seen.String(), l.ID) {
			t.Errorf("%s is named during the interview", l.ID)
		}
	}
}
