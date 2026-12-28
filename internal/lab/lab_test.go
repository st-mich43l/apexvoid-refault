package lab

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	refault "github.com/st-mich43l/apexvoid-refault"
)

func TestEmbeddedLabsAreValid(t *testing.T) {
	labs, err := LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	if len(labs) == 0 {
		t.Fatal("no labs embedded")
	}
}

func TestLoadRejectsMismatchedID(t *testing.T) {
	_, err := LoadAll(fstest.MapFS{"labs/one/lab.json": {Data: []byte(`{"id":"../two"}`)}})
	if err == nil || !strings.Contains(err.Error(), "must match the folder name") {
		t.Fatalf("got %v", err)
	}
}

func TestUnpackDoesNotLeakTheAnswer(t *testing.T) {
	labs, err := LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range labs {
		dir := filepath.Join(t.TempDir(), l.ID)
		if err := l.Unpack(dir); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"solution", "checks", "probes", "lab.json", "POSTMORTEM.md"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
				t.Errorf("%s: workspace contains %s", l.ID, name)
			}
		}
		if !l.Unchanged(dir) {
			t.Errorf("%s: a new workspace counts as changed", l.ID)
		}
		if err := l.ApplySolution(dir); err != nil {
			t.Fatal(err)
		}
		if l.Unchanged(dir) {
			t.Errorf("%s: the reference fix does not count as a change", l.ID)
		}
		if err := os.Remove(filepath.Join(dir, "compose.yaml")); err != nil {
			t.Fatal(err)
		}
		if l.Unchanged(dir) {
			t.Errorf("%s: a deleted file does not count as a change", l.ID)
		}
		if err := l.Unpack(dir); err == nil {
			t.Errorf("%s: Unpack overwrote an existing workspace", l.ID)
		}
	}
}
