package practice

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// The website has its own copy of these rules, in web/src/case/rules.ts, for
// the cases a learner investigates there. Both are tested against
// testdata/web.json.
func TestTheWebsiteRules(t *testing.T) {
	text, err := os.ReadFile("testdata/web.json")
	if err != nil {
		t.Fatal(err)
	}
	var shared struct {
		Lab  lab.Lab
		Same []struct {
			Given, Want string
			Same        bool
		}
		Sessions []struct {
			Name  string
			Steps []struct {
				Do, Question, Value, Error, Feedback, Explanation, Answer, Text string
				Correct                                                         bool
				Number                                                          int
			}
			Unlocked  bool
			HintsUsed int
			Answers   map[string]state.Answer
			Done      []string
		}
	}
	if err := json.Unmarshal(text, &shared); err != nil {
		t.Fatal(err)
	}
	for _, c := range shared.Same {
		if same(c.Given, c.Want) != c.Same {
			t.Errorf("same(%q, %q) should be %v", c.Given, c.Want, c.Same)
		}
	}

	errorsByName := map[string]error{"": nil, "locked": ErrLocked, "needsPrediction": ErrNeedsPrediction, "empty": ErrEmpty, "notAnOption": ErrNotAnOption}
	for _, one := range shared.Sessions {
		s := Session{Lab: &shared.Lab, Progress: &state.Progress{}}
		ctx := context.Background()
		for n, step := range one.Steps {
			var err error
			switch step.Do {
			case "predict":
				err = s.Predict(step.Value)
			case "answer":
				var mark Mark
				mark, err = s.Answer(ctx, step.Question, step.Value)
				if err == nil && (mark.Correct != step.Correct || mark.Feedback != step.Feedback && step.Feedback != "" || mark.Explanation != step.Explanation && step.Explanation != "") {
					t.Errorf("%s, step %d: marked %+v", one.Name, n, mark)
				}
			case "reveal":
				var shown Shown
				shown, err = s.Reveal(ctx, step.Question)
				if err == nil && shown.Answer != step.Answer {
					t.Errorf("%s, step %d: showed %q", one.Name, n, shown.Answer)
				}
			case "hint":
				var hint Hint
				hint, _, err = s.NextHint()
				if err == nil && (hint.Number != step.Number || hint.Text != step.Text) {
					t.Errorf("%s, step %d: hint %+v", one.Name, n, hint)
				}
			case "solution":
				s.ShowSolution()
			default:
				t.Fatalf("unknown step %q", step.Do)
			}
			want, known := errorsByName[step.Error]
			if !known || !errors.Is(err, want) {
				t.Errorf("%s, step %d: error %v, want %q", one.Name, n, err, step.Error)
			}
		}
		if s.Unlocked() != one.Unlocked || s.Progress.HintsUsed != one.HintsUsed {
			t.Errorf("%s: unlocked %v with %d hints", one.Name, s.Unlocked(), s.Progress.HintsUsed)
		}
		for id, a := range s.Progress.Answers {
			if *a != one.Answers[id] {
				t.Errorf("%s: %s is %+v", one.Name, id, *a)
			}
		}
		if len(s.Progress.Answers) != len(one.Answers) {
			t.Errorf("%s: %d answers recorded", one.Name, len(s.Progress.Answers))
		}
		var done []string
		for _, step := range s.Steps() {
			if step.Done {
				done = append(done, step.Name)
			}
		}
		if !slices.Equal(done, one.Done) {
			t.Errorf("%s: done %v", one.Name, done)
		}
	}
}
