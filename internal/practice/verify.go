package practice

import (
	"context"
	"fmt"

	"github.com/st-mich43l/apexvoid-refault/internal/diff"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// Probed is what one probe printed.
type Probed struct{ Question, Value string }

// Verify proves the questions of a lab against a running broken system, whose
// untouched workspace is dir: every probe prints one line, every correct answer
// is accepted, every wrong option is refused with its feedback, and every file
// of the reference differs from the broken one.
func Verify(ctx context.Context, l *lab.Lab, probe Prober, dir string) ([]Probed, error) {
	s := Session{Lab: l, Progress: &state.Progress{Prediction: "verify"}, Probe: probe}
	var probed []Probed
	for _, q := range l.Questions {
		if q.Type == lab.TypeChoice {
			for _, o := range q.Options {
				mark, err := s.Answer(ctx, q.ID, o.ID)
				if err != nil {
					return probed, fmt.Errorf("question %s, option %s: %w", q.ID, o.ID, err)
				}
				if mark.Correct != o.Correct || (!o.Correct && (mark.Feedback == "" || mark.Feedback != o.Feedback)) {
					return probed, fmt.Errorf("question %s: option %s is marked wrongly", q.ID, o.ID)
				}
			}
			continue
		}
		accepted, err := s.expected(ctx, q)
		if err != nil {
			return probed, err
		}
		if q.Probe != nil {
			probed = append(probed, Probed{q.ID, accepted[0]})
		}
		for _, value := range accepted {
			mark, err := s.Answer(ctx, q.ID, value)
			if err != nil || !mark.Correct {
				return probed, fmt.Errorf("question %s: the expected value %q is not accepted: %v", q.ID, value, err)
			}
		}
	}
	files, err := s.Compare(dir)
	if err != nil {
		return probed, err
	}
	for _, f := range files {
		if diff.Unified("broken", "reference", f.Yours, f.Reference) == "" {
			return probed, fmt.Errorf("the reference %s does not differ from the broken file", f.Name)
		}
	}
	return probed, nil
}
