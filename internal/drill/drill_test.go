package drill

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/practice"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

var roleIDs = []string{"devops", "sre", "platform", "voice", "architect"}

func drills(t *testing.T) []*Drill {
	t.Helper()
	list, err := LoadAll(refault.Drills, roleIDs)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestTheDrillsLoad(t *testing.T) {
	languages := map[string]int{}
	for _, d := range drills(t) {
		languages[d.Language]++
		task, err := d.Task()
		if err != nil || len(task) < 300 {
			t.Errorf("%s: task %q %v", d.ID, task, err)
		}
	}
	if languages["go"] == 0 || languages["python"] == 0 {
		t.Fatalf("a drill in each language is wanted: %v", languages)
	}
}

// broken loads the Python drill after a change to one of its files.
func broken(t *testing.T, name string, change func(string) string) error {
	t.Helper()
	const id = "labels-lost-to-a-hiccup"
	files := fstest.MapFS{}
	err := fs.WalkDir(refault.Drills, "drills/"+id, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		b, err := fs.ReadFile(refault.Drills, p)
		files[p] = &fstest.MapFile{Data: b}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	path := "drills/" + id + "/" + name
	var old string
	if f := files[path]; f != nil {
		old = string(f.Data)
	}
	if next := change(old); next == "" {
		delete(files, path)
	} else {
		if next == old {
			t.Fatalf("%s: nothing changed", name)
		}
		files[path] = &fstest.MapFile{Data: []byte(next)}
	}
	_, err = LoadAll(files, roleIDs)
	return err
}

func TestLoadingIsStrict(t *testing.T) {
	replace := func(old, new string) func(string) string {
		return func(s string) string { return strings.Replace(s, old, new, 1) }
	}
	remove := func(string) string { return "" }
	add := func(text string) func(string) string { return func(s string) string { return s + text } }
	for want, change := range map[string]struct {
		file   string
		change func(string) string
	}{
		`unknown field "score"`:   {"drill.json", replace(`"kind"`, `"score": 1, "kind"`)},
		"must match the folder":   {"drill.json", replace(`"labels-lost-to-a-hiccup"`, `"other"`)},
		"kind":                    {"drill.json", replace(`"code"`, `"essay"`)},
		"15 to 40 minutes":        {"drill.json", replace(`"minutes": 25`, `"minutes": 90`)},
		"unknown or listed twice": {"drill.json", replace(`"devops"`, `"wizard"`)},
		"has no test function":    {"drill.json", replace(`"test_no_attempt_after_the_budget"`, `"test_nothing"`)},
		"is not listed under":     {"_files/checks/test_more.py", add("\n\ndef test_extra():\n    pass\n")},
		"an example is a test":    {"drill.json", replace(`"title": "Other errors reach the caller at once"`, `"title": "x", "example": true`)},
		"is not a case that only": {"drill.json", replace(`"fails": ["test_waits_are_random_below_a_limit"]`, `"fails": ["test_returns_the_first_answer"]`)},
		"not listed once":         {"_files/solution/more.py", add("x = 1\n")},
		"_files/second":           {"_files/second/retry.py", remove},
		"is not a source file":    {"_files/second/test_retry.py", add("x = 1\n")},
		"TASK.md":                 {"TASK.md", remove},
		"at least one hint": {"drill.json", func(s string) string {
			return regexp.MustCompile(`(?s)"hints": \[.*?\n  \],`).ReplaceAllString(s, `"hints": [],`)
		}},
		"name the files the learner": {"drill.json", replace(`"edit": ["retry.py"]`, `"edit": []`)},
	} {
		if err := broken(t, change.file, change.change); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}

func TestCleanRemovesWhatCouldRewriteTheTerminal(t *testing.T) {
	got := Clean("a\x1b[2J\x1b[31mred\x1b]0;title\x07 b\r\x00\x08\u202e\u200b c\td\ne\xff")
	if want := "ared b c\td\ne?"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func ran(exit int, lines ...string) docker.Ran {
	return docker.Ran{Exit: exit, Output: []byte(strings.Join(lines, "\n"))}
}

var twoCases = []Case{{ID: "TestA", Title: "a", Example: true}, {ID: "TestB", Title: "b"}}

func block(name, code string, lines ...string) string {
	return "@refault case " + name + "\n" + strings.Join(lines, "\n") + "\n@refault end " + name + " " + code
}

func TestReadingACheck(t *testing.T) {
	passA := block("TestA", "0", "=== RUN   TestA", "--- PASS: TestA (0.00s)", "PASS")
	passB := block("TestB", "0", "--- PASS: TestB (0.00s)")
	frame := func(exit int, blocks ...string) docker.Ran {
		return ran(exit, "@refault build", "@refault test", strings.Join(blocks, "\n"), "@refault done")
	}
	for name, one := range map[string]struct {
		ran      docker.Ran
		passed   bool
		statuses []Status
		message  string // Of the second case.
	}{
		"all pass": {frame(0, passA, passB), true, []Status{Passed, Passed}, ""},
		"a failure says input, expected and got": {
			frame(1, passA, block("TestB", "1", "=== RUN   TestB", "noise the program printed",
				"    more_test.go:12: input: 3 jobs", "        expected: 3 calls", "        got: 0 calls",
				"--- FAIL: TestB (0.00s)", "panic: deadlock: main bubble goroutine has exited but blocked goroutines remain", "goroutine 1", "FAIL")),
			false, []Status{Passed, Failed}, "input: 3 jobs\nexpected: 3 calls\ngot: 0 calls",
		},
		"a data race names the two accesses, and what the test saw": {
			frame(1, passA, block("TestB", "1", "WARNING: DATA RACE", "Write at 0x00c000012 by goroutine 8:", "  drill.Process.func1()",
				"      /work/pool.go:23 +0x1", "", "Previous write at 0x00c000012 by goroutine 9:", "      /work/more_test.go:9 +0x1",
				"      /work/pool.go:31 +0x1", "", "Goroutine 8 (running) created at:", "      /work/pool.go:19 +0x1",
				"    more_test.go:40: input: x", "        expected: y", "        got: z", "    testing.go:1: race detected during execution of test")),
			false, []Status{Passed, Failed}, "The race detector found two goroutines using the same memory without synchronisation, at pool.go:23 and pool.go:31.\ninput: x\nexpected: y\ngot: z",
		},
		"a crash":                                {frame(1, passA, block("TestB", "2", "panic: runtime error: index out of range", "goroutine 1")), false, []Status{Passed, Failed}, "The program crashed: panic: runtime error: index out of range"},
		"a blocked pool":                         {frame(1, passA, block("TestB", "2", "panic: deadlock: all goroutines in bubble are blocked")), false, []Status{Passed, Failed}, "Every goroutine was blocked, so it could never finish."},
		"too slow":                               {frame(1, passA, block("TestB", "2", "panic: test timed out after 5s")), false, []Status{Passed, TimedOut}, "did not finish within 5 seconds"},
		"leaving early is no pass":               {frame(0, passA, block("TestB", "0", "=== RUN   TestB")), false, []Status{Passed, Failed}, "=== RUN"},
		"a case that reports nothing failed":     {frame(0, passA), false, []Status{Passed, NotRun}, "did not run"},
		"a pass then a failure of the same case": {frame(1, passA, block("TestB", "1", "boom"), passB), false, []Status{Passed, Failed}, "boom"},
		"output limit":                           {docker.Ran{Stopped: docker.StoppedByOutput, Output: []byte("@refault build\n@refault test\n" + passA + "\n@refault case TestB\nxxx")}, false, []Status{Passed, TimedOut}, "still running"},
	} {
		result, err := read(twoCases, one.ran)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		var statuses []Status
		for _, c := range result.Cases {
			statuses = append(statuses, c.Status)
		}
		message := result.Cases[1].Message
		switch {
		case result.Passed != one.passed || len(statuses) != 2 || statuses[0] != one.statuses[0] || statuses[1] != one.statuses[1]:
			t.Errorf("%s: passed %v %v", name, result.Passed, statuses)
		case name == "leaving early is no pass":
		case one.message == "" && message != "" || !strings.Contains(message, one.message):
			t.Errorf("%s: message %q", name, message)
		}
	}
}

func TestAProgramThatDoesNotBuildShowsOnlyTheCompiler(t *testing.T) {
	result, err := read(twoCases, ran(3, "@refault build", "# drill", "./pool.go:9:2: undefined: x", ""))
	if err != nil || result.Passed || len(result.Cases) != 0 || result.Build != "./pool.go:9:2: undefined: x" {
		t.Fatalf("%+v %v", result, err)
	}
	result, err = read(twoCases, ran(2, "@refault build", "@refault test", "@refault broken", "cannot import name 'call'", "@refault end-broken", "@refault done"))
	if err != nil || result.Build != "cannot import name 'call'" || len(result.Cases) != 0 {
		t.Fatalf("%+v %v", result, err)
	}
}

// A fault of Docker or of the image is an error, never a wrong answer.
func TestACheckThatDidNotWorkIsNoAnswer(t *testing.T) {
	for name, r := range map[string]docker.Ran{
		"docker":                 ran(125, "Error response from daemon: no such image"),
		"the mount is closed":    ran(70, ""),
		"ended while building":   ran(130, "@refault build"),
		"ended while testing":    ran(2, "@refault build", "@refault test", "@refault case TestA"),
		"the script is not run":  ran(126, "/bin/sh: permission denied"),
		"docker hangs":           {Stopped: docker.StoppedByTime},
		"nothing at all, exit 0": ran(0, ""),
	} {
		if result, err := read(twoCases, r); err == nil {
			t.Errorf("%s: %+v", name, result)
		}
	}
}

func TestACheckCopiesOnlyTheProgram(t *testing.T) {
	var d *Drill
	for _, each := range drills(t) {
		if each.ID == "labels-lost-to-a-hiccup" {
			d = each
		}
	}
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"retry.py", "helpers/limits.py", "test_retry.py", "conftest.py", "my_test.py", ".secret.py", ".venv/lib.py", "venv/lib.py", "__pycache__/x.py", "notes.txt"} {
		write(name, "x = 1\n")
	}
	files, err := d.learnerFiles(dir)
	if err != nil || len(files) != 2 || files["retry.py"] == nil || files["helpers/limits.py"] == nil {
		t.Fatalf("%v %v", files, err)
	}

	// The drill's tests win over whatever the learner's folder holds.
	work := t.TempDir()
	files["test_retry.py"] = []byte("x = 1\n")
	all, err := d.withTests(files)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.assemble(work, all); err != nil {
		t.Fatal(err)
	}
	test, err := os.ReadFile(filepath.Join(work, "test_retry.py"))
	if err != nil || !strings.Contains(string(test), "def test_returns_the_first_answer") {
		t.Fatalf("%q %v", test, err)
	}
	for _, name := range []string{"retry.py", "helpers/limits.py", "test_more.py", ".refault"} {
		if _, err := os.Stat(filepath.Join(work, name)); err != nil {
			t.Error(err)
		}
	}

	write("big.py", strings.Repeat("#", maxBytes+1))
	if _, err := d.learnerFiles(dir); err == nil || !strings.Contains(err.Error(), "larger than 1 MB") {
		t.Errorf("a large file: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "big.py")); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "private.py")
	if err := os.WriteFile(outside, []byte("token = 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link.py")); err != nil {
		t.Skip("no links here:", err)
	}
	if _, err := d.learnerFiles(dir); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Errorf("a link: %v", err)
	}
}

func TestStartCheckHintCompareReset(t *testing.T) {
	home := t.TempDir()
	// The learner's lab, which no drill command may change.
	_, err := state.Update(home, func(s *state.State) error {
		s.Active = "backups-that-never-ran"
		s.Labs[s.Active] = &state.Progress{Prediction: "empty dumps"}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	labs, err := os.ReadFile(filepath.Join(home, "state.json"))
	if err != nil {
		t.Fatal(err)
	}

	r := &Runner{Drills: drills(t), Home: home}
	d, err := r.Find("labels-lost-to-a-hiccup")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Current(""); !errors.Is(err, ErrNoDrill) {
		t.Fatal(err)
	}
	if _, _, err := r.Check(context.Background(), d); !errors.Is(err, ErrNotStarted) {
		t.Fatal(err)
	}
	if err := r.Start(d); err != nil {
		t.Fatal(err)
	}
	if last, err := r.Current(""); err != nil || last != d {
		t.Fatal(last, err)
	}
	mine := filepath.Join(r.Workspace(d.ID), d.Edit[0])
	if err := os.WriteFile(mine, []byte("# mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.Start(d); err != nil { // Resumes.
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(mine); string(b) != "# mine\n" {
		t.Fatalf("start replaced the learner's file: %q", b)
	}

	answer := docker.Ran{Exit: 1, Output: []byte("@refault build\n@refault test\n@refault done")}
	r.box = func(context.Context, docker.Box) (docker.Ran, error) { return answer, nil }
	result, progress, err := r.Check(context.Background(), d)
	if err != nil || result.Passed || progress.PassedAt != nil {
		t.Fatalf("%+v %v", result, err)
	}
	if hint, ok, err := r.Hint(d); err != nil || !ok || hint.Number != 1 { // With no prediction.
		t.Fatal(hint, ok, err)
	}
	lines := []string{"@refault build", "@refault test"}
	for _, c := range d.Cases {
		lines = append(lines, block(c.ID, "0", "--- PASS: "+c.ID))
	}
	answer = ran(0, append(lines, "@refault done")...)
	if result, progress, err = r.Check(context.Background(), d); err != nil || !result.Passed || progress.Outcome != practice.SolvedWithHints {
		t.Fatalf("%+v %+v %v", result, progress, err)
	}
	if files, passed, err := r.Compare(d); err != nil || !passed || len(files) == 0 || files[0].Yours != "# mine\n" {
		t.Fatal(files, passed, err)
	}
	if p, _ := r.Progress(d.ID); p.Outcome != practice.SolvedWithHints || !p.SolutionShown {
		t.Fatalf("a later look changed the result: %+v", p)
	}

	// A reset while a check runs: the pass belonged to the files before it.
	r.box = func(context.Context, docker.Box) (docker.Ran, error) { return answer, r.Reset(d) }
	if _, progress, err = r.Check(context.Background(), d); err != nil || progress.PassedAt != nil {
		t.Fatalf("after a reset in the middle: %+v %v", progress, err)
	}
	if err := os.WriteFile(mine, []byte("# mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.Reset(d); err != nil {
		t.Fatal(err)
	}
	if p, _ := r.Progress(d.ID); p == nil || p.PassedAt != nil || p.HintsUsed != 0 || p.SolutionShown {
		t.Fatalf("after reset: %+v", p)
	}
	if b, _ := os.ReadFile(mine); string(b) == "# mine\n" {
		t.Fatal("reset kept the edit")
	}
	if after, err := os.ReadFile(filepath.Join(home, "state.json")); err != nil || string(after) != string(labs) {
		t.Fatalf("a drill changed the labs: %s %v", after, err)
	}
}
