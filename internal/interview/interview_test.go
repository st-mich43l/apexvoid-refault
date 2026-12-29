package interview

import (
	"errors"
	"slices"
	"testing"
	"time"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

var noon = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

// at is a reading of a machine that has been up for an hour at noon.
func at(wall, uptime time.Duration, boot string) Reading {
	return Reading{Wall: noon.Add(wall), Uptime: time.Hour + uptime, Boot: boot}
}

func TestElapsed(t *testing.T) {
	start := at(0, 0, "a")
	for name, c := range map[string]struct {
		to   Reading
		want time.Duration
	}{
		"plain":                  {at(5*time.Minute, 5*time.Minute, "a"), 5 * time.Minute},
		"date moved back a day":  {at(-24*time.Hour, 5*time.Minute, "a"), 5 * time.Minute},
		"date moved on a day":    {at(24*time.Hour, 5*time.Minute, "a"), 5 * time.Minute},
		"restarted":              {Reading{Wall: noon.Add(30 * time.Minute), Uptime: time.Minute, Boot: "b"}, 30 * time.Minute},
		"restarted, date back":   {Reading{Wall: noon.Add(-time.Hour), Uptime: 2 * time.Minute, Boot: "b"}, 2 * time.Minute},
		"no boot id, lower":      {Reading{Wall: noon.Add(30 * time.Minute), Uptime: time.Minute, Boot: "a"}, 30 * time.Minute},
		"uptime cannot be read":  {Reading{Wall: noon.Add(7 * time.Minute)}, 7 * time.Minute},
		"no uptime, date behind": {Reading{Wall: noon.Add(-time.Minute)}, 0},
	} {
		if got := elapsed(start, c.to); got != c.want {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}

func round(id string) Round {
	r, _ := FindRound(id)
	return r
}

func set() *Set {
	s := &Set{Opening: "Something is wrong.", Checks: []string{"one"}}
	for _, skill := range round("troubleshooting").Skills {
		s.Questions = append(s.Questions, Question{ID: skill, Skill: skill, Prompt: "About " + skill + "?",
			FollowUps: []string{"And then?"}, Examples: Examples{"worse " + skill, "fine " + skill, "best " + skill}})
	}
	return s
}

func begin(t *testing.T) *Record {
	t.Helper()
	level, _ := FindLevel("mid")
	round, _ := FindRound("troubleshooting")
	return New(1, level, round, "some-lab", false, set(), at(0, 0, "a"))
}

func after(d time.Duration) Reading { return at(d, d, "a") }

func TestPauseStopsTheClock(t *testing.T) {
	r := begin(t)
	if err := r.Pause(after(10 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	r.Advance(after(3 * time.Hour))
	if !errors.Is(r.Allowed(), ErrPaused) || r.Clock.Left() != 35*time.Minute {
		t.Fatalf("paused: %v, %v left", r.Allowed(), r.Clock.Left())
	}
	if err := r.Resume(after(3*time.Hour), false); err != nil {
		t.Fatal(err)
	}
	r.Advance(after(3*time.Hour + 5*time.Minute))
	if r.Clock.Left() != 30*time.Minute || r.Pauses != 1 {
		t.Fatalf("%v left, %d pauses", r.Clock.Left(), r.Pauses)
	}
}

func TestTimeOverAndCarryingOn(t *testing.T) {
	r := begin(t)
	r.Advance(after(2 * time.Hour))
	if !errors.Is(r.Allowed(), ErrTimeOver) || r.Clock.Used != 45*time.Minute {
		t.Fatalf("%v, used %v", r.Allowed(), r.Clock.Used)
	}
	if err := r.Pause(after(2 * time.Hour)); !errors.Is(err, ErrTimeOver) {
		t.Fatalf("pause: %v", err)
	}
	if err := r.Resume(after(2*time.Hour), false); !errors.Is(err, ErrTimeOver) {
		t.Fatalf("resume: %v", err)
	}
	if err := r.Resume(after(2*time.Hour), true); err != nil || r.Allowed() != nil {
		t.Fatalf("resume without the clock: %v, %v", err, r.Allowed())
	}
	r.Advance(after(2*time.Hour + 10*time.Minute))
	if r.Clock.Used != 55*time.Minute {
		t.Fatalf("used %v", r.Clock.Used)
	}
}

func TestRestartInTheMiddle(t *testing.T) {
	store := Store{Home: t.TempDir()}
	r := begin(t)
	r.Advance(after(10 * time.Minute))
	if err := r.Answer(after(10*time.Minute), set(), "mine", nil); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(r); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(1)
	if err != nil {
		t.Fatal(err)
	}
	// The machine was off for a while: a new boot, a short uptime.
	loaded.Advance(Reading{Wall: noon.Add(25 * time.Minute), Uptime: time.Minute, Boot: "b"})
	if loaded.Clock.Left() != 20*time.Minute || !loaded.Answered("investigation") {
		t.Fatalf("%v left, answers %v", loaded.Clock.Left(), loaded.Answers)
	}
}

func TestExamplesWaitForAnAnswerWhichThenStays(t *testing.T) {
	r, s := begin(t), set()
	if _, err := r.Examples(s); !errors.Is(err, ErrNotAnswered) {
		t.Fatalf("examples before an answer: %v", err)
	}
	if err := r.Rate(s, Good); !errors.Is(err, ErrNotAnswered) {
		t.Fatalf("rating before an answer: %v", err)
	}
	if err := r.Answer(after(time.Minute), s, "  ", nil); !errors.Is(err, ErrEmpty) {
		t.Fatalf("empty answer: %v", err)
	}
	if err := r.Answer(after(time.Minute), s, "first", nil); err != nil {
		t.Fatal(err)
	}
	if err := r.Answer(after(time.Minute), s, "second", nil); !errors.Is(err, ErrAnswered) || r.Answers["investigation"].Text != "first" {
		t.Fatalf("second answer: %v, %q", err, r.Answers["investigation"].Text)
	}
	q, err := r.Examples(s)
	if err != nil || q.Examples.Strong != "best investigation" {
		t.Fatalf("%v %v", q, err)
	}
	if err := r.Rate(s, "brilliant"); !errors.Is(err, ErrRating) {
		t.Fatalf("made-up rating: %v", err)
	}
	if err := r.Rate(s, Good); err != nil || r.Next != 1 {
		t.Fatalf("rate: %v, next %d", err, r.Next)
	}
}

func TestTimeRunsOutWhileAnAnswerIsWritten(t *testing.T) {
	r, s := begin(t), set()
	if err := r.Answer(after(50*time.Minute), s, "typed slowly", nil); err != nil {
		t.Fatal(err)
	}
	if !r.Answers["investigation"].Late {
		t.Fatal("the answer was not marked as late")
	}
}

func TestReport(t *testing.T) {
	r, s := begin(t), set()
	content := &Content{Troubleshooting: map[string]*Set{"mid": s}, Story: Story{"saw", "found", "changed", "next"}}
	for _, rating := range []string{NotYet, Good, Strong, ""} {
		if err := r.Answer(after(time.Minute), s, "an answer", nil); err != nil {
			t.Fatal(err)
		}
		if err := r.Rate(s, rating); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.Report(content.Sets(r.Round)[r.Level], &content.Story); err == nil {
		t.Fatal("a report before the end")
	}
	if err := r.Record(time.Minute, []CheckResult{{ID: "one", Passed: false}}); err != nil {
		t.Fatal(err)
	}
	if err := r.Finish(after(20 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	report, err := r.Report(content.Sets(r.Round)[r.Level], &content.Story)
	if err != nil {
		t.Fatal(err)
	}
	var steps []string
	for _, row := range report.Rows {
		steps = append(steps, row.NextStep)
	}
	want := []string{"fine investigation", "best cause", "", "", ""}
	for i := range want {
		if steps[i] != want[i] {
			t.Errorf("row %d: next step %q, want %q", i, steps[i], want[i])
		}
	}
	if report.Rows[4].Answered || report.Story != nil {
		t.Fatalf("unanswered row or a story after failed checks: %+v %v", report.Rows[4], report.Story)
	}
	r.Checks.Results[0].Passed = true
	if report, _ = r.Report(content.Sets(r.Round)[r.Level], &content.Story); report.Story == nil {
		t.Fatal("no story after passed checks")
	}
	// Nothing changes once it is finished.
	if err := r.Record(0, nil); !errors.Is(err, ErrFinished) {
		t.Fatalf("record after the end: %v", err)
	}
	if err := r.Answer(after(time.Hour), s, "more", nil); !errors.Is(err, ErrFinished) {
		t.Fatalf("answer after the end: %v", err)
	}
}

func TestChoose(t *testing.T) {
	first := func(int) int { return 0 }
	some := []Candidate{{"a", true}, {"b", false}, {"c", false}}
	if id, seen, err := Choose(some, "", first); id != "b" || seen || err != nil {
		t.Fatalf("%q %v %v", id, seen, err)
	}
	if id, _, _ := Choose(some, "b", first); id != "c" {
		t.Fatalf("after b: %q", id)
	}
	all := []Candidate{{"a", true}, {"b", true}}
	if id, seen, _ := Choose(all, "a", first); id != "b" || !seen {
		t.Fatalf("all passed: %q %v", id, seen)
	}
	if id, _, _ := Choose(all[:1], "a", first); id != "a" {
		t.Fatalf("only one: %q", id)
	}
	if _, _, err := Choose(nil, "", first); !errors.Is(err, ErrNothing) {
		t.Fatalf("nothing: %v", err)
	}
}

func TestEveryLabsMaterialLoads(t *testing.T) {
	labs, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, l := range labs {
		content, err := Load(l)
		if err != nil {
			t.Error(err)
		}
		if content != nil {
			found++
		}
	}
	if found == 0 {
		t.Fatal("no lab has interview material")
	}
}

func TestMaterialRules(t *testing.T) {
	all := []string{"one", "two"}
	ok := set()
	ok.Checks = all
	if err := ok.validate(round("troubleshooting"), "mid", all); err != nil {
		t.Fatal(err)
	}
	ok.Checks = all[:1]
	if err := ok.validate(round("troubleshooting"), "entry", all); err != nil {
		t.Fatalf("entry may require some checks: %v", err)
	}
	if err := ok.validate(round("troubleshooting"), "senior", all); err == nil {
		t.Fatal("senior accepted a subset of the checks")
	}
	for name, spoil := range map[string]func(*Set){
		"no follow-up":   func(s *Set) { s.Questions[0].FollowUps = nil },
		"no example":     func(s *Set) { s.Questions[1].Examples.Strong = "" },
		"skill twice":    func(s *Set) { s.Questions[1].Skill = "investigation" },
		"four questions": func(s *Set) { s.Questions = s.Questions[:4] },
		"unknown check":  func(s *Set) { s.Checks = []string{"three"} },
		"no opening":     func(s *Set) { s.Opening = "" },
	} {
		bad := set()
		bad.Checks = all
		spoil(bad)
		if bad.validate(round("troubleshooting"), "mid", all) == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	review := set()
	review.Questions[2].NeedsReview = true
	for _, q := range review.Usable() {
		if q.ID == review.Questions[2].ID {
			t.Fatal("a question that needs review would be asked")
		}
	}
}

func TestRulesOfTheOtherRounds(t *testing.T) {
	all := []string{"one"}
	material := func(id string) *Set {
		s := &Set{Opening: "A system."}
		for _, skill := range round(id).Skills {
			s.Questions = append(s.Questions, Question{ID: skill, Skill: skill, Prompt: skill + "?",
				FollowUps: []string{"And?"}, Examples: Examples{"a", "b", "c"}})
		}
		return s
	}
	review := material("design-review")
	review.Numbers = []string{"10 requests a second."}
	if err := review.validate(round("design-review"), "mid", all); err != nil {
		t.Fatal(err)
	}
	review.Checks = all
	if review.validate(round("design-review"), "mid", all) == nil {
		t.Error("a round that runs nothing accepted a check")
	}
	review.Checks, review.Numbers = nil, nil
	if review.validate(round("design-review"), "mid", all) == nil {
		t.Error("a design review was accepted without numbers")
	}
	change := material("code-change")
	change.Checks = all
	if err := change.validate(round("code-change"), "mid", all); err != nil {
		t.Fatal(err)
	}
	if material("troubleshooting").validate(round("code-change"), "mid", all) == nil {
		t.Error("code change accepted the skills of troubleshooting")
	}

	r := &Record{Round: "design-review"}
	if _, _, ok := r.Hint([]string{"a hint"}); ok || r.Runs() {
		t.Error("a design review gave a hint or claims to run a system")
	}
}

func TestSharedMaterial(t *testing.T) {
	shared, err := LoadShared(refault.Interviews)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, level := range everyLevel {
		set := shared["systems"][level]
		if set == nil || shared["incident-story"][level] == nil {
			t.Fatalf("%s has no systems questions or no incident story", level)
		}
		total += len(set.Questions)
		drawn := Draw(set, nil, func(int) int { return 0 })
		var areas []string
		for _, q := range drawn.Questions {
			areas = append(areas, q.Skill)
		}
		if !slices.Equal(areas, round("systems").Skills) {
			t.Errorf("%s: drew %v", level, areas)
		}
		// The next sitting asks what the last one did not.
		var asked []string
		for _, q := range drawn.Questions {
			asked = append(asked, q.ID)
		}
		for _, q := range Draw(set, asked, func(int) int { return 0 }).Questions {
			if slices.Contains(asked, q.ID) {
				t.Errorf("%s: %s was asked again", level, q.ID)
			}
		}
		if again := Draw(set, nil, func(int) int { return 0 }).Only(asked); len(again.Questions) != len(asked) {
			t.Errorf("%s: a saved sitting lost questions", level)
		}
	}
	if total < 40 {
		t.Errorf("there are %d systems questions, and there should be at least 40", total)
	}
}

func TestIncidentStoryNeedsAFinishedLab(t *testing.T) {
	first := func(int) int { return 0 }
	if _, err := ChooseFinished([]Candidate{{Lab: "a"}}, "", first); !errors.Is(err, ErrNoFinishedLab) {
		t.Fatal(err)
	}
	got, err := ChooseFinished([]Candidate{{Lab: "a"}, {Lab: "b", Passed: true}, {Lab: "c", Passed: true}}, "b", first)
	if err != nil || got != "c" {
		t.Fatal(got, err)
	}
}
