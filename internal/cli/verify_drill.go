package cli

// What the drill commands and verify-drill both need.

import (
	"context"
	"errors"
	"fmt"
	"os/signal"
	"slices"
	"syscall"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/drill"
	"github.com/st-mich43l/apexvoid-refault/internal/interview"
)

// drills loads the drills. It is done only for their commands, so that a fault
// in one cannot stop work on a lab.
func (a *App) drills() (*drill.Runner, error) {
	roles, err := interview.LoadRoles(refault.Interviews, a.labs)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(roles))
	for i, r := range roles {
		ids[i] = r.ID
	}
	list, err := drill.LoadAll(refault.Drills, ids)
	if err != nil {
		return nil, err
	}
	return &drill.Runner{Drills: list, Home: a.runner.Home}, nil
}

func noDrill(id string) error {
	if id == "" {
		id = "that name" // The last drill started is no longer here.
	}
	return fmt.Errorf("no drill called %q. Run `refault drill list` to see them all", id)
}

// prepare builds the drill's image when it is not there yet.
func (a *App) prepare(ctx context.Context, d *drill.Drill) error {
	return drill.Prepare(ctx, d, a.Out, func() {
		fmt.Fprintf(a.Out, "Building the image for %s drills. This happens once, and needs the network.\n", d.LanguageName())
	})
}

// closing also ends the context when the terminal is closed, so that the
// container of a check is removed then too.
func closing(ctx context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(ctx, syscall.SIGHUP)
}

// verifyDrill is for authors and CI. It uses a temporary folder and never
// touches the learner's own drills.
func (a *App) verifyDrill(ctx context.Context, args []string) error {
	if len(args) > 1 {
		return errors.New("usage: refault verify-drill [<drill>]")
	}
	r, err := a.drills()
	if err != nil {
		return err
	}
	list := r.Drills
	if len(args) == 1 {
		d, err := r.Find(args[0])
		if err != nil {
			return noDrill(args[0])
		}
		list = []*drill.Drill{d}
	}
	// A design is worked out here, and needs no Docker.
	boxed := func(d *drill.Drill) bool { return d.Kind != drill.KindArchitecture }
	if slices.ContainsFunc(list, boxed) {
		if err := docker.Preflight(ctx); err != nil {
			return err
		}
	}
	ctx, done := closing(ctx)
	defer done()
	for _, d := range list {
		fmt.Fprintf(a.Out, "== %s\n", d.ID)
		if boxed(d) {
			if err := a.prepare(ctx, d); err != nil {
				return err
			}
		}
		if err := r.Verify(ctx, d, func(shown string) { fmt.Fprintln(a.Out, shown) }); err != nil {
			return fmt.Errorf("%s: %w", d.ID, err)
		}
		fmt.Fprintln(a.Out, "== drill verified")
	}
	return nil
}
