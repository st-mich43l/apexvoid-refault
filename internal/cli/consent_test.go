package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// A lab with wide permissions, with a stand-in for docker that records its calls.
func TestWidePermissionsNeedConsentAndAreRemovedOnStop(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the Docker stub is a shell script")
	}
	bin, home := t.TempDir(), t.TempDir()
	calls := filepath.Join(bin, "calls")
	stub := "#!/bin/sh\necho \"$*\" >> \"" + calls + "\"\n"
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("REFAULT_HOME", home)

	command := func(input string, args ...string) string {
		t.Helper()
		var out bytes.Buffer
		a := &App{In: strings.NewReader(input), Out: &out, catalogue: os.DirFS("testdata/cluster")}
		if err := a.Run(context.Background(), args); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out.String())
		}
		return out.String()
	}
	called := func() string {
		b, _ := os.ReadFile(calls)
		return string(b)
	}

	wants(t, command("", "list"), "2000 MB of memory", "Needs a container with wide permissions")

	// Anything but yes starts nothing, not even the files.
	for _, answer := range []string{"", "n\n", "maybe\n"} {
		wants(t, command(answer, "start", "cluster-proof"), "take control of your computer", "Nothing was started.")
	}
	if strings.Contains(called(), " up ") {
		t.Fatalf("containers were started without consent:\n%s", called())
	}
	if _, err := os.Stat(filepath.Join(home, "labs", "cluster-proof")); err == nil {
		t.Fatal("files were unpacked without consent")
	}

	wants(t, command("y\n", "start", "cluster-proof"), "Start it?")
	s, err := state.Load(home)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Agreed) != 1 || s.Agreed[0] != "cluster-proof" {
		t.Fatalf("consent was not recorded: %v", s.Agreed)
	}
	if out := command("", "start", "cluster-proof"); strings.Contains(out, "Start it?") {
		t.Fatalf("asked a second time:\n%s", out)
	}

	wants(t, command("", "stop"), "removed", "your files are kept")
	if !strings.Contains(called(), "down --volumes --remove-orphans") {
		t.Fatalf("stop did not remove the volumes:\n%s", called())
	}
}

func TestYesAgreesWithoutAsking(t *testing.T) {
	fakeDocker(t, "0")
	var out bytes.Buffer
	a := &App{In: strings.NewReader(""), Out: &out, catalogue: os.DirFS("testdata/cluster")}
	if err := a.Run(context.Background(), []string{"start", "cluster-proof", "--yes"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "Start it?") || !strings.Contains(out.String(), "wide permissions") {
		t.Fatalf("--yes must still say what is started, without asking:\n%s", out.String())
	}
}

// proofWithInterview is the proof lab with a borrowed set of interview questions.
func proofWithInterview(t *testing.T) fstest.MapFS {
	t.Helper()
	lab := fstest.MapFS{}
	root := os.DirFS("testdata/cluster")
	err := fs.WalkDir(root, "labs", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(root, name)
		lab[name] = &fstest.MapFile{Data: data}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	borrowed, err := fs.ReadFile(refault.Labs, "labs/backups-that-never-ran/interview.json")
	if err != nil {
		t.Fatal(err)
	}
	var all map[string]map[string]json.RawMessage // troubleshooting, designReview, story.
	if err := json.Unmarshal(borrowed, &all); err != nil {
		t.Fatal(err)
	}
	mid, err := json.Marshal(map[string]any{
		"troubleshooting": map[string]any{"mid": withChecks(t, all["troubleshooting"]["mid"], "open")},
		"story":           all["story"],
	})
	if err != nil {
		t.Fatal(err)
	}
	lab["labs/cluster-proof/interview.json"] = &fstest.MapFile{Data: mid}
	return lab
}

// withChecks points a borrowed set of questions at this lab's checks.
func withChecks(t *testing.T, set json.RawMessage, checks ...string) map[string]any {
	t.Helper()
	var fields map[string]any
	if err := json.Unmarshal(set, &fields); err != nil {
		t.Fatal(err)
	}
	fields["checks"] = checks
	return fields
}

func TestAnInterviewAsksBeforeItStartsWidePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the Docker stub is a shell script")
	}
	bin, home := t.TempDir(), t.TempDir()
	calls := filepath.Join(bin, "calls")
	stub := "#!/bin/sh\necho \"$*\" >> \"" + calls + "\"\n"
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("REFAULT_HOME", home)
	catalogue := proofWithInterview(t)

	command := func(input string, args ...string) string {
		t.Helper()
		var out bytes.Buffer
		a := &App{In: strings.NewReader(input), Out: &out, catalogue: catalogue}
		if err := a.Run(context.Background(), append([]string{"interview"}, args...)); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out.String())
		}
		return out.String()
	}
	called := func() string {
		b, _ := os.ReadFile(calls)
		return string(b)
	}
	start := []string{"--level", "mid", "--round", "troubleshooting"}

	out := command("n\n", start...)
	wants(t, out, "This interview's system needs a container with wide permissions", "Nothing was started.")
	if strings.Contains(out, proofID) || strings.Contains(out, "Cluster proof") {
		t.Fatalf("the question names the lab:\n%s", out)
	}
	if strings.Contains(called(), " up ") {
		t.Fatalf("containers were started without consent:\n%s", called())
	}
	wants(t, command("", "list"), "No interviews yet")

	wants(t, command("", append(start, "--yes")...), "Interview 1:")
	wants(t, command("", "finish"), "finished")
	if !strings.Contains(called(), "down --volumes --remove-orphans") {
		t.Fatalf("finishing did not remove the volumes:\n%s", called())
	}
}
