package drill

// An architecture drill: a design as data, which the learner changes, and
// scenarios that package model works out. Nothing runs and no container is used.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/st-mich43l/apexvoid-refault/internal/drill/model"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// KindArchitecture is a design to correct.
const KindArchitecture = "architecture"

// Answer is what is kept from the learner until they pass or ask: design.json
// holds what they may see, solution.json this.
type Answer struct {
	Reference []string `json:"reference"` // The changes of the example.
	Why       string   `json:"why"`
	Second    []string `json:"second"` // Another design that passes.
	Wrong     []struct {
		Name    string   `json:"name"`
		Why     string   `json:"why"`
		Changes []string `json:"changes"`
		Fails   []string `json:"fails"` // Scenarios.
	} `json:"wrong"`
	FailsAtStart []string `json:"failsAtStart"` // Scenarios the design fails as given.
}

// DesignResult is what came of a check of a design.
type DesignResult struct {
	Spent, Budget int
	Scenarios     []model.Outcome
}

var (
	ErrUnknownChange = errors.New("this drill has no such change")
	ErrChosen        = errors.New("that change is already made")
	ErrNotChosen     = errors.New("that change is not made")
	ErrNoReason      = errors.New("say what the change gives up")
)

// NeedsError names the changes that have to be made before one.
type NeedsError struct{ Needs []string }

func (e *NeedsError) Error() string { return "first make: " + strings.Join(e.Needs, ", ") }

func (d *Drill) decode(name string, into any) error {
	raw, err := fs.ReadFile(d.files, name)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func (d *Drill) validateArchitecture() error {
	if d.Language != "" || len(d.Edit)+len(d.Cases)+len(d.Wrong)+len(d.Broken)+len(d.Solution) > 0 {
		return errors.New("an architecture drill has no language and no files to change: its design is in design.json")
	}
	d.Design, d.Answer = &model.Design{}, &Answer{}
	if err := d.decode("design.json", d.Design); err != nil {
		return err
	}
	if err := d.Design.Validate(); err != nil {
		return err
	}
	if err := d.decode("solution.json", d.Answer); err != nil {
		return err
	}
	a := d.Answer
	if len(a.Reference) == 0 || a.Why == "" || len(a.Second) == 0 || len(a.Wrong) == 0 || len(a.FailsAtStart) == 0 {
		return errors.New("solution.json needs the reference, why, a second design, wrong designs and failsAtStart")
	}
	scenarios := func(ids []string) error {
		for _, id := range ids {
			if !slices.ContainsFunc(d.Design.Scenarios, func(s model.Scenario) bool { return s.ID == id }) {
				return fmt.Errorf("there is no scenario %q", id)
			}
		}
		return nil
	}
	made := func(ids []string) error {
		for i, id := range ids {
			change, ok := d.Design.Find(id)
			if !ok || slices.Contains(ids[:i], id) {
				return fmt.Errorf("solution.json: change %q is unknown or listed twice", id)
			}
			for _, need := range change.Needs {
				if !slices.Contains(ids, need) {
					return fmt.Errorf("solution.json: %s needs %s", id, need)
				}
			}
		}
		return nil
	}
	if err := errors.Join(made(a.Reference), made(a.Second), scenarios(a.FailsAtStart)); err != nil {
		return err
	}
	for _, w := range a.Wrong {
		if !validID.MatchString(w.Name) || w.Why == "" || len(w.Fails) == 0 {
			return fmt.Errorf("wrong design %q needs a name, why and the scenarios it fails", w.Name)
		}
		if err := errors.Join(made(w.Changes), scenarios(w.Fails)); err != nil {
			return err
		}
	}
	return nil
}

// DesignJSON is the design as design.json holds it: everything there may be
// shown to the learner.
func (d *Drill) DesignJSON() ([]byte, error) { return fs.ReadFile(d.files, "design.json") }

// judge works out every scenario for the design with the chosen changes.
func (d *Drill) judge(chosen []string) Result {
	design := &DesignResult{Spent: d.Design.Cost(chosen), Budget: d.Design.Budget}
	result := Result{Design: design, Passed: design.Spent <= design.Budget}
	for _, s := range d.Design.Scenarios {
		outcome := d.Design.Evaluate(chosen, s)
		result.Passed = result.Passed && outcome.Passed()
		design.Scenarios = append(design.Scenarios, outcome)
	}
	return result
}

// Choices are the changes the learner has made, with what they said of each.
func (r *Runner) Choices(id string) ([]state.Choice, error) {
	saved, err := state.LoadDrills(r.Home)
	if err != nil {
		return nil, err
	}
	return saved.Designs[id], nil
}

func chosen(choices []state.Choice) []string {
	ids := make([]string, len(choices))
	for i, c := range choices {
		ids[i] = c.ID
	}
	return ids
}

// Change makes one change to the design. because is the learner's sentence on
// what it gives up: it is kept and shown, and not marked.
func (r *Runner) Change(d *Drill, id, because string) (model.Change, error) {
	if because = sentence(because); because == "" {
		if _, ok := d.Design.Find(id); ok {
			return model.Change{}, ErrNoReason
		}
	}
	return r.choose(d, id, because)
}

// Choose makes one change whose sentence is still to come, as on a screen where
// a box is ticked first. A design is not checked until Explain has given it.
func (r *Runner) Choose(d *Drill, id string) error {
	_, err := r.choose(d, id, "")
	return err
}

// Explain keeps the learner's sentence on a change already made. It may be empty
// while they write it again.
func (r *Runner) Explain(d *Drill, id, because string) error {
	return state.UpdateDrills(r.Home, func(s *state.Drills) error {
		if s.Drills[d.ID] == nil {
			return ErrNotStarted
		}
		i := slices.IndexFunc(s.Designs[d.ID], func(c state.Choice) bool { return c.ID == id })
		if i < 0 {
			return ErrNotChosen
		}
		s.Designs[d.ID][i].Because = sentence(because)
		return nil
	})
}

// sentence is one line of the learner's own text, safe to print later.
func sentence(text string) string {
	return strings.Join(strings.Fields(Clean(text)), " ")
}

func (r *Runner) choose(d *Drill, id, because string) (model.Change, error) {
	change, ok := d.Design.Find(id)
	if !ok {
		return change, ErrUnknownChange
	}
	return change, state.UpdateDrills(r.Home, func(s *state.Drills) error {
		if s.Drills[d.ID] == nil {
			return ErrNotStarted
		}
		made := chosen(s.Designs[d.ID])
		if slices.Contains(made, id) {
			return ErrChosen
		}
		var needs []string
		for _, need := range change.Needs {
			if !slices.Contains(made, need) {
				needs = append(needs, need)
			}
		}
		if len(needs) > 0 {
			return &NeedsError{needs}
		}
		s.Designs[d.ID] = append(s.Designs[d.ID], state.Choice{ID: id, Because: because})
		return nil
	})
}

// Undo takes a change back, and with it those that need it. It returns the ids
// taken back.
func (r *Runner) Undo(d *Drill, id string) (gone []string, err error) {
	if _, ok := d.Design.Find(id); !ok {
		return nil, ErrUnknownChange
	}
	err = state.UpdateDrills(r.Home, func(s *state.Drills) error {
		if s.Drills[d.ID] == nil {
			return ErrNotStarted
		}
		made := chosen(s.Designs[d.ID])
		if !slices.Contains(made, id) {
			return ErrNotChosen
		}
		left := d.Design.Without(made, id)
		s.Designs[d.ID] = slices.DeleteFunc(s.Designs[d.ID], func(c state.Choice) bool {
			if slices.Contains(left, c.ID) {
				return false
			}
			gone = append(gone, c.ID)
			return true
		})
		return nil
	})
	return gone, err
}

// verifyDesign proves that the design as given fails the stated scenarios, that
// the reference and a second, different design pass within the budget, that
// making every change costs more than the budget, that undoing any one change of
// the reference fails a scenario, and that each wrong design fails as stated.
func (d *Drill) verifyDesign(say func(string)) error {
	failed := func(made []string) []string {
		var ids []string
		for _, o := range d.judge(made).Design.Scenarios {
			if !o.Passed() {
				ids = append(ids, o.ID)
			}
		}
		return ids
	}
	a := d.Answer
	if got := failed(nil); !slices.Equal(got, a.FailsAtStart) {
		return fmt.Errorf("the design as given fails %v, not %v", got, a.FailsAtStart)
	}
	say("the design as given fails " + strings.Join(a.FailsAtStart, ", "))
	same := func(x, y []string) bool {
		return slices.Equal(slices.Sorted(slices.Values(x)), slices.Sorted(slices.Values(y)))
	}
	if same(a.Reference, a.Second) {
		return errors.New("the second design is the reference")
	}
	for name, made := range map[string][]string{"reference": a.Reference, "second": a.Second} {
		if result := d.judge(made); !result.Passed {
			return fmt.Errorf("%s does not pass: fails %v, costs %d of %d", name, failed(made), result.Design.Spent, result.Design.Budget)
		}
	}
	say(fmt.Sprintf("reference passes at %d of %d points, second at %d", d.Design.Cost(a.Reference), d.Design.Budget, d.Design.Cost(a.Second)))
	var every []string
	for _, c := range d.Design.Changes {
		every = append(every, c.ID)
	}
	if all := d.Design.Cost(every); all <= d.Design.Budget {
		return fmt.Errorf("making every change costs %d, within the budget of %d", all, d.Design.Budget)
	}
	say(fmt.Sprintf("every change together costs %d", d.Design.Cost(every)))
	for _, id := range a.Reference {
		if len(failed(d.Design.Without(a.Reference, id))) == 0 {
			return fmt.Errorf("the reference passes without %s, so that change is not needed", id)
		}
	}
	say(fmt.Sprintf("undoing any one of the %d changes of the reference fails a scenario", len(a.Reference)))
	for _, w := range a.Wrong {
		got := failed(w.Changes)
		for _, id := range w.Fails {
			if !slices.Contains(got, id) {
				return fmt.Errorf("wrong/%s passes %s, which should fail: %s", w.Name, id, w.Why)
			}
		}
		say(fmt.Sprintf("wrong/%s fails %s", w.Name, strings.Join(w.Fails, ", ")))
	}
	return nil
}
