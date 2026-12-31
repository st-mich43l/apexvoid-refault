// Package runner does with a lab what the command line and `refault ui` both do.
// It asks nothing and names no command: each interface words its own questions
// and results.
//
// Another process may be working at the same time, so every change to the saved
// progress is made with state.Update, and Docker never runs inside one.
package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/practice"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

var (
	ErrUnknownLab = errors.New("there is no lab with that name")
	ErrNoActive   = errors.New("no lab is started")
	// ErrNotStarted means the lab has no progress, for one because another
	// process has just reset it.
	ErrNotStarted = errors.New("the lab is not started any more")
)

type Runner struct {
	Labs []*lab.Lab
	Home string    // Where the state and the learner's files are.
	Out  io.Writer // What Docker and the checks print, as it happens.
	// Prefix keeps the Compose projects of verify-lab apart from the learner's.
	Prefix string
}

// State reads the saved progress as it is now.
func (r *Runner) State() (*state.State, error) { return state.Load(r.Home) }

func (r *Runner) update(change func(*state.State) error) error {
	_, err := state.Update(r.Home, change)
	return err
}

// change changes the progress of one lab.
func (r *Runner) change(l *lab.Lab, edit func(*state.Progress) error) error {
	return r.update(func(s *state.State) error {
		p := s.Labs[l.ID]
		if p == nil {
			return ErrNotStarted
		}
		return edit(p)
	})
}

func (r *Runner) Find(id string) (*lab.Lab, error) {
	for _, l := range r.Labs {
		if l.ID == id {
			return l, nil
		}
	}
	return nil, ErrUnknownLab
}

// Active is the lab the learner is working on.
func (r *Runner) Active() (*lab.Lab, error) {
	s, err := r.State()
	if err != nil {
		return nil, err
	}
	if s.Active == "" || s.Labs[s.Active] == nil {
		return nil, ErrNoActive
	}
	return r.Find(s.Active)
}

// Workspace is the folder with the learner's files of a lab.
func (r *Runner) Workspace(id string) string { return state.Workspace(r.Home, id) }

func (r *Runner) Project(l *lab.Lab) docker.Project {
	return docker.Project{Name: r.Prefix + "refault-" + l.ID, Dir: r.Workspace(l.ID), Out: r.Out}
}

// Session is the learner's work on a lab, for reading. Changes made to it are
// not saved: the methods of Runner do that.
func (r *Runner) Session(l *lab.Lab) (practice.Session, error) {
	s, err := r.State()
	if err != nil {
		return practice.Session{}, err
	}
	p := s.Labs[l.ID]
	if p == nil {
		return practice.Session{}, ErrNotStarted
	}
	return practice.Session{Lab: l, Progress: p, Probe: r.Project(l).Probe}, nil
}

// ConfirmSolution is what a learner confirms to see the reference before the
// checks have passed.
const ConfirmSolution = "Your fix has not passed the checks. Seeing the reference now is recorded as \"" +
	practice.SolvedAfterAnswer + "\". Continue?"

// ConfirmReset is what a learner confirms before Reset.
func ConfirmReset(workspace string) string {
	return fmt.Sprintf("This deletes your edits in %s and all lab data. Continue?", workspace)
}

// Consent is what a learner agrees to before a lab with wide permissions runs.
// The subject names the lab, or whatever stands for it.
func Consent(subject string) string {
	return subject + " needs a container with wide permissions on your computer. It is not a\n" +
		"privileged container, but the difference is small: a program that set out to\n" +
		"break out of it could probably take control of your computer. Start it only\n" +
		"where you accept that. You are asked once for each lab."
}

// NeedsConsent reports whether the learner has still to agree. Nothing of such a
// lab may be started before Agree.
func (r *Runner) NeedsConsent(l *lab.Lab) (bool, error) {
	if !l.Elevated {
		return false, nil
	}
	s, err := r.State()
	if err != nil {
		return false, err
	}
	return !slices.Contains(s.Agreed, l.ID), nil
}

// Agree records, once, that the learner accepts the permissions of a lab.
func (r *Runner) Agree(l *lab.Lab) error {
	return r.update(func(s *state.State) error {
		if !slices.Contains(s.Agreed, l.ID) {
			s.Agreed = append(s.Agreed, l.ID)
		}
		return nil
	})
}

// Start starts a lab, or resumes it with the learner's files, and makes it the
// active one. The caller has checked Docker and asked for consent.
func (r *Runner) Start(ctx context.Context, l *lab.Lab) error {
	dir := r.Workspace(l.ID)
	_, statErr := os.Stat(dir)
	resumed := !errors.Is(statErr, fs.ErrNotExist)
	if !resumed {
		if err := l.Unpack(dir); err != nil {
			return err
		}
	}
	err := r.update(func(s *state.State) error {
		if s.Labs[l.ID] == nil {
			s.Labs[l.ID] = &state.Progress{StartedAt: time.Now().UTC()}
		}
		s.Active = l.ID
		return nil
	})
	if err != nil {
		return err
	}

	// Save the expected values while the system still shows them. On a resume,
	// read them before the rebuild applies the learner's changes.
	if resumed {
		r.wake(ctx, l)
		_ = r.capture(ctx, l) // There may be no containers yet.
	}
	if err := r.Project(l).Up(ctx); err != nil {
		return fmt.Errorf("the lab did not start: %w", err)
	}
	// Reading them now is safe only if the system just built is the broken one.
	s, err := r.Session(l)
	if err != nil {
		return err
	}
	if s.PendingProbes() && l.Unchanged(dir) {
		if err := r.capture(ctx, l); err != nil {
			fmt.Fprintf(r.Out, "Note: %v\n", err)
		}
	}
	return nil
}

// Stop stops the lab and keeps the learner's files. A lab with wide permissions
// leaves nothing behind, and reports that its containers and data are removed.
func (r *Runner) Stop(ctx context.Context, l *lab.Lab) (removed bool, err error) {
	if l.Elevated {
		return true, r.Project(l).Destroy(ctx)
	}
	return false, r.Project(l).Stop(ctx)
}

// Reset deletes the learner's files, the lab's data and the progress. Start
// brings back the broken system.
func (r *Runner) Reset(ctx context.Context, l *lab.Lab) error {
	dir := r.Workspace(l.ID)
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		if err := r.Project(l).Destroy(ctx); err != nil {
			return err
		}
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
	}
	return r.update(func(s *state.State) error {
		delete(s.Labs, l.ID)
		return nil
	})
}

func (r *Runner) Logs(ctx context.Context, l *lab.Lab, services ...string) error {
	return r.Project(l).Logs(ctx, services...)
}

// wake starts stopped containers, without rebuilding them, when evidence still
// has to be read. A rebuild would read it from the learner's changed system.
func (r *Runner) wake(ctx context.Context, l *lab.Lab) {
	s, err := r.Session(l)
	if err == nil && s.PendingProbes() {
		p := r.Project(l)
		p.Out = io.Discard
		_ = p.Start(ctx) // If this fails, the probe reports why.
	}
}

// capture reads the expected values that are not saved yet, and saves them.
func (r *Runner) capture(ctx context.Context, l *lab.Lab) error {
	s, err := r.Session(l)
	if err != nil {
		return err
	}
	problem := s.Capture(ctx)
	saved := r.change(l, func(p *state.Progress) error {
		keep(p, s.Progress)
		return nil
	})
	return errors.Join(problem, saved)
}

// keep adds the values read from the lab. The first one saved stays.
func keep(into, from *state.Progress) {
	for id, value := range from.Expected {
		if _, ok := into.Expected[id]; !ok {
			if into.Expected == nil {
				into.Expected = map[string]string{}
			}
			into.Expected[id] = value
		}
	}
}

// replay applies a rule that may need a value from the running lab. It runs
// once on a copy, where it may read it, and again on the latest saved progress.
func (r *Runner) replay(l *lab.Lab, rule func(practice.Session) error) error {
	draft, err := r.Session(l)
	if err != nil {
		return err
	}
	if err := rule(draft); err != nil {
		return err
	}
	return r.change(l, func(p *state.Progress) error {
		keep(p, draft.Progress)
		return rule(practice.Session{Lab: l, Progress: p})
	})
}

// Answer marks one answer, by the rules of internal/practice.
func (r *Runner) Answer(ctx context.Context, l *lab.Lab, id, value string) (mark practice.Mark, err error) {
	r.wake(ctx, l)
	err = r.replay(l, func(s practice.Session) (err error) {
		mark, err = s.Answer(ctx, id, value)
		return err
	})
	return mark, err
}

// Reveal shows an answer and records that it was shown.
func (r *Runner) Reveal(ctx context.Context, l *lab.Lab, id string) (shown practice.Shown, err error) {
	r.wake(ctx, l)
	err = r.replay(l, func(s practice.Session) (err error) {
		shown, err = s.Reveal(ctx, id)
		return err
	})
	return shown, err
}

func (r *Runner) Predict(l *lab.Lab, text string) error {
	return r.change(l, func(p *state.Progress) error {
		return practice.Session{Lab: l, Progress: p}.Predict(text)
	})
}

// NextHint returns the next hint, or false when all have been shown.
func (r *Runner) NextHint(l *lab.Lab) (hint practice.Hint, ok bool, err error) {
	err = r.change(l, func(p *state.Progress) (err error) {
		hint, ok, err = practice.Session{Lab: l, Progress: p}.NextHint()
		return err
	})
	return hint, ok, err
}

// Result is one check after it has run.
type Result struct {
	ID, Title string
	Passed    bool
	Output    string // What the check said when it failed.
}

// Checked is what came of checking a fix.
type Checked struct {
	Results []Result
	Failed  int
	Session practice.Session // The progress afterwards, for reading.
}

// Check reads the evidence that is left, applies the learner's files, replays
// the failure and records a pass.
func (r *Runner) Check(ctx context.Context, l *lab.Lab) (Checked, error) {
	var checked Checked
	// Read the evidence before the learner's changes are applied.
	r.wake(ctx, l)
	if err := r.capture(ctx, l); err != nil {
		if errors.Is(err, ErrNotStarted) {
			return checked, err
		}
		fmt.Fprintf(r.Out, "Note: %v\n", err)
	}

	results, err := r.RunChecks(ctx, r.Project(l), l, l.Checks)
	if err != nil {
		return checked, err
	}
	checked.Results = results
	for _, result := range results {
		if !result.Passed {
			checked.Failed++
		}
	}
	if checked.Failed == 0 {
		err := r.change(l, func(p *state.Progress) error {
			practice.Session{Lab: l, Progress: p}.RecordPass(time.Now().UTC())
			return nil
		})
		if err != nil {
			return checked, err
		}
	}
	checked.Session, err = r.Session(l)
	return checked, err
}

// RunChecks applies the files in the project's folder and runs the checks,
// reporting each one as it goes.
func (r *Runner) RunChecks(ctx context.Context, p docker.Project, l *lab.Lab, checks []lab.Check) ([]Result, error) {
	quiet := p
	var log strings.Builder
	quiet.Out = &log
	fmt.Fprintln(r.Out, "Applying your changes and replaying the failure...")
	if err := quiet.Up(ctx); err != nil {
		return nil, fmt.Errorf("the lab did not start with your changes: %w\n%s", err, log.String())
	}
	var results []Result
	for _, c := range checks {
		script, err := l.CheckScript(c)
		if err != nil {
			return nil, err
		}
		passed, output, err := p.Exec(ctx, c.Service, script)
		if err != nil {
			return nil, err
		}
		results = append(results, Result{ID: c.ID, Title: c.Title, Passed: passed})
		if passed {
			fmt.Fprintf(r.Out, "PASS  %s\n", c.Title)
			continue
		}
		results[len(results)-1].Output = output
		fmt.Fprintf(r.Out, "FAIL  %s\n", c.Title)
		for _, line := range strings.Split(output, "\n") {
			fmt.Fprintf(r.Out, "      %s\n", line)
		}
	}
	return results, nil
}

// Comparison is the reference fix beside the learner's files, and what happened
// in the real outage.
type Comparison struct {
	Files      []practice.File
	Postmortem string
	Passed     bool
}

// Compare records that the reference was shown. Before a pass, the caller asks
// the learner to confirm, because that is part of the result.
func (r *Runner) Compare(l *lab.Lab) (Comparison, error) {
	s, err := r.Session(l)
	if err != nil {
		return Comparison{}, err
	}
	c := Comparison{Passed: s.Passed()}
	if c.Files, err = s.Compare(r.Workspace(l.ID)); err != nil {
		return c, err
	}
	err = r.change(l, func(p *state.Progress) error {
		practice.Session{Lab: l, Progress: p}.ShowSolution()
		return nil
	})
	if err != nil {
		return c, err
	}
	c.Postmortem, err = l.Text("POSTMORTEM.md")
	return c, err
}
