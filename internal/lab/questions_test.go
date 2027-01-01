package lab

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
)

func validLab() *Lab {
	choice := func(id, stage string) Question {
		return Question{ID: id, Stage: stage, Prompt: "why?", Type: TypeChoice, Explanation: "because", Options: []Option{
			{ID: "a", Text: "The answer.", Correct: true},
			{ID: "b", Text: "Another.", Feedback: "Look at the log."},
			{ID: "c", Text: "A third.", Feedback: "Look at the disk."},
		}}
	}
	return &Lab{
		ID: "one", Title: "t", Summary: "s", Track: "go", Level: "Mid", Shell: "app", Memory: 100,
		Checks: []Check{{ID: "c", Title: "c", Service: "app", Script: "c.sh"}},
		Hints:  []string{"h"},
		Questions: []Question{
			{ID: "size", Stage: StageEvidence, Prompt: "how big?", Type: TypeValue, Explanation: "e", Probe: &Probe{Service: "app", Script: "p.sh"}},
			{ID: "count", Stage: StageEvidence, Prompt: "how many?", Type: TypeValue, Explanation: "e", Accept: []string{"5"}},
			choice("cause", StageCause),
			choice("prevention", StagePrevention),
		},
		Solution: []Change{{File: "app/main.py", Why: "w"}},
	}
}

func loadOne(t *testing.T, l *Lab) error {
	t.Helper()
	raw, err := json.Marshal(l)
	if err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{"labs/one/lab.json": {Data: raw}}
	for _, name := range []string{"BRIEF.md", "POSTMORTEM.md", "workspace/compose.yaml", "solution/app/main.py", "checks/c.sh", "probes/p.sh"} {
		fsys["labs/one/"+name] = &fstest.MapFile{Data: []byte("x")}
	}
	_, err = LoadAll(fsys)
	return err
}

// The website groups its list by level, so a lab cannot invent one.
func TestOnlyThreeLevels(t *testing.T) {
	for _, level := range []string{"", "Junior to mid", "mid", "Staff"} {
		l := validLab()
		l.Level = level
		if err := loadOne(t, l); err == nil || !strings.Contains(err.Error(), "must be one of Entry, Mid, Senior") {
			t.Errorf("level %q: got %v", level, err)
		}
	}
}

func TestQuestionRules(t *testing.T) {
	if err := loadOne(t, validLab()); err != nil {
		t.Fatalf("the base lab must load: %v", err)
	}
	const size, count, cause, prevention = 0, 1, 2, 3
	cases := []struct {
		rule string
		want string
		edit func(*Lab)
	}{
		{"known stage", "is not evidence, cause or prevention", func(l *Lab) { l.Questions[size].Stage = "guess" }},
		{"at least two evidence", "two or three evidence", func(l *Lab) { l.Questions = l.Questions[1:] }},
		{"at most three evidence", "two or three evidence", func(l *Lab) {
			for _, id := range []string{"x", "y"} {
				q := l.Questions[count]
				q.ID = id
				l.Questions = append(l.Questions, q)
			}
		}},
		{"one cause", "one cause question, got 0", func(l *Lab) { l.Questions = append(l.Questions[:cause:cause], l.Questions[prevention]) }},
		{"one prevention", "one prevention question, got 0", func(l *Lab) { l.Questions = l.Questions[:prevention] }},
		{"not two causes", "one cause question, got 2", func(l *Lab) {
			q := l.Questions[cause]
			q.ID = "cause-2"
			l.Questions = append(l.Questions, q)
		}},
		{"unique id", "must be unique", func(l *Lab) { l.Questions[count].ID = "size" }},
		{"id format", "must be unique and use", func(l *Lab) { l.Questions[count].ID = "Count" }},
		{"prompt", "prompt and explanation", func(l *Lab) { l.Questions[size].Prompt = "" }},
		{"explanation", "prompt and explanation", func(l *Lab) { l.Questions[cause].Explanation = "" }},
		{"cause is a choice", "must be a choice", func(l *Lab) {
			l.Questions[cause] = Question{ID: "cause", Stage: StageCause, Prompt: "p", Type: TypeValue, Explanation: "e", Accept: []string{"1"}}
		}},
		{"known type", "is not value or choice", func(l *Lab) { l.Questions[size].Type = "essay" }},
		{"three options", "three to five options", func(l *Lab) { l.Questions[cause].Options = l.Questions[cause].Options[:2] }},
		{"five options", "three to five options", func(l *Lab) {
			for _, id := range []string{"d", "e", "f"} {
				l.Questions[cause].Options = append(l.Questions[cause].Options, Option{ID: id, Text: id, Feedback: "look"})
			}
		}},
		{"one correct", "exactly one correct option, got 0", func(l *Lab) { l.Questions[cause].Options[0].Correct = false }},
		{"not two correct", "exactly one correct option, got 2", func(l *Lab) { l.Questions[cause].Options[1].Correct = true }},
		{"feedback", "needs feedback", func(l *Lab) { l.Questions[cause].Options[1].Feedback = "" }},
		{"feedback hides the answer", "states the correct answer", func(l *Lab) { l.Questions[cause].Options[1].Feedback = "No, the answer is it." }},
		{"option id", "unique id", func(l *Lab) { l.Questions[cause].Options[1].ID = "a" }},
		{"option text", "needs a text", func(l *Lab) { l.Questions[cause].Options[1].Text = "" }},
		{"choice with accept", "no probe or accept list", func(l *Lab) { l.Questions[cause].Accept = []string{"1"} }},
		{"value with options", "has no options", func(l *Lab) { l.Questions[size].Options = l.Questions[cause].Options }},
		{"probe and accept", "and not both", func(l *Lab) { l.Questions[size].Accept = []string{"1"} }},
		{"neither probe nor accept", "and not both", func(l *Lab) { l.Questions[size].Probe = nil }},
		{"empty accept", "empty value", func(l *Lab) { l.Questions[count].Accept = []string{" "} }},
		{"probe service", "needs a service and a script", func(l *Lab) { l.Questions[size].Probe.Service = "" }},
		{"probe script exists", "probes/gone.sh", func(l *Lab) { l.Questions[size].Probe.Script = "gone.sh" }},
		{"solution file listed", "is not listed", func(l *Lab) { l.Solution = nil }},
		{"solution file exists", "is not in solution/", func(l *Lab) { l.Solution = append(l.Solution, Change{File: "app/db.py", Why: "w"}) }},
		{"solution listed once", "listed twice", func(l *Lab) { l.Solution = append(l.Solution, l.Solution[0]) }},
		{"solution reason", "needs a reason", func(l *Lab) { l.Solution[0].Why = "" }},
	}
	for _, c := range cases {
		l := validLab()
		c.edit(l)
		if err := loadOne(t, l); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", c.rule, err, c.want)
		}
	}
}
