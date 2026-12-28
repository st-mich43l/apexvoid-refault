package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

const labID = "backups-that-never-ran"

// fakeDocker puts a stand-in for docker on PATH. Checks exit with checkStatus.
func fakeDocker(t *testing.T, checkStatus string) (home string) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \" $* \" in *' exec '*) echo output; exit " + checkStatus + ";; esac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	home = t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("REFAULT_HOME", home)
	return home
}

func run(t *testing.T, input string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := (&App{In: strings.NewReader(input), Out: &out, Version: "test"}).Run(context.Background(), args)
	return out.String(), err
}

func must(t *testing.T, args ...string) string {
	t.Helper()
	out, err := run(t, "", args...)
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return out
}

func TestCommandsNeedAStartedLab(t *testing.T) {
	fakeDocker(t, "0")
	if _, err := run(t, "", "check"); err == nil || !strings.Contains(err.Error(), "no lab started") {
		t.Fatalf("got %v", err)
	}
	if _, err := run(t, "", "start", "../escape"); err == nil {
		t.Fatal("start accepted an unknown lab")
	}
}

func TestHintsNeedAPredictionAndAreCounted(t *testing.T) {
	home := fakeDocker(t, "0")
	must(t, "start", labID)
	if _, err := run(t, "", "hint"); err == nil {
		t.Fatal("hint worked without a prediction")
	}
	must(t, "predict", "the", "dump", "is", "empty")
	if out := must(t, "hint"); !strings.HasPrefix(out, "Hint 1 of ") {
		t.Fatalf("got %q", out)
	}
	s, err := state.Load(home)
	if err != nil {
		t.Fatal(err)
	}
	if p := s.Labs[labID]; p.HintsUsed != 1 || p.Prediction != "the dump is empty" {
		t.Fatalf("got %+v", p)
	}
}

func TestCheckRecordsAPassOnlyWhenEverythingPasses(t *testing.T) {
	for status, wantPass := range map[string]bool{"0": true, "1": false} {
		home := fakeDocker(t, status)
		must(t, "start", labID)
		out, err := run(t, "", "check")
		s, loadErr := state.Load(home)
		if loadErr != nil {
			t.Fatal(loadErr)
		}
		if passed := s.Labs[labID].PassedAt != nil; passed != wantPass || (err == nil) != wantPass {
			t.Errorf("status %s: passed=%v err=%v\n%s", status, passed, err, out)
		}
	}
}

func TestBrokenDockerIsNotReportedAsAFailedCheck(t *testing.T) {
	fakeDocker(t, "125")
	must(t, "start", labID)
	if _, err := run(t, "", "check"); err == nil || err == ErrChecksFailed {
		t.Fatalf("got %v", err)
	}
}

func TestResetAsksBeforeDeletingEdits(t *testing.T) {
	home := fakeDocker(t, "0")
	must(t, "start", labID)
	edited := filepath.Join(home, "labs", labID, "backup", "backup.sh")
	if err := os.WriteFile(edited, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	must(t, "start", labID)
	must(t, "reset") // Empty input means no.
	if b, _ := os.ReadFile(edited); string(b) != "mine" {
		t.Fatal("edits were lost without a yes")
	}
	must(t, "reset", "--yes")
	if b, _ := os.ReadFile(edited); string(b) == "mine" {
		t.Fatal("reset kept the edits")
	}
}
