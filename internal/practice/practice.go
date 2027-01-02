// Package practice holds the rules of a lab: which questions are open, how an
// answer is marked and what counts as progress. It prints nothing and never
// calls Docker, so every interface behaves the same. Callers save the progress
// after a call that succeeds.
//
// Marking is deterministic: no network, no model, the same answer always gets
// the same result.
package practice

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// How a lab was passed, recorded once.
const (
	Solved            = "solved"
	SolvedWithHints   = "solved with hints"
	SolvedAfterAnswer = "solved after seeing the answer"
)

var (
	ErrUnknownQuestion = errors.New("there is no such question in this lab")
	ErrLocked          = errors.New("locked until you save a prediction or pass the checks")
	ErrNeedsPrediction = errors.New("save a prediction first")
	ErrEmpty           = errors.New("the answer is empty")
	ErrNotAnOption     = errors.New("that is not one of the options")
)

// Prober runs a probe script inside a service of the running lab and returns
// what it printed. It returns an error unless the script exited cleanly.
type Prober func(ctx context.Context, service, script string) (string, error)

// ProbeError means the expected value could not be read. The lab is at fault,
// never the answer.
type ProbeError struct {
	Question string
	Err      error
}

func (e *ProbeError) Error() string {
	return fmt.Sprintf("could not read the expected value for %q from the lab, so nothing was marked: %v", e.Question, e.Err)
}

func (e *ProbeError) Unwrap() error { return e.Err }

// Session is one learner working on one lab.
type Session struct {
	Lab      *lab.Lab
	Progress *state.Progress
	Probe    Prober
}

// Unlocked reports whether the cause and prevention options may be shown.
// Before that, reading them would replace the learner's own guess.
func (s Session) Unlocked() bool { return s.Progress.Prediction != "" || s.Passed() }

func (s Session) Passed() bool { return s.Progress.PassedAt != nil }

// Option is a choice without its mark or feedback.
type Option struct{ ID, Text string }

// Question is what a learner may see of a question now.
type Question struct {
	ID, Stage, Type, Prompt string
	Options                 []Option // Empty while locked.
	Locked                  bool
	Solved                  bool
	Revealed                bool
}

func (s Session) locked(q lab.Question) bool {
	return q.Stage != lab.StageEvidence && !s.Unlocked()
}

// Questions lists the questions in the order of the lab.
func (s Session) Questions() []Question {
	var list []Question
	for _, q := range s.Lab.Questions {
		a := s.Progress.Answers[q.ID]
		item := Question{ID: q.ID, Stage: q.Stage, Type: q.Type, Prompt: q.Prompt, Locked: s.locked(q)}
		if a != nil {
			item.Solved, item.Revealed = a.Solved, a.Revealed
		}
		if !item.Locked {
			for _, o := range q.Options {
				item.Options = append(item.Options, Option{o.ID, o.Text})
			}
		}
		list = append(list, item)
	}
	return list
}

func (s Session) open(id string) (lab.Question, error) {
	for _, q := range s.Lab.Questions {
		if strings.EqualFold(q.ID, id) {
			if s.locked(q) {
				return q, ErrLocked
			}
			return q, nil
		}
	}
	return lab.Question{}, ErrUnknownQuestion
}

func (s Session) record(id string) *state.Answer {
	if s.Progress.Answers == nil {
		s.Progress.Answers = map[string]*state.Answer{}
	}
	if s.Progress.Answers[id] == nil {
		s.Progress.Answers[id] = &state.Answer{}
	}
	return s.Progress.Answers[id]
}

// Mark is the result of one answer.
type Mark struct {
	Correct     bool
	Explanation string // Set when correct.
	Feedback    string // Set for a wrong choice: evidence to go and check.
}

// Answer marks one answer. For a choice the value is the option's id.
func (s Session) Answer(ctx context.Context, id, value string) (Mark, error) {
	q, err := s.open(id)
	if err != nil {
		return Mark{}, err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return Mark{}, ErrEmpty
	}
	var mark Mark
	if q.Type == lab.TypeChoice {
		o, ok := option(q, value)
		if !ok {
			return Mark{}, ErrNotAnOption
		}
		mark.Correct, mark.Feedback = o.Correct, o.Feedback
	} else {
		accepted, err := s.expected(ctx, q)
		if err != nil {
			return Mark{}, err
		}
		for _, want := range accepted {
			mark.Correct = mark.Correct || same(value, want)
		}
	}
	a := s.record(q.ID)
	if !a.Solved {
		a.Attempts++
		a.Solved = mark.Correct
	}
	if mark.Correct {
		mark.Explanation, mark.Feedback = q.Explanation, ""
	}
	return mark, nil
}

// Shown is an answer the learner asked to see.
type Shown struct {
	Option      string // The id of the correct option, empty for a value.
	Answer      string
	Explanation string
}

// Reveal shows an answer and records that it was shown, unless the learner had
// already found it.
func (s Session) Reveal(ctx context.Context, id string) (Shown, error) {
	q, err := s.open(id)
	if err != nil {
		return Shown{}, err
	}
	shown := Shown{Explanation: q.Explanation}
	if q.Type == lab.TypeChoice {
		for _, o := range q.Options {
			if o.Correct {
				shown.Option, shown.Answer = o.ID, o.Text
			}
		}
	} else {
		accepted, err := s.expected(ctx, q)
		if err != nil {
			return Shown{}, err
		}
		shown.Answer = strings.Join(accepted, " or ")
	}
	if a := s.record(q.ID); !a.Solved {
		a.Revealed = true
	}
	return shown, nil
}

// Capture saves every probed value that is not saved yet. The evidence can
// disappear once the system is fixed, so call it before applying changes.
func (s Session) Capture(ctx context.Context) error {
	var problems []error
	for _, q := range s.Lab.Questions {
		if q.Probe != nil {
			_, err := s.expected(ctx, q)
			problems = append(problems, err)
		}
	}
	return errors.Join(problems...)
}

// PendingProbes reports whether some expected value has not been read yet.
func (s Session) PendingProbes() bool {
	for _, q := range s.Lab.Questions {
		if _, ok := s.Progress.Expected[q.ID]; q.Probe != nil && !ok {
			return true
		}
	}
	return false
}

// expected returns the accepted values of a value question, reading and saving
// the probed one the first time.
func (s Session) expected(ctx context.Context, q lab.Question) ([]string, error) {
	if q.Probe == nil {
		return q.Accept, nil
	}
	if v, ok := s.Progress.Expected[q.ID]; ok {
		return []string{v}, nil
	}
	fail := func(err error) ([]string, error) { return nil, &ProbeError{q.ID, err} }
	script, err := s.Lab.ProbeScript(q)
	if err != nil {
		return fail(err)
	}
	if s.Probe == nil {
		return fail(errors.New("no probe runner"))
	}
	out, err := s.Probe(ctx, q.Probe.Service, script)
	if err != nil {
		return fail(err)
	}
	line := strings.TrimSpace(out)
	if line == "" || strings.Contains(line, "\n") {
		return fail(fmt.Errorf("the probe must print one line, it printed %q", out))
	}
	if s.Progress.Expected == nil {
		s.Progress.Expected = map[string]string{}
	}
	s.Progress.Expected[q.ID] = line
	return []string{line}, nil
}

func option(q lab.Question, id string) (lab.Option, bool) {
	for _, o := range q.Options {
		if strings.EqualFold(o.ID, id) {
			return o, true
		}
	}
	return lab.Option{}, false
}

// same compares two values as numbers when both are numbers, and otherwise as
// text without regard to case or surrounding space.
func same(a, b string) bool {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	x, errA := strconv.ParseFloat(a, 64)
	y, errB := strconv.ParseFloat(b, 64)
	if errA == nil && errB == nil {
		return x == y
	}
	return strings.EqualFold(a, b)
}

// Predict saves the learner's own explanation of the cause.
func (s Session) Predict(text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return ErrEmpty
	}
	s.Progress.Prediction = text
	return nil
}

type Hint struct {
	Number, Total int
	Text          string
}

// NextHint returns the next hint, or false when all have been shown.
func (s Session) NextHint() (Hint, bool, error) {
	if s.Progress.Prediction == "" {
		return Hint{}, false, ErrNeedsPrediction
	}
	hint, ok := NextHint(s.Progress, s.Lab.Hints)
	return hint, ok, nil
}

// NextHint counts one more hint as shown and returns it, or false when all have
// been shown. A lab asks for a prediction first; a drill does not.
func NextHint(p *state.Progress, hints []string) (Hint, bool) {
	used := p.HintsUsed
	if used >= len(hints) {
		return Hint{}, false
	}
	p.HintsUsed++
	return Hint{used + 1, len(hints), hints[used]}, true
}

// RecordPass stores the first time every check passed, and how it was reached.
// Later passes and later help change nothing.
func (s Session) RecordPass(now time.Time) { RecordPass(s.Progress, now) }

// RecordPass is the same rule for anything that has progress.
func RecordPass(p *state.Progress, now time.Time) {
	if p.PassedAt != nil {
		return
	}
	p.PassedAt = &now
	p.Outcome = outcome(p)
}

func outcome(p *state.Progress) string {
	if p.SolutionShown {
		return SolvedAfterAnswer
	}
	for _, a := range p.Answers {
		if a.Revealed {
			return SolvedAfterAnswer
		}
	}
	if p.HintsUsed > 0 {
		return SolvedWithHints
	}
	return Solved
}

// Step is one of the six steps of a lab.
type Step struct {
	Name   string
	Done   bool
	Detail string
}

// Steps reports progress through the loop.
func (s Session) Steps() []Step {
	stage := func(name, stage string) Step {
		done, shown, total := 0, 0, 0
		for _, q := range s.Questions() {
			if q.Stage != stage {
				continue
			}
			total++
			switch {
			case q.Solved:
				done++
			case q.Revealed:
				shown++
			}
		}
		detail := fmt.Sprintf("%d of %d answered", done, total)
		if shown > 0 {
			detail += fmt.Sprintf(", %d shown", shown)
		}
		return Step{name, total > 0 && done+shown == total, detail}
	}
	flag := func(name string, done bool, yes, no string) Step {
		if done {
			return Step{name, true, yes}
		}
		return Step{name, false, no}
	}
	return []Step{
		stage("Investigate", lab.StageEvidence),
		flag("Predict", s.Progress.Prediction != "", "prediction saved", "no prediction yet"),
		stage("Diagnose", lab.StageCause),
		flag("Fix", s.Passed(), "the checks passed", "the checks have not passed"),
		stage("Prevent", lab.StagePrevention),
		flag("Compare", s.Progress.SolutionShown, "reference shown", "reference not shown"),
	}
}
