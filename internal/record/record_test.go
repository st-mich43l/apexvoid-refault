package record

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

// Every recorded case agrees with its list of commands and with its facts. A
// run of the lab proves the rest: scripts/record-case.sh --check.
func TestEveryRecordingBelongsToItsCase(t *testing.T) {
	labs, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	cases := 0
	for _, l := range labs {
		c, err := Load(l)
		if err != nil {
			t.Fatalf("%s: %v", l.ID, err)
		}
		if c == nil {
			continue
		}
		cases++
		text, err := l.Text("case/recording.json")
		if err != nil {
			t.Fatalf("%s has no recording: %v", l.ID, err)
		}
		var r Recording
		if err := json.Unmarshal([]byte(text), &r); err != nil {
			t.Fatalf("%s: %v", l.ID, err)
		}
		if err := Verify(l, c, r); err != nil {
			t.Errorf("%s: %v", l.ID, err)
		}
	}
	if cases == 0 {
		t.Fatal("found no case")
	}
}

type fake struct{ lines string }

func (f fake) Probe(context.Context, string, string) (string, error) { return "7\n", nil }
func (f fake) Output(context.Context, ...string) (string, error)     { return f.lines, nil }

func TestTakeAndVerify(t *testing.T) {
	l := &lab.Lab{}
	c := &Case{Items: []Item{{ID: "log", Name: "A log", Compose: []string{"logs"}, Tail: 2, Holds: []string{"three"}}}}
	r, err := Take(context.Background(), l, c, fake{"one\ntwo\nthree\n"}, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Items[0]; got.Output != "two\nthree" || got.LeftOut != 1 || got.Command != "docker compose logs" {
		t.Fatalf("recorded %+v", got)
	}
	if err := Verify(l, c, r); err != nil {
		t.Fatal(err)
	}
	r.Items[0].Output = "two"
	if err := Verify(l, c, r); err == nil || !strings.Contains(err.Error(), "no longer matches") {
		t.Fatalf("a changed fact passed: %v", err)
	}
}
