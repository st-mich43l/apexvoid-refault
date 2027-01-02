package drill

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	refault "github.com/st-mich43l/apexvoid-refault"
)

const ordersID = "orders-lost-with-a-data-centre"

// Designs are worked out here, so this proves them on every system.
func TestTheDesignsAreProved(t *testing.T) {
	proved := 0
	for _, d := range drills(t) {
		if d.Kind != KindArchitecture {
			continue
		}
		proved++
		if err := (&Runner{Home: t.TempDir()}).Verify(context.Background(), d, func(string) {}); err != nil {
			t.Errorf("%s: %v", d.ID, err)
		}
	}
	if proved == 0 {
		t.Fatal("no architecture drill")
	}
}

func TestChangingADesign(t *testing.T) {
	r := &Runner{Drills: drills(t), Home: t.TempDir()}
	d, err := r.Find(ordersID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Change(d, "spread-service", "x"); !errors.Is(err, ErrNotStarted) {
		t.Fatal(err)
	}
	if err := r.Start(d); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(r.Workspace(d.ID), "TASK.md")); err != nil {
		t.Fatal(err)
	}
	refused := func(id, because string, want error) {
		t.Helper()
		if _, err := r.Change(d, id, because); !errors.Is(err, want) {
			t.Errorf("%s: %v", id, err)
		}
	}
	refused("nothing", "x", ErrUnknownChange)
	refused("spread-service", " \n\x1b[2J ", ErrNoReason)
	var needs *NeedsError
	if _, err := r.Change(d, "third-database-copy", "x"); !errors.As(err, &needs) || !slices.Equal(needs.Needs, []string{"database-copy"}) {
		t.Errorf("%v", err)
	}
	for _, id := range []string{"database-copy", "third-database-copy", "spread-service"} {
		if _, err := r.Change(d, id, "costs\x1b[31m more\nto run"); err != nil {
			t.Fatal(err)
		}
	}
	refused("spread-service", "x", ErrChosen)
	made, err := r.Choices(d.ID)
	if err != nil || len(made) != 3 || made[0].Because != "costs more to run" {
		t.Fatalf("%+v %v", made, err)
	}
	gone, err := r.Undo(d, "database-copy")
	if err != nil || !slices.Equal(gone, []string{"database-copy", "third-database-copy"}) {
		t.Fatalf("%v %v", gone, err)
	}
	if _, err := r.Undo(d, "database-copy"); !errors.Is(err, ErrNotChosen) {
		t.Fatal(err)
	}

	// A design that does not pass, then one that does.
	result, progress, err := r.Check(context.Background(), d)
	if err != nil || result.Passed || progress.PassedAt != nil || result.Design.Spent != 1 || len(result.Design.Scenarios) != 4 {
		t.Fatalf("%+v %v", result, err)
	}
	for _, id := range d.Answer.Reference {
		if _, err := r.Change(d, id, "x"); err != nil && !errors.Is(err, ErrChosen) {
			t.Fatal(err)
		}
	}
	result, progress, err = r.Check(context.Background(), d)
	if err != nil || !result.Passed || progress.Outcome != "solved" {
		t.Fatalf("%+v %+v %v", result, progress, err)
	}
	// Scenarios that all pass are not enough when the design costs too much.
	for _, id := range []string{"more-copies", "cache"} {
		if _, err := r.Change(d, id, "x"); err != nil {
			t.Fatal(err)
		}
	}
	if result, _, _ = r.Check(context.Background(), d); result.Passed || result.Design.Spent <= result.Design.Budget {
		t.Fatalf("%+v", result.Design)
	}
	if err := r.Reset(d); err != nil {
		t.Fatal(err)
	}
	if made, err := r.Choices(d.ID); err != nil || len(made) != 0 {
		t.Fatalf("%+v %v", made, err)
	}
}

func TestDesignsLoadStrictly(t *testing.T) {
	load := func(name, old, new string) error {
		files, dir := fstest.MapFS{}, "drills/"+ordersID
		err := fs.WalkDir(refault.Drills, dir, func(p string, e fs.DirEntry, err error) error {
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
		if name != "" {
			text := string(files[dir+"/"+name].Data)
			if !strings.Contains(text, old) {
				t.Fatalf("%s has no %q", name, old)
			}
			files[dir+"/"+name] = &fstest.MapFile{Data: []byte(strings.Replace(text, old, new, 1))}
		}
		_, err = LoadAll(files, roleIDs)
		return err
	}
	if err := load("", "", ""); err != nil {
		t.Fatal(err)
	}
	for want, c := range map[string][3]string{
		"has no language":          {"drill.json", `"level"`, `"language": "go", "level"`},
		`unknown field "score"`:    {"design.json", `"budget"`, `"score": 1, "budget"`},
		"names a component":        {"design.json", `"to": "shop"`, `"to": "nothing"`},
		"unknown or listed twice":  {"solution.json", `"second-balancer"`, `"nothing"`},
		"needs database-copy":      {"solution.json", `"database-copy",`, ``},
		`no scenario "zone-z"`:     {"solution.json", `"zone-a"`, `"zone-z"`},
		"reference, why, a second": {"solution.json", `"why": "Nothing`, `"why": "", "reference": [], "second": ["x"], "x": "`},
	} {
		err := load(c[0], c[1], c[2])
		if err == nil || want != "reference, why, a second" && !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}
