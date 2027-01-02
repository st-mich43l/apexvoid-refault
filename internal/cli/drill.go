package cli

// The learner's drill commands. They keep to their own files: nothing here changes the
// active lab, its folder or its progress.

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/st-mich43l/apexvoid-refault/internal/diff"
	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/drill"
	"github.com/st-mich43l/apexvoid-refault/internal/runner"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

const drillUsage = `Drills are exercises of 15 to 40 minutes, each about one skill. In a "code"
drill you write a program, and in a "testing" drill the tests for one that is
given: they run in a container on this computer. In an "architecture" drill you
correct a design, which is worked out on a simplified model.

Usage: refault drill <command>

  list [--kind <kind>] [--role <role>]
                        Show the drills and your results
  start <drill>         Write a drill's files to a folder of its own
  check [<drill>]       Mark what you made
  hint [<drill>]        Show the next hint
  solution [<drill>] [--yes]
                        Compare your files with one way to do it
  reset [<drill>] [--yes]
                        Delete your edits and result, back to the start

For an architecture drill:
  show [<drill>]        Show the design, its requirements and the changes
  change <change> --because "what it gives up"
                        Make one change
  undo <change>         Take a change back
  rules                 The rules of the model

Without a name, a command works on the last drill you started.
`

func (a *App) drill(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] == "help" {
		fmt.Fprint(a.Out, drillUsage)
		return nil
	}
	r, err := a.drills()
	if err != nil {
		return err
	}
	name, rest := args[0], args[1:]
	switch {
	case name == "list":
		return a.drillList(r, rest)
	case name == "rules" && len(rest) == 0:
		return a.drillRules()
	case name == "change" || name == "undo":
		// These name a change, and work on the last drill started.
		d, err := current(r, "")
		if err != nil {
			return err
		}
		if name == "change" {
			return notStarted(d, a.drillChange(r, d, rest))
		}
		return notStarted(d, a.drillUndo(r, d, rest))
	}
	yes := len(rest) > 0 && rest[len(rest)-1] == "--yes" && (name == "solution" || name == "reset")
	if yes {
		rest = rest[:len(rest)-1]
	}
	commands := map[string]func(context.Context, *drill.Runner, *drill.Drill, bool) error{
		"start": a.drillStart, "check": a.drillCheck, "hint": a.drillHint,
		"solution": a.drillSolution, "reset": a.drillReset,
		"show": func(_ context.Context, r *drill.Runner, d *drill.Drill, _ bool) error { return a.drillShow(r, d) },
	}
	run, ok := commands[name]
	if !ok || len(rest) > 1 || (name == "start" && len(rest) != 1) {
		return errors.New("usage: refault drill <command>. `refault drill help` shows them")
	}
	id := ""
	if len(rest) == 1 {
		id = rest[0]
	}
	d, err := current(r, id)
	if err != nil {
		return err
	}
	return notStarted(d, run(ctx, r, d, yes))
}

func current(r *drill.Runner, id string) (*drill.Drill, error) {
	d, err := r.Current(id)
	switch {
	case errors.Is(err, drill.ErrNoDrill):
		return nil, errors.New("no drill started yet. Run `refault drill list`, then `refault drill start <drill>`")
	case errors.Is(err, drill.ErrUnknownDrill):
		return nil, noDrill(id)
	}
	return d, err
}

func notStarted(d *drill.Drill, err error) error {
	if errors.Is(err, drill.ErrNotStarted) {
		return fmt.Errorf("%s is not started. Run `refault drill start %s`", d.ID, d.ID)
	}
	return err
}

func (a *App) drillList(r *drill.Runner, args []string) error {
	var kind, role string
	for ; len(args) >= 2; args = args[2:] {
		switch args[0] {
		case "--kind":
			kind = args[1]
		case "--role":
			role = args[1]
		default:
			return errors.New("usage: refault drill list [--kind <kind>] [--role <role>]")
		}
	}
	if len(args) > 0 {
		return errors.New("usage: refault drill list [--kind <kind>] [--role <role>]")
	}
	if kind != "" && !slices.Contains(drill.Kinds, kind) {
		return fmt.Errorf("no kind called %q. The kinds are %s", kind, strings.Join(drill.Kinds, ", "))
	}
	if role != "" {
		if _, err := a.role(role); err != nil {
			return err
		}
	}
	shown := 0
	for _, d := range r.Drills {
		if kind != "" && d.Kind != kind || role != "" && !slices.Contains(d.Roles, role) {
			continue
		}
		p, err := r.Progress(d.ID)
		if err != nil {
			return err
		}
		shown++
		kind := d.Kind
		if language := d.LanguageName(); language != "" {
			kind += ", " + language
		}
		fmt.Fprintf(a.Out, "%s  (%s, %s, about %d min, %s)\n  %s\n",
			d.ID, kind, d.Level, d.Minutes, describe(p), d.Title)
	}
	if shown == 0 {
		fmt.Fprintln(a.Out, "No drill matches.")
	}
	return nil
}

func (a *App) drillStart(ctx context.Context, r *drill.Runner, d *drill.Drill, _ bool) error {
	boxed := d.Kind != drill.KindArchitecture
	if boxed {
		if err := docker.Preflight(ctx); err != nil {
			return err
		}
		if err := a.prepare(ctx, d); err != nil {
			return err
		}
	}
	if err := r.Start(d); err != nil {
		return err
	}
	task, err := d.Task()
	if err != nil {
		return err
	}
	if !boxed {
		fmt.Fprintf(a.Out, "# %s\n\n%s\nThis task is also in %s\nSee the design:  refault drill show\nChange it:       refault drill change <change> --because \"what it gives up\"\nThen run         refault drill check\n",
			d.Title, task, filepath.Join(r.Workspace(d.ID), "TASK.md"))
		return nil
	}
	what := "Change"
	if d.Kind == drill.KindTesting {
		what = "Write your tests in"
	}
	fmt.Fprintf(a.Out, "# %s\n\n%s\nYour files: %s\n%s: %s\nThen run `refault drill check`.\n",
		d.Title, task, r.Workspace(d.ID), what, strings.Join(d.Edit, ", "))
	return nil
}

func (a *App) drillCheck(ctx context.Context, r *drill.Runner, d *drill.Drill, _ bool) error {
	if err := a.started(r, d); err != nil {
		return err
	}
	if d.Kind != drill.KindArchitecture {
		if err := docker.Preflight(ctx); err != nil {
			return err
		}
	}
	ctx, done := closing(ctx)
	defer done()
	fmt.Fprintf(a.Out, "Checking %s...\n", d.ID)
	if d.Kind == drill.KindTesting {
		fmt.Fprintf(a.Out, "Your tests run on the correct versions, then on each of %d broken ones.\n", len(d.Broken))
	}
	result, progress, err := r.Check(ctx, d)
	switch {
	case errors.Is(err, drill.ErrNoImage):
		return fmt.Errorf("the image for this drill is not built. Run `refault drill start %s`; your files are kept", d.ID)
	case errors.Is(err, drill.ErrNoReason):
		return errors.New("a change has no sentence on what it gives up: write it in `refault ui`, or `refault drill undo` the change and make it again")
	case errors.Is(err, context.Canceled):
		return errors.New("the check was interrupted. Its container is removed, and nothing was recorded")
	case err != nil:
		return err
	}
	return a.drillResult(result, progress)
}

func (a *App) started(r *drill.Runner, d *drill.Drill) error {
	p, err := r.Progress(d.ID)
	if err == nil && p == nil {
		err = drill.ErrNotStarted
	}
	return err
}

// drillResult prints a check. The messages come from the learner's program, and
// the drill package has made them safe to print.
func (a *App) drillResult(result drill.Result, progress *state.Progress) error {
	if result.Testing != nil {
		return a.testingResult(result, progress)
	}
	if result.Design != nil {
		return a.designResult(result, progress)
	}
	if result.Build != "" {
		fmt.Fprintf(a.Out, "\nYour program does not build:\n%s\n", indent(result.Build))
		return ErrChecksFailed
	}
	passed, example, first := 0, false, true
	for _, c := range result.Cases {
		if first || c.Example != example {
			first, example = false, c.Example
			if example {
				fmt.Fprint(a.Out, "\nExamples\n")
			} else {
				fmt.Fprint(a.Out, "\nMore cases\n")
			}
		}
		if c.Status == drill.Passed {
			passed++
			fmt.Fprintf(a.Out, "PASS  %s\n", c.Title)
			continue
		}
		mark := "FAIL"
		if c.Status == drill.NotRun {
			mark = "----"
		}
		fmt.Fprintf(a.Out, "%s  %s\n%s\n", mark, c.Title, indent(c.Message))
	}
	if limit := result.Limit(); limit != "" {
		fmt.Fprintf(a.Out, "\n%s\n", limit)
	}
	if !result.Passed {
		fmt.Fprintf(a.Out, "\n%d of %d cases passed.\n", passed, len(result.Cases))
		return ErrChecksFailed
	}
	fmt.Fprintln(a.Out, "\nAll cases passed.")
	if progress.Outcome != "" {
		fmt.Fprintf(a.Out, "Result: %s\n", progress.Outcome)
	}
	fmt.Fprintln(a.Out, "`refault drill solution` compares your files with one way to do it.")
	return nil
}

// testingResult prints the marking of the learner's tests. It says which part of
// the description a missed fault breaks, and not what was changed.
func (a *App) testingResult(result drill.Result, progress *state.Progress) error {
	t := result.Testing
	if len(t.Changed) > 0 {
		fmt.Fprintf(a.Out, "\nYou changed %s. A check uses its own copy of the program, so the change had no effect.\n",
			strings.Join(t.Changed, ", "))
	}
	failed := func(text string) error {
		fmt.Fprint(a.Out, "\n"+text)
		return ErrChecksFailed
	}
	switch {
	case result.Build != "":
		what := "Your tests do not build against a version that follows the description:"
		if t.Own {
			what = "Your tests do not build:"
		}
		return failed(what + "\n" + indent(result.Build) + "\n")
	case t.None != "":
		return failed(t.None + "\n")
	case len(t.Unstable) > 0:
		return failed("Your tests give different results on the same code, so they cannot be marked:\n" +
			indent(strings.Join(t.Unstable, "\n")) + "\n")
	case len(t.Rejected) > 0:
		where := "It is not the code in your folder, and it does what the description says."
		if t.Own {
			where = "It is the code in your folder."
		}
		fmt.Fprintf(a.Out, "\nYour tests reject a version that follows the description.\n%s\n\n", where)
		for _, c := range t.Rejected {
			fmt.Fprintf(a.Out, "FAIL  %s\n%s\n", c.Title, indent(c.Message))
		}
		return ErrChecksFailed
	}
	if limit := result.Limit(); limit != "" {
		return failed(strings.Replace(limit, "your program", "your tests", 1) + "\n")
	}
	passing := "tests pass"
	if t.Tests == 1 {
		passing = "test passes"
	}
	fmt.Fprintf(a.Out, "\n%d %s the correct versions.\nYour tests caught %d of %d broken versions.\n",
		t.Tests, passing, t.Caught(), len(t.Broken))
	if !result.Passed {
		fmt.Fprint(a.Out, "\nNot caught, by the part of the description each one breaks:\n")
		for _, b := range t.Broken {
			if !b.Caught {
				note := ""
				if b.Note != "" {
					note = " (" + b.Note + ")"
				}
				fmt.Fprintf(a.Out, "  - %s%s\n", b.Area, note)
			}
		}
		return ErrChecksFailed
	}
	if progress.Outcome != "" {
		fmt.Fprintf(a.Out, "Result: %s\n", progress.Outcome)
	}
	fmt.Fprintln(a.Out, "`refault drill solution` shows each broken version, why it matters, and one set of tests.")
	return nil
}

func indent(text string) string { return "      " + strings.ReplaceAll(text, "\n", "\n      ") }

func (a *App) drillHint(_ context.Context, r *drill.Runner, d *drill.Drill, _ bool) error {
	hint, ok, err := r.Hint(d)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "No more hints. `refault drill solution` shows one way to do it.")
		return nil
	}
	fmt.Fprintf(a.Out, "Hint %d of %d\n%s\n", hint.Number, hint.Total, hint.Text)
	return nil
}

func (a *App) drillSolution(_ context.Context, r *drill.Runner, d *drill.Drill, yes bool) error {
	p, err := r.Progress(d.ID)
	if err != nil || p == nil {
		return errors.Join(err, drill.ErrNotStarted)
	}
	if p.PassedAt == nil && !yes && !a.confirm(runner.ConfirmSolution) {
		fmt.Fprintln(a.Out, "Nothing shown.")
		return nil
	}
	files, passed, err := r.Compare(d)
	if err != nil {
		return err
	}
	if d.Kind == drill.KindArchitecture {
		return a.comparison(r, d)
	}
	var versions []drill.Version
	if d.Kind == drill.KindTesting {
		if versions, err = d.BrokenVersions(); err != nil {
			return err
		}
	}
	for _, v := range versions {
		fmt.Fprintf(a.Out, "\n== Broken: %s\n%s\n\n%s", v.Area, v.Why,
			diff.Unified("correct/"+v.File, "broken/"+v.File, v.Correct, v.Broken))
	}
	if passed {
		what := "code"
		if d.Kind == drill.KindTesting {
			what = "tests"
		}
		fmt.Fprintf(a.Out, "\nYour %s passed. The reference is one other way to do it.\n", what)
	}
	for _, f := range files {
		fmt.Fprintf(a.Out, "\n== %s\n%s\n\n", f.Name, f.Why)
		if f.Missing {
			fmt.Fprintln(a.Out, "Your folder has no such file.")
		}
		if text := diff.Unified("yours/"+f.Name, "reference/"+f.Name, f.Yours, f.Reference); text != "" {
			fmt.Fprint(a.Out, text)
		} else {
			fmt.Fprintln(a.Out, "Your file is the same as the reference.")
		}
	}
	return nil
}

func (a *App) drillReset(_ context.Context, r *drill.Runner, d *drill.Drill, yes bool) error {
	if err := a.started(r, d); err != nil {
		return err
	}
	question := fmt.Sprintf("This deletes your edits in %s and your result for this drill. Continue?", r.Workspace(d.ID))
	if d.Kind == drill.KindArchitecture {
		question = "This deletes your changes to the design and your result for this drill. Continue?"
	}
	if !yes && !a.confirm(question) {
		fmt.Fprintln(a.Out, "Nothing changed.")
		return nil
	}
	if err := r.Reset(d); err != nil {
		return err
	}
	if d.Kind == drill.KindArchitecture {
		fmt.Fprintln(a.Out, "Back to the start. The design is as it was given.")
		return nil
	}
	fmt.Fprintf(a.Out, "Back to the start. Your files: %s\n", r.Workspace(d.ID))
	return nil
}
