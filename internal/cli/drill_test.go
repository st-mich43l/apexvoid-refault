package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/st-mich43l/apexvoid-refault/internal/dockertest"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

const drillID = "labels-lost-to-a-hiccup"

// passingBox is what the container of the Python drill prints when all is well.
func passingBox() string {
	out := "@refault build\n@refault test\n"
	for _, name := range []string{
		"test_returns_the_first_answer", "test_tries_again_until_the_service_answers", "test_each_call_gets_the_time_left",
		"test_waits_are_random_below_a_limit", "test_the_limit_doubles_and_stops_at_two_seconds", "test_other_errors_are_not_retried",
		"test_gives_up_when_no_time_would_be_left", "test_no_attempt_after_the_budget", "test_keeps_trying_while_there_is_time",
	} {
		out += "@refault case " + name + "\n--- PASS: " + name + "\n@refault end " + name + " 0\n"
	}
	return out + "@refault done\n"
}

func TestDrillCommands(t *testing.T) {
	fake := dockertest.Install(t)
	home := t.TempDir()
	t.Setenv("REFAULT_HOME", home)
	has := func(out string, want ...string) {
		t.Helper()
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%q is not in:\n%s", w, out)
			}
		}
	}
	refused := func(want string, args ...string) {
		t.Helper()
		if _, err := run(t, "", args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: want %q, got %v", args, want, err)
		}
	}

	has(must(t, "drill"), "refault drill")
	has(must(t, "drill", "list"), drillID, "code, Python, Mid, about 25 min, not started", "thumbnails-stuck-at-release  (code, Go")
	has(must(t, "drill", "list", "--kind", "code", "--role", "platform"), "thumbnails-stuck-at-release")
	if out := must(t, "drill", "list", "--role", "platform"); strings.Contains(out, drillID) {
		t.Errorf("not a platform drill:\n%s", out)
	}
	refused("no kind called", "drill", "list", "--kind", "essay")
	refused("is not a role", "drill", "list", "--role", "wizard")
	refused("no drill started", "drill", "check")
	refused("no drill called", "drill", "start", "../escape")
	refused("usage", "drill", "start")
	refused("is not started", "drill", "check", drillID)
	refused("is not started", "drill", "hint", drillID)
	refused("is not started", "drill", "solution", drillID)
	refused("is not started", "drill", "reset", drillID, "--yes")

	has(must(t, "drill", "start", drillID), "# Labels are lost", "Your files: ", "Change: retry.py", "Building the image for Python drills")
	has(fake.Calls(), "build --tag refault-drill-python:")
	fake.Set("image", "")

	// Docker failing is not an answer.
	fake.Set("nocreate", "")
	refused("could not create the container", "drill", "check")
	if err := os.Remove(filepath.Join(fake.Dir(), "nocreate")); err != nil {
		t.Fatal(err)
	}
	fake.Set("box", "cannot run\n")
	fake.Set("boxexit", "125")
	refused("the check could not run", "drill", "check")

	fake.Set("box", "@refault build\n@refault test\n@refault case test_returns_the_first_answer\n\x1b[2Jgot: nothing\n@refault end test_returns_the_first_answer 1\n@refault done\n")
	fake.Set("boxexit", "1")
	out, err := run(t, "", "drill", "check")
	if !errors.Is(err, ErrChecksFailed) {
		t.Fatal(err)
	}
	has(out, "Examples", "FAIL  Returns the answer of a call that works\n      got: nothing", "More cases", "----  Each call", "0 of 9 cases passed.")
	if strings.ContainsRune(out, '\x1b') {
		t.Error("a terminal escape reached the screen")
	}
	has(fake.Calls(), "--network none", "--cap-drop ALL", "--security-opt no-new-privileges", "--user 65534:65534", "--read-only",
		"--memory 512m", "--pids-limit 256", "--log-driver none", "readonly", "rm --force refault-drill-")
	if strings.Contains(fake.Calls(), home) || strings.Contains(fake.Calls(), "docker.sock") {
		t.Errorf("a container was given more than the copy:\n%s", fake.Calls())
	}

	fake.Set("box", "@refault build\nSyntaxError: invalid syntax\n")
	fake.Set("boxexit", "3")
	out, err = run(t, "", "drill", "check")
	if !errors.Is(err, ErrChecksFailed) {
		t.Fatal(err)
	}
	has(out, "Your program does not build:\n      SyntaxError: invalid syntax\n")

	has(must(t, "drill", "hint"), "Hint 1 of 3")
	has(must(t, "drill", "solution"), "Nothing shown.") // No answer is no.
	fake.Set("box", passingBox())
	fake.Set("boxexit", "0")
	has(must(t, "drill", "check"), "All cases passed.", "Result: solved with hints")
	has(must(t, "drill", "solution"), "Your code passed.", "== retry.py", "+++ reference/retry.py")
	has(must(t, "drill", "list"), "solved with hints on ")
	has(must(t, "drill", "reset"), "Nothing changed.")
	has(must(t, "drill", "reset", drillID, "--yes"), "Back to the start.")
	has(must(t, "drill", "list"), "in progress")
	has(must(t, "drill", "solution", "--yes"), "== retry.py")
	has(must(t, "drill", "check"), "Result: solved after seeing the answer")

	// A drill is not a lab.
	refused("no lab started", "check")
	if _, err := os.Stat(filepath.Join(home, "state.json")); !errors.Is(err, os.ErrNotExist) {
		t.Error("a drill wrote the state of the labs")
	}
}

func TestACheckNeverBuildsAnImage(t *testing.T) {
	fake := dockertest.Install(t)
	t.Setenv("REFAULT_HOME", t.TempDir())
	must(t, "drill", "start", drillID)
	before := fake.Calls()
	_, err := run(t, "", "drill", "check")
	if err == nil || !strings.Contains(err.Error(), "is not built") {
		t.Fatal(err)
	}
	if after := strings.TrimPrefix(fake.Calls(), before); strings.Contains(after, "build ") || strings.Contains(after, "create ") {
		t.Fatalf("the check ran:\n%s", after)
	}
}

// The fake container says the same of every version, which is what tests that
// check nothing do.
func TestATestingDrill(t *testing.T) {
	fake := dockertest.Install(t)
	t.Setenv("REFAULT_HOME", t.TempDir())
	const id = "untested-backup-cleanup"
	has := func(out string, want ...string) {
		t.Helper()
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%q is not in:\n%s", w, out)
			}
		}
	}
	has(must(t, "drill", "list", "--kind", "testing"), id+"  (testing, Python, Mid", "untested-version-picker  (testing, Go")
	has(must(t, "drill", "start", id), "Write your tests in: test_retention.py")
	fake.Set("image", "")

	test := func(body, code string) {
		fake.Set("box", "@refault build\n@refault test\n@refault case test_a\n"+body+"\n@refault end test_a "+code+"\n@refault done\n")
		fake.Set("boxexit", code)
	}
	check := func(want ...string) {
		t.Helper()
		out, err := run(t, "", "drill", "check")
		if !errors.Is(err, ErrChecksFailed) {
			t.Fatalf("%v\n%s", err, out)
		}
		has(out, want...)
	}
	test("--- PASS: test_a", "0")
	check("each of 7 broken ones", "1 test passes the correct versions.", "caught 0 of 7", "  - what happens when a delete fails\n")
	test("--- FAIL: test_a\nassert 1 == 2", "1")
	check("Your tests reject a version that follows the description.", "It is the code in your folder.", "FAIL  test_a\n      assert 1 == 2")

	has(must(t, "drill", "solution"), "Nothing shown.")
	out := must(t, "drill", "solution", "--yes")
	has(out, "== test_retention.py", "+++ reference/test_retention.py",
		"== Broken: which backup of a day is kept\n", "--- correct/retention.py", "+++ broken/retention.py")
	if strings.Contains(out, "Your tests passed.") {
		t.Errorf("they did not:\n%s", out)
	}
}

// A design is changed with commands, and needs no Docker at all.
func TestAnArchitectureDrill(t *testing.T) {
	fake := dockertest.Install(t)
	t.Setenv("REFAULT_HOME", t.TempDir())
	const id = "checkout-hangs-with-the-courier"
	has := func(out string, want ...string) {
		t.Helper()
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%q is not in:\n%s", w, out)
			}
		}
	}
	refused := func(want string, args ...string) {
		t.Helper()
		if _, err := run(t, "", args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: want %q, got %v", args, want, err)
		}
	}
	has(must(t, "drill", "list", "--kind", "architecture"), id+"  (architecture, Mid, about 30 min, not started)")
	has(must(t, "drill", "rules"), "1. When a zone is lost", "https://www.rabbitmq.com/docs/confirms")
	has(must(t, "drill", "start", id), "Pinebox sells furniture", "TASK.md", "refault drill change <change> --because")
	has(must(t, "drill", "show"), "Checkout service -> Courier's booking system: waits with no time limit", "0 of 11 points spent", "[ ] booking-queue")

	out, err := run(t, "", "drill", "check")
	if !errors.Is(err, ErrChecksFailed) {
		t.Fatal(err)
	}
	has(out, "Cost: 0 of 11 points.", "FAIL  The courier takes 30 seconds to answer", "A customer waits 5. [rule 4]",
		"There is no booking worker in this design", "3 of 6 scenarios passed.")

	refused("usage", "drill", "change", "booking-queue")
	refused("say in one sentence", "drill", "change", "booking-queue", "--because", "  ")
	refused("has no change called", "drill", "change", "nothing", "--because", "x")
	refused("First make: booking-queue", "drill", "change", "queue-worker", "--because", "x")
	refused("is not made", "drill", "undo", "booking-queue")
	has(must(t, "drill", "change", "booking-queue", "--because", "one more thing to run"), "3 of 11 points spent.")
	refused("already made", "drill", "change", "booking-queue", "--because", "x")
	for _, change := range []string{"queue-worker", "stop-calling-at-checkout", "acknowledge-after", "order-number", "autoscale"} {
		must(t, "drill", "change", change, "--because", "it gives up "+change)
	}
	has(must(t, "drill", "show"), "* Booking queue (queue)", "* removed: Checkout service -> Courier's booking system", "You said it gives up: one more thing to run")
	has(must(t, "drill", "check"), "All scenarios passed, within the budget.", "Result: solved")
	has(must(t, "drill", "solution"), "One design that passes, at 10 of 11 points", "also yours    Add a durable queue", "You said it gives up: one more thing to run")
	has(must(t, "drill", "undo", "booking-queue"), "Taken back: booking-queue, queue-worker.")
	has(must(t, "drill", "reset", "--yes"), "The design is as it was given.")
	has(must(t, "drill", "show"), "0 of 11 points spent")

	// A box ticked in `refault ui` waits for its sentence, and is not marked yet.
	home := os.Getenv("REFAULT_HOME")
	err = state.UpdateDrills(home, func(s *state.Drills) error {
		s.Designs[id] = []state.Choice{{ID: "booking-queue"}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	has(must(t, "drill", "show"), "You said it gives up: (not said yet)")
	refused("has no sentence", "drill", "check")
	if calls := fake.Calls(); calls != "" {
		t.Errorf("a design used Docker:\n%s", calls)
	}

	// The commands of designs are not for other drills.
	must(t, "drill", "start", drillID)
	refused("is a code drill", "drill", "show")
	refused("is a code drill", "drill", "undo", "x")
}
