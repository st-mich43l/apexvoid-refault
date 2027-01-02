//go:build unix

package drill

// What the test programs of the two languages really print, for the ways a
// learner's tests can end. Set REFAULT_DOCKER_TEST=1.

import (
	"context"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"

	refault "github.com/st-mich43l/apexvoid-refault"
)

func TestRealDockerTestingDrills(t *testing.T) {
	if os.Getenv("REFAULT_DOCKER_TEST") == "" {
		t.Skip("set REFAULT_DOCKER_TEST=1 to run drills on real Docker")
	}
	defer syscall.Umask(syscall.Umask(0o077))
	list, err := LoadAll(refault.Drills, roleIDs)
	if err != nil {
		t.Fatal(err)
	}
	r := &Runner{Drills: list, Home: t.TempDir()}

	// check marks the starting tests of a drill with more added to them.
	check := func(t *testing.T, id, file, add string) Result {
		t.Helper()
		d, err := r.Find(id)
		if err != nil {
			t.Fatal(err)
		}
		if err := Prepare(context.Background(), d, io.Discard, func() { t.Log("building the image") }); err != nil {
			t.Fatal(err)
		}
		start, err := d.folder("start")
		if err != nil {
			t.Fatal(err)
		}
		text := string(start[file]) + add
		if d.Language == "go" && strings.Contains(add, "log.") {
			text = strings.Replace(text, `"errors"`, "\"errors\"\n\t\"log\"", 1)
		}
		start[file] = []byte(text)
		result, err := r.markTests(context.Background(), d, start)
		if err != nil {
			t.Fatal(err)
		}
		noBoxes(t)
		return result
	}
	rejected := func(t *testing.T, result Result, own bool, want string) {
		t.Helper()
		got := result.Testing
		if result.Build != "" {
			if got.Own != own || !strings.Contains(result.Build, want) {
				t.Errorf("own %v:\n%s", got.Own, result.Build)
			}
			return
		}
		if len(got.Rejected) == 0 || got.Own != own || !strings.Contains(got.Rejected[0].Message, want) {
			t.Errorf("want %q, own %v: %+v", want, own, got)
		}
	}
	// found requires that the tests were marked and found this many faults, and
	// that the note beside one of the missed ones says why.
	found := func(t *testing.T, result Result, caught int, note string) {
		t.Helper()
		got := result.Testing
		if result.Build != "" || got.Broken == nil || got.Caught() != caught {
			t.Fatalf("want %d found: %+v %s", caught, got, result.Build)
		}
		var notes []string
		for _, b := range got.Broken {
			notes = append(notes, b.Note)
		}
		if !strings.Contains(strings.Join(notes, "|"), note) {
			t.Errorf("no note with %q in %q", note, notes)
		}
	}

	t.Run("python", func(t *testing.T) {
		const id, file = "untested-backup-cleanup", "test_retention.py"
		// Broken only where the last copy may go: everything else stays as it was.
		const onAFault = "\n\ndef test_extra():\n    if run(aged(\"older\", days=500), aged(\"old\", days=400)).deleted != [\"older\"]:\n        "
		t.Run("a private helper", func(t *testing.T) {
			rejected(t, check(t, id, file, "\n\nimport retention\n\ndef test_extra():\n    assert retention._day(aged(\"a\", days=3))\n"), false, "no attribute '_day'")
		})
		t.Run("a wrong expectation", func(t *testing.T) {
			rejected(t, check(t, id, file, "\n\ndef test_extra():\n    assert run(aged(\"a\", hours=1)).deleted == [\"a\"]\n"), true, "at test_retention.py:")
		})
		t.Run("a skip is no finding", func(t *testing.T) {
			found(t, check(t, id, file, "\n\nimport pytest"+onAFault+"pytest.skip(\"odd\")\n"), 0, "")
		})
		t.Run("ending the process is no finding", func(t *testing.T) {
			found(t, check(t, id, file, "\n\nimport os"+onAFault+"os._exit(3)\n"), 0, "could not run to the end")
		})
		t.Run("a test that hangs is no finding", func(t *testing.T) {
			found(t, check(t, id, file, onAFault+"while True:\n            pass\n"), 0, "did not finish")
		})
		t.Run("no tests", func(t *testing.T) {
			d, _ := r.Find(id)
			result, err := r.markTests(context.Background(), d, map[string][]byte{file: []byte("# none\n")})
			if err != nil || !strings.Contains(result.Testing.None, "found no test") {
				t.Fatalf("%+v %v", result.Testing, err)
			}
		})
	})

	t.Run("go", func(t *testing.T) {
		const id, file = "untested-version-picker", "release_test.go"
		const onAFault = "\nfunc TestExtra(t *testing.T) {\n\t_, err := Newest(context.Background(), fake{}, Options{})\n\tif !errors.Is(err, ErrNoVersion) {\n\t\t"
		t.Run("a private helper", func(t *testing.T) {
			rejected(t, check(t, id, file, "\nfunc TestExtra(t *testing.T) {\n\tif number(\"7\") != 7 {\n\t\tt.Fatal(\"no\")\n\t}\n}\n"), false, "undefined: number")
		})
		t.Run("a race in a test", func(t *testing.T) {
			rejected(t, check(t, id, file, "\nfunc TestExtra(t *testing.T) {\n\tn, done := 0, make(chan bool)\n\tgo func() { n++; done <- true }()\n\tn++\n\t<-done\n}\n"), true, "release_test.go:")
		})
		t.Run("a panic in a test is a finding", func(t *testing.T) {
			found(t, check(t, id, file, onAFault+"panic(\"odd\")\n\t}\n}\n"), 1, "")
		})
		t.Run("ending the process is no finding", func(t *testing.T) {
			found(t, check(t, id, file, onAFault+"log.Fatal(\"odd\")\n\t}\n}\n"), 0, "could not run to the end")
		})
		t.Run("a test that hangs is no finding", func(t *testing.T) {
			found(t, check(t, id, file, onAFault+"for {\n\t\t}\n\t}\n}\n"), 0, "did not finish")
		})
	})
}
