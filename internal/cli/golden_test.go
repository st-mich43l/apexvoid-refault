package cli

// Every command's output is held in testdata/golden/transcript.txt, recorded
// before the logic moved into internal/runner. After an intended change:
//
//	go test ./internal/cli -run Transcript -update

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/st-mich43l/apexvoid-refault/internal/dockertest"
)

var update = flag.Bool("update", false, "record the command output again")

func TestMain(m *testing.M) {
	dockertest.Main()
	os.Exit(m.Run())
}

var dates = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)

func TestTranscript(t *testing.T) {
	fake := dockertest.Install(t)
	fake.Set("strict", "")
	fake.Set("version", "15")
	fake.Set("size", "0")
	fake.Set("check", "1")
	home := t.TempDir()
	t.Setenv("REFAULT_HOME", home)

	var all strings.Builder
	run := func(input string, args ...string) {
		t.Helper()
		var out bytes.Buffer
		app := &App{In: strings.NewReader(input), Out: &out, Version: "test", catalogue: os.DirFS("testdata/golden")}
		err := app.Run(context.Background(), args)
		fmt.Fprintf(&all, "$ refault %s", strings.Join(args, " "))
		if input != "" {
			fmt.Fprintf(&all, "   <<< %q", input)
		}
		all.WriteString("\n" + out.String())
		if err != nil {
			fmt.Fprintf(&all, "[error] %v\n", err)
		}
	}
	edit := func(text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(home, "labs", "sample", "app", "config.txt"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	run("", "help")
	run("", "version")
	run("", "nonsense")
	run("", "check")
	run("", "list")
	run("", "start")
	run("", "start", "no-such-lab")
	run("", "nonsense", "again")
	run("", "start", "sample")
	run("", "brief")
	run("", "status")
	run("", "list")
	run("", "questions")
	run("", "answer")
	run("", "answer", "nothing", "1")
	run("", "answer", "cause", "old")
	run("", "answer", "cause", "--reveal")
	run("", "answer", "size", "9")
	run("", "answer", "size", "0")
	run("", "answer", "version", "--reveal")
	run("", "hint")
	run("", "predict")
	run("", "predict", "the", "client", "is", "old")
	run("", "hint")
	run("", "hint")
	run("", "hint")
	run("", "questions")
	run("", "answer", "cause", "nonsense")
	run("", "answer", "cause", "disk")
	run("", "answer", "cause", "old")
	run("", "logs")
	run("", "logs", "app")
	run("", "solution")      // Says no.
	run("n\n", "solution")   // Says no.
	run("", "check")         // Both checks fail.
	fake.Set("check", "125") // Docker itself fails.
	run("", "check")
	fake.Set("check", "0")
	run("", "check")
	run("", "check") // A second pass changes nothing.
	run("", "status")
	run("", "questions")
	run("", "list")
	edit("retries=5\nname=sample\n")
	run("", "solution")
	run("", "stop")
	run("", "start", "sample") // Resumes with the edit.
	run("n\n", "reset")
	run("y\n", "reset")
	run("y\n", "solution") // Before passing: confirmed.
	run("", "reset", "--yes")
	run("", "solution", "--yes")
	run("", "stop")
	run("n\n", "start", "wide")
	run("y\n", "start", "wide")
	run("", "start", "wide")
	run("", "list")
	run("", "stop")

	// The paths of this computer, and today's date, are not part of the output.
	got := strings.ReplaceAll(all.String(), home, "$HOME")
	got = strings.ReplaceAll(got, "$HOME"+string(os.PathSeparator)+"labs"+string(os.PathSeparator), "$HOME/labs/")
	got = dates.ReplaceAllString(got, "DATE")

	file := filepath.Join("testdata", "golden", "transcript.txt")
	if *update {
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if got == string(want) {
		return
	}
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(string(want), "\n")
	for i := range min(len(gotLines), len(wantLines)) {
		if gotLines[i] != wantLines[i] {
			t.Fatalf("line %d differs\n got: %q\nwant: %q", i+1, gotLines[i], wantLines[i])
		}
	}
	t.Fatalf("%d lines, want %d", len(gotLines), len(wantLines))
}
