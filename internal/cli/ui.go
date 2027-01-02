package cli

import (
	"context"
	"errors"

	"github.com/st-mich43l/apexvoid-refault/internal/ui"
)

// ui serves the lab in the browser until it is interrupted.
func (a *App) ui(ctx context.Context, args []string) error {
	noOpen := len(args) == 1 && args[0] == "--no-open"
	if len(args) > 0 && !noOpen {
		return errors.New("usage: refault ui [--no-open]")
	}
	drills, err := a.drills()
	if err != nil {
		return err
	}
	return ui.Serve(ctx, ui.Options{Labs: a.labs, Drills: drills.Drills, Home: a.runner.Home, Out: a.Out, NoOpen: noOpen})
}
