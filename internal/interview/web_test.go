package interview

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"
)

// The website has its own copy of these rules, in web/src/interview/rules.ts.
// Both are tested against testdata/web.json.
func TestTheWebsiteRules(t *testing.T) {
	text, err := os.ReadFile("testdata/web.json")
	if err != nil {
		t.Fatal(err)
	}
	var shared struct {
		Levels []struct{ ID, Name, Who string }
		Rounds []struct {
			ID, Name, What string
			Minutes        int
			Levels, Skills []string
		}
		Clock []struct {
			Name  string
			Steps []struct {
				At int
				Do string
				OK bool
			}
			Used, Left, Pauses int
			Over               bool
		}
		Draw []struct {
			Name        string
			Pool        []Question
			Asked, Want []string
			Pick        int
		}
		Lab []struct {
			Name             string
			Candidates, Done []string
			Previous, Want   string
			Pick             int
			Seen             bool
		}
		Report struct {
			Questions []Question
			Answers   map[string]string
			Want      []struct {
				Skill, Rating, NextMark, NextStep string
				Answered                          bool
			}
		}
	}
	if err := json.Unmarshal(text, &shared); err != nil {
		t.Fatal(err)
	}

	var levels []Level
	for _, l := range shared.Levels {
		levels = append(levels, Level{l.ID, l.Name, l.Who})
	}
	if !reflect.DeepEqual(levels, Levels) {
		t.Errorf("levels differ:\n%v\n%v", levels, Levels)
	}
	if len(shared.Rounds) != len(Rounds) {
		t.Fatalf("%d rounds, want %d", len(shared.Rounds), len(Rounds))
	}
	for i, want := range Rounds {
		got := shared.Rounds[i]
		if got.ID != want.ID || got.Name != want.Name || got.What != want.What || got.Minutes != want.Minutes ||
			!slices.Equal(got.Levels, want.Levels) || !slices.Equal(got.Skills, want.Skills) {
			t.Errorf("round %s differs: %+v", want.ID, got)
		}
	}

	start := Reading{Wall: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	at := func(seconds int) Reading { return Reading{Wall: start.Wall.Add(time.Duration(seconds) * time.Second)} }
	systems, _ := FindRound("systems")
	for _, c := range shared.Clock {
		r := New(1, Levels[0], systems, "", false, &Set{}, start)
		for _, step := range c.Steps {
			var err error
			switch step.Do {
			case "tick":
				r.Advance(at(step.At))
				continue
			case "pause":
				err = r.Pause(at(step.At))
			case "resume", "continue":
				err = r.Resume(at(step.At), step.Do == "continue")
			}
			if (err == nil) != step.OK {
				t.Errorf("%s: %s at %d: %v", c.Name, step.Do, step.At, err)
			}
		}
		got := []int{int(r.Clock.Used / time.Second), int(r.Clock.Left() / time.Second), r.Pauses}
		if !slices.Equal(got, []int{c.Used, c.Left, c.Pauses}) || r.Clock.Over() != c.Over {
			t.Errorf("%s: used, left, pauses %v and over %v, want %v and %v", c.Name, got, r.Clock.Over(), []int{c.Used, c.Left, c.Pauses}, c.Over)
		}
	}

	for _, c := range shared.Draw {
		drawn := Draw(&Set{Questions: c.Pool}, c.Asked, func(int) int { return c.Pick })
		var ids []string
		for _, q := range drawn.Questions {
			ids = append(ids, q.ID)
		}
		if !slices.Equal(ids, c.Want) {
			t.Errorf("%s: drew %v, want %v", c.Name, ids, c.Want)
		}
	}

	for _, c := range shared.Lab {
		var candidates []Candidate
		for _, id := range c.Candidates {
			candidates = append(candidates, Candidate{Lab: id, Passed: slices.Contains(c.Done, id)})
		}
		lab, seen, err := Choose(candidates, c.Previous, func(int) int { return c.Pick })
		if err != nil || lab != c.Want || seen != c.Seen {
			t.Errorf("%s: chose %q, seen %v, %v", c.Name, lab, seen, err)
		}
	}

	set := &Set{Questions: shared.Report.Questions}
	r := New(1, Levels[1], systems, "", false, set, start)
	for _, q := range set.Questions {
		rating, answered := shared.Report.Answers[q.ID]
		if !answered {
			break
		}
		if err := r.Answer(at(1), set, "notes", nil); err != nil {
			t.Fatal(err)
		}
		if err := r.Rate(set, rating); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.Finish(at(2)); err != nil {
		t.Fatal(err)
	}
	report, err := r.Report(set, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Rows) != len(shared.Report.Want) {
		t.Fatalf("%d rows, want %d", len(report.Rows), len(shared.Report.Want))
	}
	for i, want := range shared.Report.Want {
		got := report.Rows[i]
		if got.Skill != want.Skill || got.Answered != want.Answered || got.Rating != want.Rating ||
			got.NextMark != want.NextMark || got.NextStep != want.NextStep {
			t.Errorf("row %d: %+v, want %+v", i, got, want)
		}
	}
}
