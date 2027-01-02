package drill

// A testing drill turns a check round: the program is given, the learner writes
// the tests, and the tests are marked. They must pass on every correct version
// and fail on every broken one.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/docker"
)

// KindTesting is tests to write for a program that works.
const KindTesting = "testing"

// steadyRuns is how often the tests run on one correct version, to tell a test
// that gives different results on the same code.
const steadyRuns = 3

// Broken is a version of the program with one fault.
type Broken struct {
	Name  string   `json:"name"`  // The folder in _files/broken.
	Area  string   `json:"area"`  // The part of the description it breaks, told when it is missed.
	Why   string   `json:"why"`   // Why the fault matters, told with the comparison.
	Fails []string `json:"fails"` // The reference tests that find it.
}

// BrokenResult says whether the learner's tests found one fault.
type BrokenResult struct {
	Name, Area string
	Caught     bool
	By         []string // The tests that failed.
	// Note says why something that went wrong there did not count.
	Note string
}

// TestingResult is what came of a check of a testing drill. At most one of None,
// Rejected and Unstable is set, and the broken versions are tried only when none
// is and the program built.
type TestingResult struct {
	Tests    int          // The tests that ran on a correct version.
	None     string       // Why there is nothing to mark: no test ran.
	Rejected []CaseResult // The tests that fail a correct version.
	// Own says that the rejected version is the one in the learner's folder.
	Own      bool
	Unstable []string
	Broken   []BrokenResult
	Changed  []string // Files of the program the learner edited: not what was tested.
}

// Caught is how many broken versions the tests found.
func (t *TestingResult) Caught() int {
	n := 0
	for _, b := range t.Broken {
		if b.Caught {
			n++
		}
	}
	return n
}

// program returns the files of one correct or broken version: those of start/
// that are not tests, under the version's own.
func (d *Drill) program(version string) (map[string][]byte, error) {
	start, err := d.folder("start")
	if err != nil {
		return nil, err
	}
	language := languages[d.Language]
	maps.DeleteFunc(start, func(name string, _ []byte) bool { return language.isTest(path.Base(name)) })
	if version == "" {
		return start, nil
	}
	over, err := d.overlay(version)
	if err != nil {
		return nil, err
	}
	maps.Copy(start, over)
	return start, nil
}

// correctVersions are the program the learner reads, and then the others.
func (d *Drill) correctVersions() ([]string, error) {
	entries, err := fs.ReadDir(d.files, "_files/correct")
	if err != nil {
		return nil, err
	}
	versions := []string{""}
	for _, e := range entries {
		versions = append(versions, "correct/"+e.Name())
	}
	return versions, nil
}

func (d *Drill) validateTesting(language Language, start map[string][]byte) error {
	switch {
	case len(d.Cases) > 0 || len(d.Wrong) > 0:
		return errors.New("a testing drill has no \"cases\" and no \"wrong\": it has \"broken\" versions")
	case len(d.Broken) < 4 || len(d.Broken) > 8:
		return fmt.Errorf("a testing drill needs 4 to 8 broken versions, not %d", len(d.Broken))
	}
	for _, name := range d.Edit {
		if _, ok := start[name]; !ok || !language.isTest(path.Base(name)) {
			return fmt.Errorf("edit: %q must be a test file of start/", name)
		}
	}
	if err := d.validateSolution(); err != nil {
		return err
	}
	for _, folder := range []string{"second", "weak"} {
		if _, err := d.overlay(folder); err != nil {
			return err
		}
	}
	versions, err := d.correctVersions()
	if err != nil {
		return fmt.Errorf("a testing drill needs a second correct version: %w", err)
	}
	original, err := d.program("")
	if err != nil {
		return err
	}
	differs := func(version string) error {
		program, err := d.program(version)
		if err != nil {
			return err
		}
		if maps.EqualFunc(program, original, bytes.Equal) {
			return fmt.Errorf("_files/%s is the same as the program in start/", version)
		}
		if len(program) != len(original) {
			return fmt.Errorf("_files/%s adds a file that start/ does not have", version)
		}
		return nil
	}
	for _, version := range versions[1:] {
		if err := differs(version); err != nil {
			return err
		}
	}
	reference, err := d.overlay("solution")
	if err != nil {
		return err
	}
	defined := map[string]bool{}
	for _, content := range reference {
		for _, m := range language.test.FindAllSubmatch(content, -1) {
			defined[string(m[1])] = true
		}
	}
	seen := map[string]bool{}
	for _, b := range d.Broken {
		if !validID.MatchString(b.Name) || seen[b.Name] || b.Area == "" || b.Why == "" || len(b.Fails) == 0 {
			return fmt.Errorf("broken version %q needs a name of its own, its area, why and the tests that find it", b.Name)
		}
		seen[b.Name] = true
		if err := differs("broken/" + b.Name); err != nil {
			return err
		}
		for _, id := range b.Fails {
			if !defined[id] {
				return fmt.Errorf("broken version %s: the reference tests have no test %q", b.Name, id)
			}
		}
	}
	return nil
}

// markTests runs the learner's tests, each version of the program in a box of
// its own. The time limit is for the whole check.
func (r *Runner) markTests(ctx context.Context, d *Drill, learner map[string][]byte) (Result, error) {
	language := languages[d.Language]
	original, err := d.program("")
	if err != nil {
		return Result{}, err
	}
	// The tests are the learner's, and so is any helper they added. The program
	// is the drill's, whatever the learner did to their copy of it.
	tests, testing := map[string][]byte{}, &TestingResult{}
	written := false
	for name, content := range learner {
		if own, ok := original[name]; ok {
			if !bytes.Equal(own, content) {
				testing.Changed = append(testing.Changed, name)
			}
			continue
		}
		tests[name] = content
		written = written || language.isTest(path.Base(name))
	}
	slices.Sort(testing.Changed)
	result := Result{Testing: testing}
	if !written {
		testing.None = "There are no tests yet."
		return result, nil
	}
	box, err := r.boxes(ctx, d)
	if err != nil {
		return Result{}, err
	}

	deadline := time.Now().Add(docker.BoxTime)
	run := func(version string) (transcript, error) {
		files, err := d.program(version)
		if err != nil {
			return transcript{}, err
		}
		maps.Copy(files, tests)
		left := time.Until(deadline)
		if left <= 0 {
			return transcript{stopped: docker.StoppedByTime}, nil
		}
		ran, err := box(ctx, files, left)
		if err != nil {
			return transcript{}, err
		}
		return parse(ran, true)
	}

	// try runs the tests on a correct version. False means that the run says
	// nothing about the tests one by one, and result says why.
	try := func(version string) (transcript, bool, error) {
		t, err := run(version)
		switch {
		case err != nil:
			return t, false, err
		case t.build != "":
			// The paths are those of the box; the learner knows the names alone.
			result.Build, testing.Own = strings.ReplaceAll(t.build, "/work/", ""), version == ""
		case t.stopped != "":
			result.Stopped = t.stopped
		case t.crashed:
			testing.None = "Your tests ended the test program before it finished, so they cannot be marked."
		default:
			return t, true, nil
		}
		return t, false, nil
	}
	// accept requires that every test passes the version, and that some test ran.
	accept := func(t transcript, version string) bool {
		passed := 0
		for _, name := range t.names {
			switch t.status[name] {
			case Passed:
				passed++
			case Skipped:
			default:
				testing.Rejected = append(testing.Rejected,
					CaseResult{Case{ID: name, Title: name}, t.status[name], t.message[name]})
			}
		}
		switch {
		case len(testing.Rejected) > 0:
			testing.Own = version == ""
		case len(t.names) == 0:
			testing.None = "No test ran. The check found no test in your files."
		case passed == 0:
			testing.None = "No test ran: every one was skipped."
		default:
			testing.Tests = max(testing.Tests, passed)
			return true
		}
		return false
	}

	correct, err := d.correctVersions()
	if err != nil {
		return Result{}, err
	}
	first, ok, err := try(correct[0])
	if !ok {
		return result, err
	}
	// The tests run again on the same code, to find any that changes its mind.
	// One that hangs is not run again: each time would cost its limit.
	if !slices.ContainsFunc(first.names, func(n string) bool { return first.status[n] == TimedOut }) {
		unstable := map[string]bool{}
		for range steadyRuns - 1 {
			again, ok, err := try(correct[0])
			if !ok {
				return result, err
			}
			for _, name := range slices.Concat(first.names, again.names) {
				if first.status[name] != again.status[name] {
					unstable[name] = true
				}
			}
		}
		if len(unstable) > 0 {
			testing.Unstable = slices.Sorted(maps.Keys(unstable))
			return result, nil
		}
	}
	if !accept(first, correct[0]) {
		return result, nil
	}
	for _, version := range correct[1:] {
		t, ok, err := try(version)
		if !ok {
			return result, err
		}
		if !accept(t, version) {
			return result, nil
		}
	}

	for _, b := range d.Broken {
		t, err := run("broken/" + b.Name)
		if err != nil {
			return Result{}, err
		}
		if t.stopped == docker.StoppedByTime {
			result.Stopped = t.stopped
			return result, nil
		}
		found := BrokenResult{Name: b.Name, Area: b.Area}
		// Only a test that reports a failure finds a fault: not a program that
		// does not build or crashes, and not a test that runs out of time.
		for _, name := range t.names {
			if t.status[name] == Failed {
				found.Caught = true
				found.By = append(found.By, name)
			}
		}
		if !found.Caught {
			found.Note = t.uncounted()
		}
		testing.Broken = append(testing.Broken, found)
	}
	result.Passed = testing.Caught() == len(d.Broken)
	return result, nil
}

// uncounted says what went wrong in a run that found no fault, and is no
// finding: a learner who saw it hang would otherwise wonder why it was missed.
func (t transcript) uncounted() string {
	timedOut := slices.ContainsFunc(t.names, func(n string) bool { return t.status[n] == TimedOut })
	crashed := t.crashed || t.build != "" || slices.ContainsFunc(t.names, func(n string) bool { return t.status[n] == Crashed })
	switch {
	case timedOut:
		return "a test did not finish there, which does not count"
	case crashed:
		return "your tests could not run to the end there, which does not count"
	case t.stopped == docker.StoppedByOutput:
		return "your tests printed too much there, which does not count"
	case t.stopped == StoppedByMemory:
		return "your tests used too much memory there, which does not count"
	}
	return ""
}

// Version is a broken version beside the correct one.
type Version struct {
	Area, Why, File string
	Correct, Broken string
}

// BrokenVersions are the faults of a testing drill, to show after a pass or when
// the learner asks for the answer.
func (d *Drill) BrokenVersions() ([]Version, error) {
	original, err := d.program("")
	if err != nil {
		return nil, err
	}
	var versions []Version
	for _, b := range d.Broken {
		over, err := d.overlay("broken/" + b.Name)
		if err != nil {
			return nil, err
		}
		for _, file := range slices.Sorted(maps.Keys(over)) {
			versions = append(versions, Version{b.Area, b.Why, file, string(original[file]), string(over[file])})
		}
	}
	return versions, nil
}

// verifyTests proves for a testing drill that the starting tests do not pass,
// that the reference and the second set of tests do, each broken version being
// found by the tests the drill names, and that weak tests miss at least one.
func (r *Runner) verifyTests(ctx context.Context, d *Drill, say func(string)) error {
	start, err := d.folder("start")
	if err != nil {
		return err
	}
	solve := func(folder string) (Result, time.Duration, error) {
		learner := maps.Clone(start)
		if folder != "" {
			over, err := d.overlay(folder)
			if err != nil {
				return Result{}, 0, err
			}
			maps.Copy(learner, over)
		}
		began := time.Now()
		result, err := r.markTests(ctx, d, learner)
		if err == nil && result.Stopped != "" {
			err = errors.New(result.Limit())
		}
		return result, time.Since(began), err
	}
	// sound requires that the tests could be marked: they pass every correct version.
	sound := func(result Result) error {
		t := result.Testing
		switch {
		case result.Build != "":
			return fmt.Errorf("they do not build:\n%s", result.Build)
		case t.None != "":
			return errors.New(t.None)
		case len(t.Unstable) > 0:
			return fmt.Errorf("they are unstable: %s", strings.Join(t.Unstable, ", "))
		case len(t.Rejected) > 0:
			return fmt.Errorf("they reject a correct version:\n%s", failures(Result{Cases: t.Rejected}))
		}
		return nil
	}

	result, took, err := solve("")
	switch {
	case err != nil:
		return fmt.Errorf("starting files: %w", err)
	case result.Passed:
		return errors.New("the starting files pass")
	}
	say(fmt.Sprintf("starting files do not pass (%s)", seconds(took)))

	for _, folder := range []string{"solution", "second"} {
		var slowest time.Duration
		for i := range repeats {
			result, took, err := solve(folder)
			if err == nil {
				err = sound(result)
			}
			if err != nil {
				return fmt.Errorf("%s, run %d: %w", folder, i+1, err)
			}
			for j, found := range result.Testing.Broken {
				if !found.Caught {
					return fmt.Errorf("%s, run %d, does not find broken/%s", folder, i+1, found.Name)
				}
				// The drill names the reference tests that find each fault.
				for _, id := range d.Broken[j].Fails {
					if folder == "solution" && !slices.Contains(found.By, id) {
						return fmt.Errorf("broken/%s passes the reference test %s, which should find it", found.Name, id)
					}
				}
			}
			slowest = max(slowest, took)
		}
		say(fmt.Sprintf("%s finds all %d broken versions %d times in a row (slowest %s)", folder, len(d.Broken), repeats, seconds(slowest)))
	}

	result, took, err = solve("weak")
	if err == nil {
		err = sound(result)
	}
	if err != nil {
		return fmt.Errorf("weak: %w", err)
	}
	if result.Passed {
		return errors.New("the weak tests find every broken version")
	}
	say(fmt.Sprintf("weak tests find %d of %d (%s)", result.Testing.Caught(), len(d.Broken), seconds(took)))
	return nil
}
