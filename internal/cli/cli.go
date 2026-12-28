// Package cli implements the refault commands.
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

const usage = `refault: real production outages, rebuilt as labs you run and fix

Usage: refault <command> [arguments]

Work on a lab
  list                 Show every lab and your progress
  start <lab>          Start a lab, or resume it with your edits
  brief                Show what happened and what must be true at the end
  shell [service]      Open a shell inside the running lab
  logs [service]       Show recent logs
  predict "<cause>"    Write down what you think is wrong
  hint                 Show the next hint (needs a prediction first)
  check                Replay the failure and test your fix
  solution             Show the reference fix and explanation

Manage it
  status               Show the running containers
  stop                 Stop the lab and keep your work
  reset [--yes]        Delete your edits and lab data, back to the broken state
  version              Print the version
`

type App struct {
	In      io.Reader
	Out     io.Writer
	Version string

	labs   []*lab.Lab
	state  *state.State
	prefix string // Keeps verify-lab projects apart from the learner's.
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
	if a.labs, err = lab.LoadAll(refault.Labs); err != nil {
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
		return a.list()
	case "start":
		return a.start(ctx, rest)
	case "verify-lab": // For CI: proves the broken state fails and the fix passes.
		return a.verify(ctx, rest)
	}

	commands := map[string]func(context.Context, *lab.Lab, []string) error{
		"brief": a.brief, "shell": a.shell, "logs": a.logs, "predict": a.predict,
		"hint": a.hint, "check": a.check, "solution": a.solution,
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

func (a *App) list() error {
	for _, l := range a.labs {
		status := "not started"
		if p := a.state.Labs[l.ID]; p != nil {
			status = "in progress"
			if p.PassedAt != nil {
				status = fmt.Sprintf("passed %s, hints used: %d", p.PassedAt.Format("2006-01-02"), p.HintsUsed)
			}
		}
		fmt.Fprintf(a.Out, "%s  (%s, about %d min, %s)\n  %s\n", l.ID, l.Track, l.Minutes, status, l.Summary)
	}
	return nil
}

func (a *App) start(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: refault start <lab>")
	}
	l, err := a.find(args[0])
	if err != nil {
		return err
	}
	if err := docker.Preflight(ctx); err != nil {
		return err
	}
	dir := a.state.Workspace(l.ID)
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		if err := l.Unpack(dir); err != nil {
			return err
		}
	}
	if a.state.Labs[l.ID] == nil {
		a.state.Labs[l.ID] = &state.Progress{StartedAt: time.Now().UTC()}
	}
	a.state.Active = l.ID
	if err := a.state.Save(); err != nil {
		return err
	}
	if err := a.project(l).Up(ctx); err != nil {
		return fmt.Errorf("the lab did not start: %w", err)
	}
	fmt.Fprintln(a.Out)
	if err := a.brief(ctx, l, nil); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "\nYour files: %s\nLook around with `refault shell`, then write down a cause with `refault predict`.\n", dir)
	return nil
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
	err := a.project(l).Shell(ctx, service)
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
	return a.project(l).Status(ctx)
}

func (a *App) stop(ctx context.Context, l *lab.Lab, _ []string) error {
	if err := a.project(l).Stop(ctx); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "Stopped. Your work is kept. Resume with `refault start %s`.\n", l.ID)
	return nil
}

func (a *App) predict(_ context.Context, l *lab.Lab, args []string) error {
	text := strings.TrimSpace(strings.Join(args, " "))
	if text == "" {
		return errors.New("say what you think is wrong, for example: refault predict \"the disk is full\"")
	}
	a.state.Labs[l.ID].Prediction = text
	if err := a.state.Save(); err != nil {
		return err
	}
	fmt.Fprintln(a.Out, "Saved. Now find evidence for it, or against it.")
	return nil
}

func (a *App) hint(_ context.Context, l *lab.Lab, _ []string) error {
	p := a.state.Labs[l.ID]
	if p.Prediction == "" {
		return errors.New("write down a cause first, even a rough one: refault predict \"...\"")
	}
	if p.HintsUsed >= len(l.Hints) {
		fmt.Fprintln(a.Out, "No more hints. `refault solution` shows the reference fix.")
		return nil
	}
	fmt.Fprintf(a.Out, "Hint %d of %d\n%s\n", p.HintsUsed+1, len(l.Hints), l.Hints[p.HintsUsed])
	p.HintsUsed++
	return a.state.Save()
}

func (a *App) check(ctx context.Context, l *lab.Lab, _ []string) error {
	failed, err := a.runChecks(ctx, l)
	if err != nil {
		return err
	}
	if failed > 0 {
		fmt.Fprintf(a.Out, "\n%d of %d checks failed.\n", failed, len(l.Checks))
		return ErrChecksFailed
	}
	p := a.state.Labs[l.ID]
	if p.PassedAt == nil {
		now := time.Now().UTC()
		p.PassedAt = &now
		if err := a.state.Save(); err != nil {
			return err
		}
	}
	fmt.Fprintln(a.Out, "\nAll checks passed.")
	if p.Prediction != "" {
		fmt.Fprintf(a.Out, "Your prediction was: %s\n", p.Prediction)
	}
	return a.postmortem(l)
}

func (a *App) runChecks(ctx context.Context, l *lab.Lab) (failed int, err error) {
	p := a.project(l)
	quiet := p
	var log strings.Builder
	quiet.Out = &log
	fmt.Fprintln(a.Out, "Applying your changes and replaying the failure...")
	if err := quiet.Up(ctx); err != nil {
		return 0, fmt.Errorf("the lab did not start with your changes: %w\n%s", err, log.String())
	}
	for _, c := range l.Checks {
		script, err := l.CheckScript(c)
		if err != nil {
			return 0, err
		}
		passed, output, err := p.Exec(ctx, c.Service, script)
		if err != nil {
			return 0, err
		}
		if passed {
			fmt.Fprintf(a.Out, "PASS  %s\n", c.Title)
			continue
		}
		failed++
		fmt.Fprintf(a.Out, "FAIL  %s\n", c.Title)
		for _, line := range strings.Split(output, "\n") {
			fmt.Fprintf(a.Out, "      %s\n", line)
		}
	}
	return failed, nil
}

func (a *App) postmortem(l *lab.Lab) error {
	text, err := l.Text("POSTMORTEM.md")
	if err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "\n%s", text)
	return nil
}

func (a *App) solution(_ context.Context, l *lab.Lab, _ []string) error {
	fmt.Fprintf(a.Out, "Reference fix: https://github.com/st-mich43l/apexvoid-refault/tree/main/labs/%s/solution\n", l.ID)
	return a.postmortem(l)
}

func (a *App) reset(ctx context.Context, l *lab.Lab, args []string) error {
	dir := a.state.Workspace(l.ID)
	if len(args) == 0 || args[0] != "--yes" {
		fmt.Fprintf(a.Out, "This deletes your edits in %s and all lab data. Continue? [y/N] ", dir)
		answer, _ := bufio.NewReader(a.In).ReadString('\n')
		if s := strings.ToLower(strings.TrimSpace(answer)); s != "y" && s != "yes" {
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
	a.prefix = "verify-"
	p := a.project(l)
	defer func() { err = errors.Join(err, p.Destroy(context.WithoutCancel(ctx))) }()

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
