package practice

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// The website has its own copy of these rules, in web/src/case/rules.ts. Both
// are tested against testdata/web.json.
func TestTheWebsiteRules(t *testing.T) {
	text, err := os.ReadFile("testdata/web.json")
	if err != nil {
		t.Fatal(err)
	}
	var shared struct {
		Same []struct {
			A, B string
			Want bool
		}
		Questions []lab.Question
		Hints     int
		Sessions  []struct {
			Name  string
			Steps []struct {
				Do, Question, Value, Want, Feedback, Answer string
			}
			Attempts  map[string]int
			Shown     []string
			HintsUsed int
			Help      string
		}
	}
	if err := json.Unmarshal(text, &shared); err != nil {
		t.Fatal(err)
	}
	for _, one := range shared.Same {
		if got := same(one.A, one.B); got != one.Want {
			t.Errorf("same(%q, %q) = %v", one.A, one.B, got)
		}
	}
	explanation := map[string]string{}
	for _, q := range shared.Questions {
		explanation[q.ID] = q.Explanation
	}
	outcomes := map[string]string{"none": Solved, "hints": SolvedWithHints, "answer": SolvedAfterAnswer}

	for _, one := range shared.Sessions {
		ctx := context.Background()
		s := Session{Lab: &lab.Lab{Questions: shared.Questions, Hints: make([]string, shared.Hints)}, Progress: &state.Progress{}}
		for i, step := range one.Steps {
			got := "ok"
			switch step.Do {
			case "answer":
				mark, err := s.Answer(ctx, step.Question, step.Value)
				switch {
				case err != nil:
					got = "refused"
				case mark.Correct:
					got = "right"
					if mark.Explanation != explanation[step.Question] {
						t.Errorf("%s, step %d: explanation %q", one.Name, i, mark.Explanation)
					}
				default:
					got = "wrong"
					if mark.Feedback != step.Feedback {
						t.Errorf("%s, step %d: feedback %q", one.Name, i, mark.Feedback)
					}
				}
			case "reveal":
				shown, err := s.Reveal(ctx, step.Question)
				if err != nil {
					got = "refused"
				}
				if shown.Answer != step.Answer {
					t.Errorf("%s, step %d: showed %q", one.Name, i, shown.Answer)
				}
			case "predict":
				if s.Predict(step.Value) != nil {
					got = "refused"
				}
			case "hint":
				if _, more, err := s.NextHint(); err != nil || !more {
					got = "refused"
				}
			}
			if got != step.Want {
				t.Errorf("%s, step %d (%s %s): %s, want %s", one.Name, i, step.Do, step.Question, got, step.Want)
			}
		}
		for id, attempts := range one.Attempts {
			a := s.Progress.Answers[id]
			if a == nil || a.Attempts != attempts || a.Revealed != slices.Contains(one.Shown, id) || a.Solved == a.Revealed {
				t.Errorf("%s: %s is %+v", one.Name, id, a)
			}
		}
		if s.Progress.HintsUsed != one.HintsUsed {
			t.Errorf("%s: %d hints used", one.Name, s.Progress.HintsUsed)
		}
		// Passing the checks stands in for the end of a case.
		s.RecordPass(time.Unix(1, 0))
		if s.Progress.Outcome != outcomes[one.Help] {
			t.Errorf("%s: outcome %q", one.Name, s.Progress.Outcome)
		}
	}
}
