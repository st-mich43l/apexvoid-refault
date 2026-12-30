// Package cli implements the refault commands.
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/diff"
	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/interview"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/practice"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

const usage = `refault: real production outages, rebuilt as labs you run and fix

Usage: refault <command> [arguments]

Work on a lab
  list                 Show every lab and your progress
  list --role <role>   Show the path of labs for a role, and your progress
  start <lab>          Start a lab, or resume it with your edits (--yes agrees
                       to a lab that needs wide permissions)
  brief                Show what happened and what must be true at the end
  shell [service]      Open a shell inside the running lab
  logs [service]       Show recent logs
  questions            List the questions about this outage
  answer <id> <value>  Answer one; --reveal instead of a value shows the answer
  predict "<cause>"    Write down what you think is wrong
  hint                 Show the next hint (needs a prediction first)
  check                Replay the failure and test your fix
  solution [--yes]     Compare your files with the reference fix

Practise an interview
  interview            Start one; "refault interview help" shows its commands

Manage it
  status               Show your progress and the running containers
  stop                 Stop the lab and keep your work
  reset [--yes]        Delete your edits and lab data, back to the broken state
  version              Print the version
`

type App struct {
	In      io.Reader
	Out     io.Writer
	Version string

	catalogue fs.FS // Where labs are read from. Tests set it.
	labs      []*lab.Lab
	state     *state.State
	prefix    string // Keeps verify-lab projects apart from the learner's.

	reader *bufio.Reader            // One reader for the prompts of an interview.
	clock  func() interview.Reading // Set by tests.
	pick   func(n int) int          // Set by tests.
}

// ErrChecksFailed makes the process exit with 1 without printing an error.
var ErrChecksFailed = errors.New("checks failed")

func (a *App) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		fmt.Fprint(a.Out, usage)
		return nil
	}
	name, rest := args[0], args[1:]
	switch name {
	case "help", "-h", "--help":
		fmt.Fprint(a.Out, usage)
		return nil
	case "version", "--version":
		fmt.Fprintln(a.Out, a.Version)
		return nil
	}

	var err error
	if a.catalogue == nil {
		a.catalogue = refault.Labs
	}
	if a.labs, err = lab.LoadAll(a.catalogue); err != nil {
		return err
	}
	home, err := state.Home()
	if err != nil {
		return err
	}
	if a.state, err = state.Load(home); err != nil {
		return err
	}

	switch name {
	case "list":
		return a.list(rest)
	case "start":
		return a.start(ctx, rest)
	case "interview": // Separate from the learner's labs and their progress.
		return a.interview(ctx, rest)
	case "verify-lab": // For CI: proves the broken state fails and the fix passes.
		return a.verify(ctx, rest)
	}

	commands := map[string]func(context.Context, *lab.Lab, []string) error{
		"brief": a.brief, "shell": a.shell, "logs": a.logs, "predict": a.predict,
		"hint": a.hint, "check": a.check, "solution": a.solution,
		"questions": a.questions, "answer": a.answer,
		"status": a.status, "stop": a.stop, "reset": a.reset,
	}
	run, ok := commands[name]
	if !ok {
		return fmt.Errorf("unknown command %q. Run `refault help` to see them all", name)
	}
	if a.state.Active == "" || a.state.Labs[a.state.Active] == nil {
		return errors.New("no lab started yet. Run `refault list`, then `refault start <lab>`")
	}
	l, err := a.find(a.state.Active)
	if err != nil {
		return err
	}
	return run(ctx, l, rest)
}

func (a *App) find(id string) (*lab.Lab, error) {
	for _, l := range a.labs {
		if l.ID == id {
			return l, nil
		}
	}
	return nil, fmt.Errorf("no lab called %q. Run `refault list` to see them all", id)
}

func (a *App) project(l *lab.Lab) docker.Project {
	return docker.Project{Name: a.prefix + "refault-" + l.ID, Dir: a.state.Workspace(l.ID), Out: a.Out}
}

// progress says where the learner is with a lab.
func (a *App) progress(id string) string {
	p := a.state.Labs[id]
	switch {
	case p == nil:
		return "not started"
	case p.PassedAt == nil:
		return "in progress"
	}
	outcome := p.Outcome
	if outcome == "" { // Passed before outcomes were recorded.
		outcome = "passed"
	}
	return fmt.Sprintf("%s on %s, hints used: %d", outcome, p.PassedAt.Format("2006-01-02"), p.HintsUsed)
}

func (a *App) list(args []string) error {
	if len(args) > 0 {
		if len(args) != 2 || args[0] != "--role" {
			return errors.New("usage: refault list, or refault list --role <role>")
		}
		return a.listRole(args[1])
	}
	for _, l := range a.labs {
		fmt.Fprintf(a.Out, "%s  (%s, about %d min, %d MB of memory, %s)\n  %s\n", l.ID, l.Track, l.Minutes, l.Memory, a.progress(l.ID), l.Summary)
		if l.Elevated {
			fmt.Fprintln(a.Out, "  Needs a container with wide permissions. `refault start` asks first.")
		}
	}
	return nil
}

// listRole shows a role's path in order, with the learner's progress.
func (a *App) listRole(id string) error {
	role, err := a.role(id)
	if err != nil {
		return err
	}
	var rounds []string
	for _, id := range role.Rounds {
		r, _ := interview.FindRound(id)
		rounds = append(rounds, r.ID)
	}
	fmt.Fprintf(a.Out, "%s\n%s\nInterview rounds that matter most: %s\n\n", role.Name, role.Why, strings.Join(rounds, ", "))
	passed, next := 0, ""
	for i, id := range role.Labs {
		l, err := a.find(id)
		if err != nil {
			return err
		}
		if p := a.state.Labs[id]; p != nil && p.PassedAt != nil {
			passed++
		} else if next == "" {
			next = id
		}
		content, err := interview.Load(l)
		if err != nil {
			return err
		}
		practice := ""
		if content == nil {
			practice = ", no interview practice"
		}
		fmt.Fprintf(a.Out, "%2d. %s  (%s, about %d min, %s%s)\n    %s\n", i+1, l.ID, l.Level, l.Minutes, a.progress(id), practice, l.Title)
	}
	fmt.Fprintf(a.Out, "\nPassed %d of %d.", passed, len(role.Labs))
	if next != "" {
		fmt.Fprintf(a.Out, " Next: refault start %s", next)
	}
	fmt.Fprintf(a.Out, "\nPractise the interview: refault interview --role %s --level mid\n", role.ID)
	if role.Thin() {
		noun := "labs"
		if len(role.Labs) == 1 {
			noun = "lab"
		}
		fmt.Fprintf(a.Out, "\nThis path has %d %s, too few to prepare for this role from. Nothing unrelated was added to fill it.\n", len(role.Labs), noun)
	}
	return nil
}

func (a *App) start(ctx context.Context, args []string) error {
	yes := len(args) == 2 && args[1] == "--yes"
	if len(args) != 1 && !yes {
		return errors.New("usage: refault start <lab> [--yes]")
	}
	l, err := a.find(args[0])
	if err != nil {
		return err
	}
	if err := docker.Preflight(ctx); err != nil {
		return err
	}
	if ok, err := a.consent(l, "This lab", yes); !ok {
		return err
	}
	dir := a.state.Workspace(l.ID)
	_, statErr := os.Stat(dir)
	resumed := !errors.Is(statErr, os.ErrNotExist)
	if !resumed {
		if err := l.Unpack(dir); err != nil {
			return err
		}
	}
	if a.state.Labs[l.ID] == nil {
		a.state.Labs[l.ID] = &state.Progress{StartedAt: time.Now().UTC()}
	}
	a.state.Active = l.ID

	// Save the expected values while the system still shows them. On a resume,
	// read them before the rebuild applies the learner's changes.
	s := a.session(l)
	if resumed {
		a.wake(ctx, l, s)
		_ = s.Capture(ctx) // There may be no containers yet.
	}
	if err := a.state.Save(); err != nil {
		return err
	}
	if err := a.project(l).Up(ctx); err != nil {
		return fmt.Errorf("the lab did not start: %w", err)
	}
	// Reading them now is safe only if the system just built is the broken one.
	if s.PendingProbes() && l.Unchanged(dir) {
		captureErr := s.Capture(ctx)
		if err := a.state.Save(); err != nil {
			return err
		}
		if captureErr != nil {
			fmt.Fprintf(a.Out, "Note: %v\n", captureErr)
		}
	}
	fmt.Fprintln(a.Out)
	if err := a.brief(ctx, l, nil); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "\nYour files: %s\nLook around with `refault shell`, answer `refault questions`, and write down a cause with `refault predict`.\n", dir)
	return nil
}

// consent asks, once for each lab, before containers with wide permissions run.
// It returns false when nothing may be started.
func (a *App) consent(l *lab.Lab, subject string, yes bool) (bool, error) {
	if !l.Elevated || slices.Contains(a.state.Agreed, l.ID) {
		return true, nil
	}
	fmt.Fprintf(a.Out, "%s needs a container with wide permissions on your computer. It is not a\n"+
		"privileged container, but the difference is small: a program that set out to\n"+
		"break out of it could probably take control of your computer. Start it only\n"+
		"where you accept that. You are asked once for each lab.\n", subject)
	if !yes && !a.confirm("Start it?") {
		fmt.Fprintln(a.Out, "Nothing was started.")
		return false, nil
	}
	a.state.Agreed = append(a.state.Agreed, l.ID)
	if err := a.state.Save(); err != nil {
		return false, err
	}
	return true, nil
}

func (a *App) brief(_ context.Context, l *lab.Lab, _ []string) error {
	text, err := l.Text("BRIEF.md")
	if err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "# %s\n\n%s", l.Title, text)
	return nil
}

func (a *App) shell(ctx context.Context, l *lab.Lab, args []string) error {
	service := l.Shell
	if len(args) > 0 {
		service = args[0]
	}
	return shellError(a.project(l).Shell(ctx, service))
}

func shellError(err error) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() != 1 {
		return nil // The status of the learner's last command, not a refault error.
	}
	return err
}

func (a *App) logs(ctx context.Context, l *lab.Lab, args []string) error {
	return a.project(l).Logs(ctx, args...)
}

func (a *App) status(ctx context.Context, l *lab.Lab, _ []string) error {
	s := a.session(l)
	fmt.Fprintf(a.Out, "%s\n", l.Title)
	for i, step := range s.Steps() {
		mark := "to do"
		if step.Done {
			mark = "done"
		}
		fmt.Fprintf(a.Out, "  %d. %-12s %-6s %s\n", i+1, step.Name, mark, step.Detail)
	}
	if s.Progress.Outcome != "" {
		fmt.Fprintf(a.Out, "Result: %s\n", s.Progress.Outcome)
	}
	fmt.Fprintln(a.Out)
	return a.project(l).Status(ctx)
}

func (a *App) stop(ctx context.Context, l *lab.Lab, _ []string) error {
	// A lab with wide permissions leaves nothing behind. It is built again from
	// the learner's files.
	if l.Elevated {
		if err := a.project(l).Destroy(ctx); err != nil {
			return err
		}
		fmt.Fprintf(a.Out, "Stopped. The containers and their data are removed, and your files are kept.\n"+
			"`refault start %s` builds the lab again from them.\n", l.ID)
		return nil
	}
	if err := a.project(l).Stop(ctx); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "Stopped. Your work is kept. Resume with `refault start %s`.\n", l.ID)
	return nil
}

func (a *App) session(l *lab.Lab) practice.Session {
	return practice.Session{Lab: l, Progress: a.state.Labs[l.ID], Probe: a.project(l).Probe}
}

// wake starts stopped containers, without rebuilding them, when evidence still
// has to be read. A rebuild would read it from the learner's changed system.
func (a *App) wake(ctx context.Context, l *lab.Lab, s practice.Session) {
	if s.PendingProbes() {
		p := a.project(l)
		p.Out = io.Discard
		_ = p.Start(ctx) // If this fails, the probe reports why.
	}
}

func (a *App) predict(_ context.Context, l *lab.Lab, args []string) error {
	if err := a.session(l).Predict(strings.Join(args, " ")); err != nil {
		return errors.New("say what you think is wrong, for example: refault predict \"the disk is full\"")
	}
	if err := a.state.Save(); err != nil {
		return err
	}
	fmt.Fprintln(a.Out, "Saved. Now find evidence for it, or against it. `refault questions` shows what is open.")
	return nil
}

func (a *App) hint(_ context.Context, l *lab.Lab, _ []string) error {
	hint, ok, err := a.session(l).NextHint()
	if err != nil {
		return errors.New("write down a cause first, even a rough one: refault predict \"...\"")
	}
	if !ok {
		fmt.Fprintln(a.Out, "No more hints. `refault solution` shows the reference fix.")
		return nil
	}
	fmt.Fprintf(a.Out, "Hint %d of %d\n%s\n", hint.Number, hint.Total, hint.Text)
	return a.state.Save()
}

var stageNames = map[string]string{
	lab.StageEvidence:   "Investigate",
	lab.StageCause:      "Diagnose",
	lab.StagePrevention: "Prevent",
}

func (a *App) questions(_ context.Context, l *lab.Lab, _ []string) error {
	stage := ""
	for _, q := range a.session(l).Questions() {
		if q.Stage != stage {
			stage = q.Stage
			fmt.Fprintf(a.Out, "%s\n", stageNames[stage])
		}
		status := "open"
		switch {
		case q.Solved:
			status = "answered"
		case q.Revealed:
			status = "shown"
		case q.Locked:
			status = "locked"
		}
		fmt.Fprintf(a.Out, "  [%s] %s: %s\n", status, q.ID, q.Prompt)
		switch {
		case q.Locked:
			fmt.Fprintln(a.Out, "      Write down a cause first (refault predict \"...\"), or pass the checks.")
		case !q.Solved && !q.Revealed:
			for _, o := range q.Options {
				fmt.Fprintf(a.Out, "      %-16s %s\n", o.ID, o.Text)
			}
		}
	}
	fmt.Fprintln(a.Out, "\nAnswer with `refault answer <id> <value>`. For a choice, the value is the option's name.")
	return nil
}

func (a *App) answer(ctx context.Context, l *lab.Lab, args []string) error {
	if len(args) < 2 {
		return errors.New("usage: refault answer <id> <value>, or refault answer <id> --reveal")
	}
	id, value := args[0], strings.Join(args[1:], " ")
	s := a.session(l)
	a.wake(ctx, l, s)

	if value == "--reveal" {
		shown, err := s.Reveal(ctx, id)
		if err != nil {
			return explain(err, l, id)
		}
		if err := a.state.Save(); err != nil {
			return err
		}
		if shown.Option != "" {
			fmt.Fprintf(a.Out, "Answer: %s (%s)\n", shown.Option, shown.Answer)
		} else {
			fmt.Fprintf(a.Out, "Answer: %s\n", shown.Answer)
		}
		fmt.Fprintln(a.Out, shown.Explanation)
		return nil
	}

	mark, err := s.Answer(ctx, id, value)
	if err != nil {
		return explain(err, l, id)
	}
	if err := a.state.Save(); err != nil {
		return err
	}
	if mark.Correct {
		fmt.Fprintf(a.Out, "Right.\n%s\n", mark.Explanation)
		return nil
	}
	if mark.Feedback == "" {
		mark.Feedback = "That does not match what your lab shows. Look again."
	}
	fmt.Fprintf(a.Out, "Not that. %s\nTry again, or see it with `refault answer %s --reveal`.\n", mark.Feedback, id)
	return nil
}

// explain turns a rule of the practice package into what to type next.
func explain(err error, l *lab.Lab, id string) error {
	var probe *practice.ProbeError
	switch {
	case errors.Is(err, practice.ErrUnknownQuestion):
		return fmt.Errorf("no question called %q. Run `refault questions` to see them", id)
	case errors.Is(err, practice.ErrLocked):
		return fmt.Errorf("%q is locked. Write down a cause first (refault predict \"...\"), or pass the checks", id)
	case errors.Is(err, practice.ErrNotAnOption):
		return errors.New("that is not one of the options. `refault questions` lists them")
	case errors.As(err, &probe):
		return fmt.Errorf("%w\nIs the lab running? `refault start %s` starts it", err, l.ID)
	}
	return err
}

func (a *App) check(ctx context.Context, l *lab.Lab, _ []string) error {
	// Read the evidence before the learner's changes are applied.
	s := a.session(l)
	a.wake(ctx, l, s)
	captureErr := s.Capture(ctx)
	if err := a.state.Save(); err != nil {
		return err
	}
	if captureErr != nil {
		fmt.Fprintf(a.Out, "Note: %v\n", captureErr)
	}

	failed, err := a.runChecks(ctx, l)
	if err != nil {
		return err
	}
	if failed > 0 {
		fmt.Fprintf(a.Out, "\n%d of %d checks failed.\n", failed, len(l.Checks))
		return ErrChecksFailed
	}
	s.RecordPass(time.Now().UTC())
	if err := a.state.Save(); err != nil {
		return err
	}
	fmt.Fprintln(a.Out, "\nAll checks passed.")
	if s.Progress.Outcome != "" {
		fmt.Fprintf(a.Out, "Result: %s\n", s.Progress.Outcome)
	}
	if s.Progress.Prediction != "" {
		fmt.Fprintf(a.Out, "Your prediction was: %s\n", s.Progress.Prediction)
	}
	var open []string
	for _, q := range s.Questions() {
		if !q.Solved && !q.Revealed {
			open = append(open, q.ID)
		}
	}
	if len(open) > 0 {
		fmt.Fprintf(a.Out, "Still to answer: %s. See `refault questions`.\n", strings.Join(open, ", "))
	}
	fmt.Fprintln(a.Out, "Then `refault solution` compares your files with the reference and tells what happened.")
	return nil
}

func (a *App) runChecks(ctx context.Context, l *lab.Lab) (failed int, err error) {
	results, err := a.runCheckList(ctx, a.project(l), l, l.Checks)
	for _, passed := range results {
		if !passed {
			failed++
		}
	}
	return failed, err
}

// runCheckList applies the files in the project's folder and runs the checks,
// reporting each one as it goes.
func (a *App) runCheckList(ctx context.Context, p docker.Project, l *lab.Lab, checks []lab.Check) ([]bool, error) {
	quiet := p
	var log strings.Builder
	quiet.Out = &log
	fmt.Fprintln(a.Out, "Applying your changes and replaying the failure...")
	if err := quiet.Up(ctx); err != nil {
		return nil, fmt.Errorf("the lab did not start with your changes: %w\n%s", err, log.String())
	}
	var results []bool
	for _, c := range checks {
		script, err := l.CheckScript(c)
		if err != nil {
			return nil, err
		}
		passed, output, err := p.Exec(ctx, c.Service, script)
		if err != nil {
			return nil, err
		}
		results = append(results, passed)
		if passed {
			fmt.Fprintf(a.Out, "PASS  %s\n", c.Title)
			continue
		}
		fmt.Fprintf(a.Out, "FAIL  %s\n", c.Title)
		for _, line := range strings.Split(output, "\n") {
			fmt.Fprintf(a.Out, "      %s\n", line)
		}
	}
	return results, nil
}

func (a *App) postmortem(l *lab.Lab) error {
	text, err := l.Text("POSTMORTEM.md")
	if err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "\n%s", text)
	return nil
}

func (a *App) solution(_ context.Context, l *lab.Lab, args []string) error {
	s := a.session(l)
	if !s.Passed() && !(len(args) > 0 && args[0] == "--yes") {
		if !a.confirm("Your fix has not passed the checks. Seeing the reference now is recorded as \"" +
			practice.SolvedAfterAnswer + "\". Continue?") {
			fmt.Fprintln(a.Out, "Nothing shown.")
			return nil
		}
	}
	files, err := s.Compare(a.state.Workspace(l.ID))
	if err != nil {
		return err
	}
	s.ShowSolution()
	if err := a.state.Save(); err != nil {
		return err
	}
	if s.Passed() {
		fmt.Fprintln(a.Out, "Your fix passed. The reference is one other way to do it.")
	}
	for _, f := range files {
		fmt.Fprintf(a.Out, "\n== %s\n%s\n\n", f.Name, f.Why)
		if f.Missing {
			fmt.Fprintln(a.Out, "Your workspace has no such file.")
		}
		if d := diff.Unified("yours/"+f.Name, "reference/"+f.Name, f.Yours, f.Reference); d != "" {
			fmt.Fprint(a.Out, d)
		} else {
			fmt.Fprintln(a.Out, "Your file is the same as the reference.")
		}
	}
	return a.postmortem(l)
}

func (a *App) confirm(question string) bool {
	fmt.Fprintf(a.Out, "%s [y/N] ", question)
	answer, _ := a.input().ReadString('\n')
	s := strings.ToLower(strings.TrimSpace(answer))
	return s == "y" || s == "yes"
}

func (a *App) reset(ctx context.Context, l *lab.Lab, args []string) error {
	dir := a.state.Workspace(l.ID)
	if len(args) == 0 || args[0] != "--yes" {
		if !a.confirm(fmt.Sprintf("This deletes your edits in %s and all lab data. Continue?", dir)) {
			fmt.Fprintln(a.Out, "Nothing changed.")
			return nil
		}
	}
	if err := a.destroy(ctx, l); err != nil {
		return err
	}
	delete(a.state.Labs, l.ID)
	if err := a.state.Save(); err != nil {
		return err
	}
	return a.start(ctx, []string{l.ID})
}

func (a *App) destroy(ctx context.Context, l *lab.Lab) error {
	dir := a.state.Workspace(l.ID)
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err := a.project(l).Destroy(ctx); err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

// verify runs in a temporary home and never touches the learner's own labs.
func (a *App) verify(ctx context.Context, args []string) (err error) {
	if len(args) != 1 {
		return errors.New("usage: refault verify-lab <lab>")
	}
	l, err := a.find(args[0])
	if err != nil {
		return err
	}
	if err := docker.Preflight(ctx); err != nil {
		return err
	}
	home, err := os.MkdirTemp("", "refault-verify-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	if a.state, err = state.Load(home); err != nil {
		return err
	}
	if err := l.Unpack(a.state.Workspace(l.ID)); err != nil {
		return err
	}
	if l.Elevated {
		fmt.Fprintln(a.Out, "Note: this lab runs a container with wide permissions.")
	}
	a.prefix = "verify-"
	p := a.project(l)
	defer func() { err = errors.Join(err, p.Destroy(context.WithoutCancel(ctx))) }()

	fmt.Fprintln(a.Out, "== broken state: probes must work and answers must be marked as written")
	quiet := p
	var log strings.Builder
	quiet.Out = &log
	if err := quiet.Up(ctx); err != nil {
		return fmt.Errorf("the lab did not start: %w\n%s", err, log.String())
	}
	probed, err := practice.Verify(ctx, l, p.Probe, a.state.Workspace(l.ID))
	for _, v := range probed {
		fmt.Fprintf(a.Out, "probe %s: %s\n", v.Question, v.Value)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "%d questions verified\n", len(l.Questions))
	fmt.Fprintln(a.Out, "== broken state: every check must fail")
	failed, err := a.runChecks(ctx, l)
	if err != nil {
		return err
	}
	if failed != len(l.Checks) {
		return fmt.Errorf("%d of %d checks already pass in the broken state", len(l.Checks)-failed, len(l.Checks))
	}
	if err := l.ApplySolution(a.state.Workspace(l.ID)); err != nil {
		return err
	}
	fmt.Fprintln(a.Out, "== reference fix: every check must pass")
	if failed, err = a.runChecks(ctx, l); err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d checks fail with the reference fix", failed)
	}
	fmt.Fprintln(a.Out, "== lab verified")
	return nil
}
