package drill

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/docker"
)

const pickerID = "untested-version-picker"

func picker(t *testing.T) *Drill {
	t.Helper()
	for _, d := range drills(t) {
		if d.ID == pickerID {
			return d
		}
	}
	t.Fatal("no " + pickerID)
	return nil
}

// A test run as a box prints it, with the given tests in the given states.
func testRun(states ...string) docker.Ran {
	out, exit := []string{"@refault build", "@refault test"}, 0
	for i := 0; i < len(states); i += 2 {
		name, state := states[i], states[i+1]
		lines, code := []string{"--- " + strings.ToUpper(state) + ": " + name}, "0"
		switch state {
		case "fail":
			lines, code = []string{"    release_test.go:9: got 1, want 2", "--- FAIL: " + name}, "1"
		case "crash":
			lines, code = []string{"log: stop"}, "1"
		case "hang":
			lines, code = []string{"panic: test timed out after 5s"}, "2"
		}
		if code != "0" {
			exit = 1
		}
		out = append(out, "@refault case "+name)
		out = append(out, lines...)
		out = append(out, "@refault end "+name+" "+code)
	}
	return ran(exit, append(out, "@refault done")...)
}

// marked checks the picker with a box that answers by the version it is shown.
// answer is told the version's name, "" for the learner's own copy, and how
// often that version has run before.
func marked(t *testing.T, learner map[string]string, answer func(version string, run int) docker.Ran) (Result, []string) {
	t.Helper()
	d := picker(t)
	versions := []string{"", "correct/sorting"}
	for _, b := range d.Broken {
		versions = append(versions, "broken/"+b.Name)
	}
	var seen []string
	r := &Runner{Drills: []*Drill{d}, Home: t.TempDir()}
	r.box = func(_ context.Context, b docker.Box) (docker.Ran, error) {
		code, err := os.ReadFile(filepath.Join(b.Dir, "release.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range versions {
			program, err := d.program(v)
			if err != nil {
				t.Fatal(err)
			}
			if string(program["release.go"]) == string(code) {
				run := 0
				for _, old := range seen {
					if old == v {
						run++
					}
				}
				seen = append(seen, v)
				if b.Time <= 0 || b.Time > docker.BoxTime {
					t.Errorf("the time left is %v", b.Time)
				}
				return answer(v, run), nil
			}
		}
		t.Fatalf("an unknown program was run:\n%s", code)
		return docker.Ran{}, nil
	}
	files := map[string][]byte{}
	for name, content := range learner {
		files[name] = []byte(content)
	}
	result, err := r.markTests(context.Background(), d, files)
	if err != nil {
		t.Fatal(err)
	}
	return result, seen
}

var oneTest = map[string]string{"release_test.go": "package release\n"}

func TestMarkingTests(t *testing.T) {
	correct := func(v string) bool { return !strings.HasPrefix(v, "broken/") }
	pass := testRun("TestA", "pass", "TestB", "pass")

	t.Run("every broken version is found by a test that fails", func(t *testing.T) {
		result, seen := marked(t, oneTest, func(v string, _ int) docker.Ran {
			if correct(v) {
				return pass
			}
			return testRun("TestA", "pass", "TestB", "fail")
		})
		got := result.Testing
		if !result.Passed || got.Caught() != 7 || got.Tests != 2 || !slices.Equal(got.Broken[0].By, []string{"TestB"}) {
			t.Fatalf("%+v %+v", result, got)
		}
		// Three times on the learner's copy, then once on each other version.
		if len(seen) != 11 || !slices.Equal(seen[:4], []string{"", "", "", "correct/sorting"}) {
			t.Errorf("ran %q", seen)
		}
	})

	t.Run("only a reported failure finds a fault", func(t *testing.T) {
		result, _ := marked(t, oneTest, func(v string, _ int) docker.Ran {
			switch v {
			case "broken/numbers-as-text":
				return testRun("TestA", "pass", "TestB", "hang")
			case "broken/candidate-beats-release":
				return testRun("TestA", "crash", "TestB", "pass")
			case "broken/candidates-always":
				return ran(3, "@refault build", "# drill", "./release.go:1: x")
			case "broken/candidates-as-text":
				return testRun("TestA", "skip", "TestB", "pass")
			case "broken/loose-tags":
				return docker.Ran{Stopped: docker.StoppedByOutput, Output: pass.Output}
			case "broken/nothing-is-no-error": // A failure beside a hang counts.
				return testRun("TestA", "fail", "TestB", "hang")
			}
			return pass
		})
		notes := map[string]string{}
		for _, b := range result.Testing.Broken {
			notes[b.Name] = b.Note
		}
		if result.Passed || result.Testing.Caught() != 1 || !result.Testing.Broken[5].Caught {
			t.Fatalf("%+v", result.Testing.Broken)
		}
		for name, want := range map[string]string{
			"numbers-as-text": "did not finish", "candidate-beats-release": "could not run to the end",
			"candidates-always": "could not run to the end", "loose-tags": "printed too much", "candidates-as-text": "",
		} {
			if want == "" && notes[name] != "" || !strings.Contains(notes[name], want) {
				t.Errorf("%s: note %q", name, notes[name])
			}
		}
	})

	t.Run("a test that fails a correct version", func(t *testing.T) {
		for _, version := range []string{"", "correct/sorting"} {
			result, seen := marked(t, oneTest, func(v string, _ int) docker.Ran {
				if v == version {
					return testRun("TestA", "pass", "TestB", "fail")
				}
				return pass
			})
			got := result.Testing
			if result.Passed || len(got.Rejected) != 1 || got.Rejected[0].ID != "TestB" || got.Own != (version == "") || got.Broken != nil {
				t.Fatalf("%q: %+v", version, got)
			}
			if !strings.Contains(got.Rejected[0].Message, "release_test.go:9: got 1, want 2") {
				t.Errorf("the message must say where: %q", got.Rejected[0].Message)
			}
			if slices.ContainsFunc(seen, func(v string) bool { return !correct(v) }) {
				t.Errorf("a broken version ran: %q", seen)
			}
		}
	})

	t.Run("a test that hangs is not run again", func(t *testing.T) {
		result, seen := marked(t, oneTest, func(string, int) docker.Ran { return testRun("TestA", "hang") })
		if len(seen) != 1 || len(result.Testing.Rejected) != 1 {
			t.Fatalf("%q %+v", seen, result.Testing)
		}
	})

	t.Run("a test that changes its mind", func(t *testing.T) {
		result, seen := marked(t, oneTest, func(_ string, run int) docker.Ran {
			if run == 1 {
				return testRun("TestA", "pass", "TestB", "fail")
			}
			return pass
		})
		if result.Passed || !slices.Equal(result.Testing.Unstable, []string{"TestB"}) || len(seen) != steadyRuns {
			t.Fatalf("%+v %q", result.Testing, seen)
		}
	})

	t.Run("nothing to mark", func(t *testing.T) {
		result, seen := marked(t, map[string]string{"release.go": "x"}, nil)
		if result.Passed || result.Testing.None == "" || len(seen) != 0 {
			t.Fatalf("%+v", result.Testing)
		}
		for want, output := range map[string]docker.Ran{
			"skipped":                testRun("TestA", "skip"),
			"found no test":          testRun(),
			"ended the test program": ran(3, "@refault build", "@refault test", "@refault crashed"),
		} {
			result, seen := marked(t, oneTest, func(string, int) docker.Ran { return output })
			if result.Passed || !strings.Contains(result.Testing.None, want) || result.Testing.Broken != nil {
				t.Errorf("%s: %+v after %q", want, result.Testing, seen)
			}
		}
	})

	t.Run("the program is the drill's", func(t *testing.T) {
		learner := map[string]string{"release.go": "package release // mine\n", "release_test.go": "package release\n", "helper.go": "package release\n"}
		result, _ := marked(t, learner, func(string, int) docker.Ran { return pass })
		if !slices.Equal(result.Testing.Changed, []string{"release.go"}) {
			t.Errorf("%+v", result.Testing)
		}
	})

	t.Run("the time limit is for the whole check", func(t *testing.T) {
		result, seen := marked(t, oneTest, func(v string, _ int) docker.Ran {
			if correct(v) {
				return pass
			}
			return docker.Ran{Stopped: docker.StoppedByTime, Output: pass.Output}
		})
		if result.Passed || result.Stopped != docker.StoppedByTime || len(seen) != 5 {
			t.Fatalf("%+v %q", result, seen)
		}
	})
}

func TestTestingDrillsLoadStrictly(t *testing.T) {
	load := func(change func(files fstest.MapFS, dir string)) error {
		files, dir := fstest.MapFS{}, "drills/"+pickerID+"/"
		err := fs.WalkDir(refault.Drills, "drills/"+pickerID, func(p string, e fs.DirEntry, err error) error {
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
		change(files, dir)
		_, err = LoadAll(files, roleIDs)
		return err
	}
	set := func(name, old, new string) func(fstest.MapFS, string) {
		return func(files fstest.MapFS, dir string) {
			text := string(files[dir+name].Data)
			if !strings.Contains(text, old) {
				t.Fatalf("%s has no %q", name, old)
			}
			files[dir+name] = &fstest.MapFile{Data: []byte(strings.Replace(text, old, new, 1))}
		}
	}
	drop := func(prefix string) func(fstest.MapFS, string) {
		return func(files fstest.MapFS, dir string) {
			for name := range files {
				if strings.HasPrefix(name, dir+prefix) {
					delete(files, name)
				}
			}
		}
	}
	if err := load(func(fstest.MapFS, string) {}); err != nil {
		t.Fatal(err)
	}
	for want, change := range map[string]func(fstest.MapFS, string){
		"second correct version":   drop("_files/correct/"),
		"_files/weak":              drop("_files/weak/"),
		"_files/second":            drop("_files/second/"),
		"_files/broken/loose-tags": drop("_files/broken/loose-tags/"),
		"no \"cases\"":             set("drill.json", `"edit"`, `"cases": [{"id": "x", "title": "x"}], "edit"`),
		"must be a test file":      set("drill.json", `"edit": [`, `"edit": ["release.go", `),
		"no test \"TestNone\"":     set("drill.json", `"TestNoVersionIsAnError"`, `"TestNone"`),
		"its area":                 set("drill.json", `"when candidates may be chosen"`, `""`),
		"same as the program": func(files fstest.MapFS, dir string) {
			files[dir+"_files/broken/loose-tags/release.go"] = files[dir+"_files/start/release.go"]
		},
		"is not a test file": func(files fstest.MapFS, dir string) {
			files[dir+"_files/weak/extra.go"] = &fstest.MapFile{Data: []byte("package release\n")}
		},
	} {
		if err := load(change); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}
