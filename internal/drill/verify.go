package drill

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"
)

// repeats is how often a correct solution must pass, one after the other.
const repeats = 5

// Verify proves what a drill claims, on real Docker unless it is a design. say
// is told each thing as it is shown. The image must be built.
//
// For a code drill: the starting files fail, the reference and the second
// solution pass five times in a row, and each wrong solution passes the examples
// and is refused by the cases it names. verifyTests and verifyDesign say what is
// proved of the other kinds.
func (r *Runner) Verify(ctx context.Context, d *Drill, say func(string)) error {
	if d.Kind == KindArchitecture {
		return d.verifyDesign(say)
	}
	if d.Kind == KindTesting {
		return r.verifyTests(ctx, d, say)
	}
	start, err := d.folder("start")
	if err != nil {
		return err
	}
	// solve marks the starting program with a solution laid over it.
	solve := func(folder string) (Result, time.Duration, error) {
		program := map[string][]byte{}
		for name, content := range start {
			if !languages[d.Language].isTest(path.Base(name)) {
				program[name] = content
			}
		}
		if folder != "" {
			over, err := d.overlay(folder)
			if err != nil {
				return Result{}, 0, err
			}
			for name, content := range over {
				program[name] = content
			}
		}
		began := time.Now()
		result, err := r.mark(ctx, d, program)
		switch {
		case err != nil:
		case result.Build != "":
			err = fmt.Errorf("it does not build:\n%s", result.Build)
		case result.Stopped != "":
			err = errors.New(result.Limit())
		}
		return result, time.Since(began), err
	}

	result, took, err := solve("")
	if err != nil {
		return fmt.Errorf("starting files: %w", err)
	}
	if result.Passed {
		return errors.New("the starting files pass")
	}
	say(fmt.Sprintf("starting files fail (%s)", seconds(took)))

	for _, folder := range []string{"solution", "second"} {
		var slowest time.Duration
		for i := range repeats {
			result, took, err := solve(folder)
			if err != nil {
				return fmt.Errorf("%s, run %d: %w", folder, i+1, err)
			}
			if !result.Passed {
				return fmt.Errorf("%s, run %d of %d, does not pass:\n%s", folder, i+1, repeats, failures(result))
			}
			slowest = max(slowest, took)
		}
		say(fmt.Sprintf("%s passes %d times in a row (slowest %s)", folder, repeats, seconds(slowest)))
	}

	for _, w := range d.Wrong {
		result, took, err := solve("wrong/" + w.Name)
		if err != nil {
			return fmt.Errorf("wrong/%s: %w", w.Name, err)
		}
		status := map[string]Status{}
		for _, c := range result.Cases {
			status[c.ID] = c.Status
			if c.Example && c.Status != Passed {
				return fmt.Errorf("wrong/%s fails the example %s, so it does not look right:\n%s", w.Name, c.ID, c.Message)
			}
		}
		for _, id := range w.Fails {
			if status[id] == Passed {
				return fmt.Errorf("wrong/%s passes %s, which should refuse it: %s", w.Name, id, w.Why)
			}
		}
		say(fmt.Sprintf("wrong/%s is refused by %s (%s)", w.Name, strings.Join(w.Fails, ", "), seconds(took)))
	}
	return nil
}

func failures(r Result) string {
	var lines []string
	for _, c := range r.Cases {
		if c.Status != Passed {
			lines = append(lines, c.ID+": "+c.Message)
		}
	}
	return strings.Join(lines, "\n")
}

func seconds(d time.Duration) string { return fmt.Sprintf("%.1f s", d.Seconds()) }
