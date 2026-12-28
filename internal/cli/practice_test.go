package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// fakeLab is a lab whose probes print what the files in the returned folder
// hold, and whose checks exit with the status in "check". As with Docker, nothing
// can run inside it before `up`.
func fakeLab(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the Docker stub is a shell script")
	}
	bin, system := t.TempDir(), t.TempDir()
	stub := `#!/bin/sh
for last; do :; done
case " $* " in
*" up "*) : > "` + system + `/up" ;;
*" exec "*)
    [ -e "` + system + `/up" ] || { echo 'service "backup" is not running' >&2; exit 1; }
    case "$last" in
    *"pg_dump --version"*) cat "` + system + `/version" ;;
    *"newest file"*) cat "` + system + `/size" ;;
    *) echo output; exit "$(cat "` + system + `/check")" ;;
    esac ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("REFAULT_HOME", t.TempDir())
	set(t, system, "version", "15")
	set(t, system, "size", "0")
	set(t, system, "check", "1")
	return system
}

func set(t *testing.T, dir, name, value string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0o644); err != nil {
		t.Fatal(err)
	}
}

func progress(t *testing.T) *state.Progress {
	t.Helper()
	st, err := state.Load(os.Getenv("REFAULT_HOME"))
	if err != nil {
		t.Fatal(err)
	}
	return st.Labs[labID]
}

func wants(t *testing.T, output string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(output, part) {
			t.Errorf("output lacks %q:\n%s", part, output)
		}
	}
}

func TestQuestionsAndAnswers(t *testing.T) {
	fakeLab(t)
	must(t, "start", labID)

	out := must(t, "questions")
	wants(t, out, "[open] dump-size", "[locked] cause", "Write down a cause first")
	if strings.Contains(out, "scheduler") || strings.Contains(out, "fresh-backup") {
		t.Errorf("locked options are shown:\n%s", out)
	}
	if _, err := run(t, "", "answer", "cause", "version"); err == nil || !strings.Contains(err.Error(), "is locked") {
		t.Fatalf("locked: %v", err)
	}

	wants(t, must(t, "answer", "dump-size", "12"), "Not that.", "--reveal")
	wants(t, must(t, "answer", "dump-size", "0"), "Right.", "empty file")

	must(t, "predict", "the client is old")
	wants(t, must(t, "questions"), "[answered] dump-size", "[open] cause", "scheduler")
	wants(t, must(t, "answer", "cause", "disk"), "Not that.", "df -h /backups")
	wants(t, must(t, "answer", "cause", "version"), "Right.")
	wants(t, must(t, "answer", "pg-dump-version", "--reveal"), "Answer: 15")

	out = must(t, "status")
	wants(t, out, "Investigate  done   1 of 2 answered, 1 shown", "Predict      done", "Fix          to do")

	if _, err := run(t, "", "answer", "cause", "gremlins"); err == nil || !strings.Contains(err.Error(), "not one of the options") {
		t.Fatalf("unknown option: %v", err)
	}
}

func TestProbeFailureIsReportedAsABrokenLab(t *testing.T) {
	system := fakeLab(t)
	set(t, system, "size", "") // The probe for the dump size is broken.
	wants(t, must(t, "start", labID), "Note:", "dump-size")

	out, err := run(t, "", "answer", "dump-size", "0")
	if err == nil || !strings.Contains(err.Error(), "nothing was marked") {
		t.Fatalf("got %v\n%s", err, out)
	}
	if strings.Contains(out, "Not that") || progress(t).Answers != nil {
		t.Fatal("a broken probe was treated as a wrong answer")
	}
	// check still runs, and says why the evidence was not saved.
	out, _ = run(t, "", "check")
	wants(t, out, "Note:", "FAIL")
}

// The learner fixes the system their own way, answering only afterwards.
func TestAnAlternativeFixPassesAndOldEvidenceStillCounts(t *testing.T) {
	system := fakeLab(t)
	must(t, "start", labID)
	must(t, "predict", "old client")
	if _, err := run(t, "", "check"); err == nil {
		t.Fatal("check passed on the broken lab")
	}

	mine := filepath.Join(os.Getenv("REFAULT_HOME"), "labs", labID, "backup", "Dockerfile")
	set(t, filepath.Dir(mine), "Dockerfile", "FROM postgres:18-alpine\n")
	set(t, system, "version", "18")
	set(t, system, "size", "4096")
	set(t, system, "check", "0")

	out := must(t, "check")
	wants(t, out, "All checks passed.", "Result: solved", "Your prediction was: old client", "Still to answer:", "refault solution")
	if strings.Contains(out, "What was broken") {
		t.Error("check told the cause before it was answered")
	}
	wants(t, must(t, "answer", "pg-dump-version", "15"), "Right.")
	wants(t, must(t, "answer", "dump-size", "0"), "Right.")

	out = must(t, "solution") // No question after a pass.
	wants(t, out, "Your fix passed. The reference is one other way to do it.",
		"--- yours/backup/Dockerfile", "+++ reference/backup/Dockerfile", "-FROM postgres:18-alpine", "+FROM postgres:17-alpine",
		"== backup/backup.sh", "What was broken")
	if strings.Contains(out, "[y/N]") {
		t.Error("asked for confirmation after a pass")
	}
	if p := progress(t); p.Outcome != "solved" {
		t.Errorf("outcome %q", p.Outcome)
	}
	wants(t, must(t, "list"), "solved on ", "hints used: 0")
}

func TestSolutionBeforeAPassAsksAndIsRecorded(t *testing.T) {
	system := fakeLab(t)
	must(t, "start", labID)

	out, err := run(t, "n\n", "solution")
	if err != nil {
		t.Fatal(err)
	}
	wants(t, out, "[y/N]", "Nothing shown.")
	if strings.Contains(out, "reference/") || progress(t).SolutionShown {
		t.Fatal("declining still showed or recorded the solution")
	}

	if out, err = run(t, "y\n", "solution"); err != nil {
		t.Fatal(err)
	}
	wants(t, out, "+++ reference/backup/Dockerfile", "What was broken")
	if strings.Contains(out, "Your fix passed") {
		t.Error("claimed a pass")
	}
	set(t, system, "check", "0")
	wants(t, must(t, "check"), "Result: solved after seeing the answer")
	wants(t, must(t, "list"), "solved after seeing the answer on ")

	// reset forgets the answers and the saved evidence with everything else, and
	// reads the new system.
	must(t, "answer", "dump-size", "0")
	set(t, system, "size", "7")
	must(t, "reset", "--yes")
	p := progress(t)
	if p.Outcome != "" || p.Answers != nil || p.SolutionShown || p.PassedAt != nil || p.Expected["dump-size"] != "7" {
		t.Fatalf("reset kept %+v", p)
	}
}

// fix stands for a learner's fix that has reached the running system.
func fix(t *testing.T, system string) {
	t.Helper()
	dockerfile := filepath.Join(os.Getenv("REFAULT_HOME"), "labs", labID, "backup", "Dockerfile")
	set(t, filepath.Dir(dockerfile), "Dockerfile", "FROM postgres:17-alpine\n")
	set(t, system, "version", "17")
	set(t, system, "size", "4096")
}

func TestStartSavesTheExpectedValues(t *testing.T) {
	system := fakeLab(t)
	must(t, "start", labID)
	fix(t, system)
	must(t, "start", labID) // Rebuilds before any answer or check.
	wants(t, must(t, "answer", "pg-dump-version", "15"), "Right.")
	wants(t, must(t, "answer", "dump-size", "0"), "Right.")
}

// Progress from before the values were saved at start.
func TestResumeReadsTheEvidenceBeforeTheRebuild(t *testing.T) {
	fakeLab(t)
	must(t, "start", labID)
	forgetExpected(t)
	dockerfile := filepath.Join(os.Getenv("REFAULT_HOME"), "labs", labID, "backup", "Dockerfile")
	set(t, filepath.Dir(dockerfile), "Dockerfile", "FROM postgres:17-alpine\n") // Not built yet.
	must(t, "start", labID)
	if got := progress(t).Expected["pg-dump-version"]; got != "15" {
		t.Fatalf("saved %q", got)
	}
}

// With no containers left to read and an edited workspace, what `start` builds
// is not the broken system, so nothing may be saved from it.
func TestStartSavesNothingFromAnEditedSystem(t *testing.T) {
	system := fakeLab(t)
	must(t, "start", labID)
	forgetExpected(t)
	if err := os.Remove(filepath.Join(system, "up")); err != nil {
		t.Fatal(err)
	}
	fix(t, system)
	must(t, "start", labID)
	if got := progress(t).Expected; len(got) != 0 {
		t.Fatalf("saved %v", got)
	}
}

func forgetExpected(t *testing.T) {
	t.Helper()
	st, err := state.Load(os.Getenv("REFAULT_HOME"))
	if err != nil {
		t.Fatal(err)
	}
	st.Labs[labID].Expected = nil
	if err := st.Save(); err != nil {
		t.Fatal(err)
	}
}

func TestSolutionYesSkipsTheQuestionAndHintsAreRecorded(t *testing.T) {
	system := fakeLab(t)
	must(t, "start", labID)
	must(t, "predict", "x")
	must(t, "hint")
	set(t, system, "check", "0")
	wants(t, must(t, "check"), "Result: solved with hints")
	must(t, "reset", "--yes")
	if out := must(t, "solution", "--yes"); strings.Contains(out, "[y/N]") {
		t.Errorf("--yes still asked:\n%s", out)
	}
}
