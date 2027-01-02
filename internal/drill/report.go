package drill

// Reading what a check printed. The output is from the learner's program, so it
// is cleaned before anything else, and it is only ever shown as text.

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/st-mich43l/apexvoid-refault/internal/docker"
)

// Status is what came of one case.
type Status string

const (
	Passed   Status = "passed"
	Failed   Status = "failed"
	TimedOut Status = "timed out"
	NotRun   Status = "not run"
	Skipped  Status = "skipped"
	// Crashed is a test whose program ended before the test could report: it is
	// no pass, and no finding of its own either.
	Crashed Status = "crashed"
)

// StoppedByMemory joins the limits of docker.Box: the program used all its memory.
const StoppedByMemory = "memory"

type CaseResult struct {
	Case
	Status  Status
	Message string // The input, what was expected and what happened.
}

// Result is what came of a check.
type Result struct {
	Cases []CaseResult
	// Build is what the compiler said of a program that does not build. There is
	// nothing else to show then.
	Build   string
	Stopped string // The limit that ended the check early, or empty.
	Passed  bool
	// Testing is what came of a testing drill, which has no Cases of its own.
	Testing *TestingResult
	// Design is what came of an architecture drill.
	Design *DesignResult
}

// Limit says in words which limit ended a check.
func (r Result) Limit() string {
	switch r.Stopped {
	case docker.StoppedByTime:
		return fmt.Sprintf("The check stopped after %d seconds, the most a check may take.", int(docker.BoxTime.Seconds()))
	case docker.StoppedByOutput:
		return "The check stopped: your program printed more than 1 MB."
	case StoppedByMemory:
		return "The check stopped: your program used more than " + strings.TrimSuffix(docker.BoxMemory, "m") + " MB of memory."
	}
	return ""
}

var escapes = regexp.MustCompile("\x1b\\[[0-?]*[ -/]*[@-~]|\x1b\\][^\x07\x1b]*(\x07|\x1b\\\\)")

// Clean makes a program's output safe to print: no terminal escapes, no control
// characters and none that reorder or hide text.
func Clean(s string) string {
	s = escapes.ReplaceAllString(strings.ToValidUTF8(s, "?"), "")
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp):
			return -1
		}
		return r
	}, s)
}

const marker = "@refault "

// transcript is what one run of the tests printed, read.
type transcript struct {
	build   string // The compiler's words, when the program does not build.
	stopped string // The limit that ended the run, or empty.
	names   []string
	status  map[string]Status
	message map[string]string
	running string // The test that had not ended when the run did.
	crashed bool   // The test program ended before all its tests did.
	clean   bool   // The run ended well.
}

// parse reads the output of a box. An error means that the check did not work,
// which is never the learner's answer being wrong. positions keeps the file and
// line of a failure, which matters when the learner wrote the test.
func parse(ran docker.Ran, positions bool) (transcript, error) {
	var (
		t                            = transcript{stopped: ran.Stopped, status: map[string]Status{}, message: map[string]string{}}
		built, tested, done, broken  bool
		before, block, brokenMessage []string
		at                           string
	)
	output := Clean(string(ran.Output))
	for _, line := range strings.Split(output, "\n") {
		word, marked := strings.CutPrefix(line, marker)
		fields := strings.Fields(word)
		switch {
		case marked && word == "build":
			built = true
		case marked && word == "test":
			tested = true
		case marked && word == "done":
			done = true
		case marked && word == "crashed":
			t.crashed = true
		case marked && len(fields) == 2 && fields[0] == "case":
			t.running, block, at = fields[1], nil, ""
		case marked && len(fields) == 2 && fields[0] == "at":
			at = fields[1]
		case marked && len(fields) == 3 && fields[0] == "end" && fields[1] == t.running:
			code, err := strconv.Atoi(fields[2])
			status, message := judge(t.running, code, err, block, positions)
			if positions && at != "" && status == Failed {
				message += "\nat " + at
			}
			t.note(t.running, status, message)
			t.running = ""
		case marked && word == "broken":
			broken, block = true, nil
		case marked && word == "end-broken":
			brokenMessage, broken = append(brokenMessage, block...), false
		case t.running != "" || broken:
			block = append(block, line)
		case built && !tested:
			before = append(before, line)
		}
	}

	if ran.Stopped == "" && ran.Exit == 137 {
		t.stopped = StoppedByMemory
	}
	switch {
	case !built: // Whatever ended it, the program never had its turn.
		return t, fmt.Errorf("the check could not run (exit status %d):\n%s", ran.Exit, tail(output))
	case built && !tested && t.stopped == "":
		if ran.Exit != 3 {
			return t, fmt.Errorf("the check did not finish (exit status %d):\n%s", ran.Exit, tail(output))
		}
		t.build = compilerSaid(before)
		return t, nil
	case tested && !done && !t.crashed && t.stopped == "":
		return t, fmt.Errorf("the check did not finish (exit status %d):\n%s", ran.Exit, tail(output))
	case len(brokenMessage) > 0:
		t.build = compilerSaid(brokenMessage)
		return t, nil
	}
	t.clean = t.stopped == "" && ran.Exit == 0
	return t, nil
}

// rank orders what several reports of one name say: a failure outweighs a pass,
// and a pass outweighs a skip.
func rank(s Status) int {
	switch s {
	case Skipped:
		return 0
	case Passed:
		return 1
	}
	return 2
}

func (t *transcript) note(name string, status Status, message string) {
	old, seen := t.status[name]
	if !seen {
		t.names = append(t.names, name)
	}
	if !seen || rank(status) > rank(old) {
		t.status[name], t.message[name] = status, message
	}
}

// read turns the output of a box into the result of a code drill.
func read(cases []Case, ran docker.Ran) (Result, error) {
	t, err := parse(ran, false)
	result := Result{Stopped: t.stopped, Build: t.build}
	if err == nil && t.crashed && t.stopped == "" {
		// A program under test that ends the process leaves nothing to mark.
		err = fmt.Errorf("the check did not finish (exit status %d):\n%s", ran.Exit, tail(Clean(string(ran.Output))))
	}
	if err != nil || t.build != "" {
		return result, err
	}
	result.Passed = t.clean
	for _, c := range cases {
		status, ok := t.status[c.ID]
		message := t.message[c.ID]
		switch {
		case status == Crashed:
			status = Failed // Here the tests are the drill's, so the program is at fault.
		case !ok && c.ID == t.running:
			status, message = TimedOut, "was still running when the check stopped"
		case !ok:
			status, message = NotRun, "did not run: the program or the check stopped before it"
		}
		result.Passed = result.Passed && status == Passed
		result.Cases = append(result.Cases, CaseResult{c, status, message})
	}
	return result, nil
}

// judge decides one test from its block. It passes only when the test program
// ended well and said so: a program that ends the process early has not passed.
func judge(name string, code int, err error, block []string, positions bool) (Status, string) {
	text := strings.Join(block, "\n")
	reported := func(outcome string) bool {
		line := "--- " + outcome + ": " + name
		return slices.ContainsFunc(block, func(l string) bool { return l == line || strings.HasPrefix(l, line+" ") })
	}
	switch {
	case err == nil && code == 0 && reported("PASS"):
		return Passed, ""
	case err == nil && code == 0 && reported("SKIP"):
		return Skipped, "was skipped"
	case strings.Contains(text, "test timed out after") || strings.Contains(text, "did not finish within"):
		return TimedOut, "did not finish within 5 seconds"
	case code == 137:
		return Crashed, "the program was ended, most likely for using too much memory"
	case reported("FAIL"):
		return Failed, explain(block, positions)
	}
	return Crashed, explain(block, positions)
}

const (
	messageLines = 20
	lineLength   = 300
)

var (
	testPosition = regexp.MustCompile(`^(\s*)[A-Za-z0-9_]+_test\.go:\d+: `)
	sourceLine   = regexp.MustCompile(`^\s+/work/([A-Za-z0-9_./-]+\.go:\d+)`)
	accessHeader = regexp.MustCompile(`^(Previous )?([Aa]tomic )?([Rr]ead|[Ww]rite) at 0x`)
)

// raceBetween names the two places of a data race: the first line of each
// access, and not where the goroutines were started. Lines of tests are named
// only when the learner wrote them.
func raceBetween(block []string, tests bool) string {
	var places []string
	access := false
	for _, line := range block {
		if accessHeader.MatchString(line) {
			access = true
			continue
		}
		if m := sourceLine.FindStringSubmatch(line); access && m != nil && (tests || !strings.Contains(m[1], "_test.go")) {
			access = false
			if !slices.Contains(places, m[1]) && len(places) < 2 {
				places = append(places, m[1])
			}
		}
	}
	said := "The race detector found two goroutines using the same memory without synchronisation"
	if len(places) > 0 {
		said += ", at " + strings.Join(places, " and ")
	}
	return said + "."
}

// said is what the test itself reported: the input and what came of it.
func said(block []string) []string {
	var lines []string
	for _, line := range block {
		trimmed := strings.TrimSpace(testPosition.ReplaceAllString(line, "$1"))
		switch {
		case strings.HasPrefix(trimmed, "input:"):
			lines = []string{trimmed}
		case len(lines) > 0 && (strings.HasPrefix(trimmed, "expected:") || strings.HasPrefix(trimmed, "got:")):
			lines = append(lines, trimmed)
		}
	}
	return lines
}

// explain picks from a failed case what says how the program behaved.
func explain(block []string, positions bool) string {
	if slices.Contains(block, "WARNING: DATA RACE") {
		return shorten(append([]string{raceBetween(block, positions)}, said(block)...))
	}

	var lines []string
	crash := ""
	for _, line := range block {
		if strings.HasPrefix(line, "panic: ") || strings.HasPrefix(line, "fatal error: ") {
			crash = line
			break
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || trimmed == "FAIL" || trimmed == "PASS" || strings.HasPrefix(trimmed, "=== ") ||
			strings.HasPrefix(trimmed, "--- FAIL") || strings.HasPrefix(trimmed, "--- PASS") ||
			strings.HasPrefix(trimmed, "--- SKIP") {
			continue
		}
		if !positions {
			line = testPosition.ReplaceAllString(line, "$1")
		}
		lines = append(lines, line)
	}
	// What the program printed on the way comes before the test's own words.
	if at := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), "input:") }); at > 0 {
		lines = lines[at:]
	}
	if len(lines) == 0 {
		switch {
		case strings.Contains(crash, "blocked goroutines remain"):
			return "Goroutines it started were still blocked when the case ended."
		case strings.Contains(crash, "all goroutines"):
			return "Every goroutine was blocked, so it could never finish."
		case crash != "":
			lines = []string{"The program crashed: " + crash}
		default:
			return "The test failed without saying why."
		}
	}
	return shorten(dedent(lines))
}

func dedent(lines []string) []string {
	cut := -1
	for _, l := range lines[1:] {
		if n := len(l) - len(strings.TrimLeft(l, " ")); cut < 0 || n < cut {
			cut = n
		}
	}
	out := []string{strings.TrimLeft(lines[0], " \t")}
	for _, l := range lines[1:] {
		out = append(out, l[max(cut, 0):])
	}
	return out
}

func shorten(lines []string) string {
	if len(lines) > messageLines {
		lines = append(lines[:messageLines:messageLines], "...")
	}
	for i, l := range lines {
		if r := []rune(l); len(r) > lineLength {
			lines[i] = string(r[:lineLength]) + "..."
		}
	}
	return strings.Join(lines, "\n")
}

// compilerSaid keeps the compiler's own lines.
func compilerSaid(lines []string) string {
	var kept []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" && l != "# drill" && !strings.HasPrefix(l, "# drill ") {
			kept = append(kept, l)
		}
	}
	return shorten(kept)
}

// tail is the end of an output, for a check that did not work.
func tail(output string) string {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	return shorten(lines[max(0, len(lines)-10):])
}
