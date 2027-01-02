package cli

// The commands of an architecture drill: the design is read and changed here,
// not in files.

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/st-mich43l/apexvoid-refault/internal/drill"
	"github.com/st-mich43l/apexvoid-refault/internal/drill/model"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// design refuses the commands of designs for other drills.
func design(d *drill.Drill) error {
	if d.Kind != drill.KindArchitecture {
		return fmt.Errorf("%s is a %s drill: you work on it in its files, not with this command", d.ID, d.Kind)
	}
	return nil
}

func (a *App) drillShow(r *drill.Runner, d *drill.Drill) error {
	if err := errors.Join(design(d), a.started(r, d)); err != nil {
		return err
	}
	choices, err := r.Choices(d.ID)
	if err != nil {
		return err
	}
	made := map[string]state.Choice{}
	for _, c := range choices {
		made[c.ID] = c
	}
	ids := make([]string, 0, len(made))
	for id := range made {
		ids = append(ids, id)
	}
	x := d.Design
	system, original := x.Apply(ids), x.Apply(nil)
	name := map[string]string{}
	for _, c := range system.Components() {
		name[c.ID] = c.Name
	}
	zone := map[string]string{}
	for _, z := range x.Zones {
		zone[z.ID] = z.Name
	}
	// A star marks what is not as it was.
	mark := func(same bool) string {
		if same {
			return " "
		}
		return "*"
	}

	fmt.Fprintf(a.Out, "# %s\n\n%s: %g requests a second. A customer waits %g seconds.\n\nComponents\n", d.Title, x.Request, x.Load, x.Patience)
	for _, c := range system.Components() {
		i := slices.IndexFunc(original.Components(), func(o model.Component) bool { return o.ID == c.ID })
		same := i >= 0
		if same {
			o := original.Components()[i]
			same = slices.Equal(o.Copies, c.Copies) && o.Autoscale == c.Autoscale && o.Failover == c.Failover && o.Replication == c.Replication
		}
		var about []string
		if len(c.Copies) > 0 {
			var places []string
			for _, z := range c.Copies {
				places = append(places, zone[z])
			}
			word := "copy in"
			if len(places) > 1 {
				word = "copies in"
			}
			about = append(about, word+" "+strings.Join(places, ", "))
		}
		if c.Capacity > 0 {
			about = append(about, fmt.Sprintf("%d requests a second each", c.Capacity))
		}
		if c.Autoscale {
			about = append(about, "adds copies by itself")
		}
		if c.Failover != "" {
			about = append(about, c.Failover+" failover")
		}
		if c.Replication != "" && len(c.Copies) > 1 {
			about = append(about, map[string]string{"sync": "synchronous", "async": "asynchronous"}[c.Replication]+" replication")
		}
		text := fmt.Sprintf("%s (%s)", c.Name, model.Kind[c.Kind])
		if len(about) > 0 {
			text += ": " + strings.Join(about, "; ")
		}
		fmt.Fprintf(a.Out, "%s %s\n", mark(same), text)
	}

	fmt.Fprint(a.Out, "\nConnections\n")
	for _, c := range system.Connections() {
		var about []string
		switch {
		case c.Ack != "":
			about = append(about, "delivers work, which is marked done "+c.Ack+" it is carried out")
		case !c.Waits:
			about = append(about, "the caller does not wait for the answer")
		case c.Timeout > 0:
			about = append(about, fmt.Sprintf("waits up to %g seconds", c.Timeout))
		default:
			about = append(about, "waits with no time limit")
		}
		if c.Retries > 0 {
			about = append(about, fmt.Sprintf("tries %d times", 1+c.Retries))
		}
		if c.Ack == "" {
			if c.Safe {
				about = append(about, "safe to repeat")
			} else {
				about = append(about, "a repeat is done again")
			}
		}
		same := slices.Contains(original.Connections(), c)
		fmt.Fprintf(a.Out, "%s %s -> %s: %s\n", mark(same), name[c.From], name[c.To], strings.Join(about, "; "))
	}
	for _, c := range original.Connections() {
		if !slices.ContainsFunc(system.Connections(), func(n model.Connection) bool { return n.From == c.From && n.To == c.To }) {
			fmt.Fprintf(a.Out, "* removed: %s -> %s\n", name[c.From], name[c.To])
		}
	}

	fmt.Fprint(a.Out, "\nRequirements\n")
	for _, text := range x.Requirements {
		fmt.Fprintf(a.Out, "- %s\n", text)
	}
	fmt.Fprint(a.Out, "\nA check works out these\n")
	for _, s := range x.Scenarios {
		fmt.Fprintf(a.Out, "- %s\n", s.Title)
	}
	fmt.Fprintf(a.Out, "\nChanges: %d of %d points spent\n", x.Cost(ids), x.Budget)
	for _, c := range x.Changes {
		box := "[ ]"
		choice, on := made[c.ID]
		if on {
			box = "[x]"
		}
		needs := ""
		if len(c.Needs) > 0 && !on {
			needs = " (needs " + strings.Join(c.Needs, ", ") + ")"
		}
		fmt.Fprintf(a.Out, "%s %-26s %s  %s%s\n", box, c.ID, points(c.Cost), c.Text, needs)
		if on {
			fmt.Fprintf(a.Out, "      You said it gives up: %s\n", cmp.Or(choice.Because, "(not said yet)"))
		}
	}
	fmt.Fprint(a.Out, "\nThis is a simplified model. `refault drill rules` lists its rules.\n")
	return nil
}

func points(n int) string {
	if n == 1 {
		return "1 point "
	}
	return fmt.Sprintf("%d points", n)
}

const changeUsage = "usage: refault drill change <change> --because \"what it gives up\""

func (a *App) drillChange(r *drill.Runner, d *drill.Drill, args []string) error {
	if len(args) != 3 || args[1] != "--because" {
		return errors.New(changeUsage)
	}
	if err := errors.Join(design(d), a.started(r, d)); err != nil {
		return err
	}
	change, err := r.Change(d, args[0], args[2])
	var needs *drill.NeedsError
	switch {
	case errors.Is(err, drill.ErrUnknownChange):
		return fmt.Errorf("%s has no change called %q. `refault drill show` lists them", d.ID, args[0])
	case errors.Is(err, drill.ErrNoReason):
		return errors.New("say in one sentence what the change gives up: " + changeUsage)
	case errors.Is(err, drill.ErrChosen):
		return fmt.Errorf("%s is already made", args[0])
	case errors.As(err, &needs):
		return fmt.Errorf("%s builds on another change. First make: %s", args[0], strings.Join(needs.Needs, ", "))
	case err != nil:
		return err
	}
	return a.spent(r, d, fmt.Sprintf("Made: %s.", change.Text))
}

func (a *App) drillUndo(r *drill.Runner, d *drill.Drill, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: refault drill undo <change>")
	}
	if err := errors.Join(design(d), a.started(r, d)); err != nil {
		return err
	}
	gone, err := r.Undo(d, args[0])
	switch {
	case errors.Is(err, drill.ErrUnknownChange):
		return fmt.Errorf("%s has no change called %q. `refault drill show` lists them", d.ID, args[0])
	case errors.Is(err, drill.ErrNotChosen):
		return fmt.Errorf("%s is not made", args[0])
	case err != nil:
		return err
	}
	return a.spent(r, d, "Taken back: "+strings.Join(gone, ", ")+".")
}

func (a *App) spent(r *drill.Runner, d *drill.Drill, said string) error {
	choices, err := r.Choices(d.ID)
	if err != nil {
		return err
	}
	var ids []string
	for _, c := range choices {
		ids = append(ids, c.ID)
	}
	fmt.Fprintf(a.Out, "%s %d of %d points spent.\n", said, d.Design.Cost(ids), d.Design.Budget)
	return nil
}

// designResult prints each scenario and how it went, step by step.
func (a *App) designResult(result drill.Result, progress *state.Progress) error {
	d := result.Design
	fmt.Fprintf(a.Out, "\nCost: %d of %d points.\n", d.Spent, d.Budget)
	if d.Spent > d.Budget {
		fmt.Fprint(a.Out, "That is over the budget, so the design does not pass.\n")
	}
	passed := 0
	for _, s := range d.Scenarios {
		mark := "FAIL"
		if s.Passed() {
			mark, passed = "PASS", passed+1
		}
		fmt.Fprintf(a.Out, "\n%s  %s\n", mark, s.Title)
		for _, step := range s.Steps {
			rule := ""
			if step.Rule > 0 {
				rule = fmt.Sprintf(" [rule %d]", step.Rule)
			}
			fmt.Fprintf(a.Out, "      %s%s\n", step.Text, rule)
		}
	}
	if !result.Passed {
		fmt.Fprintf(a.Out, "\n%d of %d scenarios passed. This is a simplified model: `refault drill rules` lists its rules.\n", passed, len(d.Scenarios))
		return ErrChecksFailed
	}
	fmt.Fprintln(a.Out, "\nAll scenarios passed, within the budget.")
	if progress.Outcome != "" {
		fmt.Fprintf(a.Out, "Result: %s\n", progress.Outcome)
	}
	fmt.Fprintln(a.Out, "`refault drill solution` sets your design beside an example.")
	return nil
}

// comparison sets the learner's changes, with their sentences, beside the
// example's.
func (a *App) comparison(r *drill.Runner, d *drill.Drill) error {
	choices, err := r.Choices(d.ID)
	if err != nil {
		return err
	}
	said := map[string]string{}
	for _, c := range choices {
		said[c.ID] = c.Because
	}
	x, example := d.Design, d.Answer.Reference
	fmt.Fprintf(a.Out, "\n== One design that passes, at %d of %d points\n%s\n\n", x.Cost(example), x.Budget, d.Answer.Why)
	own := false
	for _, c := range x.Changes {
		if !slices.Contains(example, c.ID) {
			continue
		}
		because, made := said[c.ID]
		if !made {
			fmt.Fprintf(a.Out, "  not in yours  %s\n", c.Text)
			continue
		}
		fmt.Fprintf(a.Out, "  also yours    %s\n                You said it gives up: %s\n", c.Text, because)
	}
	for _, c := range x.Changes {
		because, made := said[c.ID]
		if !made || slices.Contains(example, c.ID) {
			continue
		}
		if !own {
			fmt.Fprint(a.Out, "\n== Only in your design\n")
			own = true
		}
		fmt.Fprintf(a.Out, "  %s\n                You said it gives up: %s\n", c.Text, because)
	}
	return nil
}

func (a *App) drillRules() error {
	rules, err := model.Rules()
	if err != nil {
		return err
	}
	fmt.Fprint(a.Out, "Architecture drills are marked on a simplified model of a system. A real one has\nmore to it. These are all its rules, each with documentation that supports it.\n")
	for _, rule := range rules {
		fmt.Fprintf(a.Out, "\n%d. %s\n", rule.Number, rule.Text)
		for _, link := range rule.Links {
			fmt.Fprintf(a.Out, "   %s\n", link)
		}
	}
	return nil
}
