// Package drill holds the drills: short exercises about one skill. Code and
// tests are marked by running tests in a container on the learner's own
// computer, and a design by working out scenarios on a model of it. The package
// loads and checks drills, keeps their files and progress, and marks them. It
// prints nothing.
//
// A drill is a folder drills/<id>/ with drill.json and TASK.md, and then either
// _files/ or design.json and solution.json. The underscore keeps the Go tools of
// this module away from the drill's own code.
package drill

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/st-mich43l/apexvoid-refault/internal/drill/model"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

// KindCode is a program to write or repair.
const KindCode = "code"

// Kinds are the kinds of drill there are.
var Kinds = []string{KindCode, KindTesting, KindArchitecture}

type Language struct {
	ID, Name  string
	extension string
	isTest    func(name string) bool
	test      *regexp.Regexp // A test function, capturing its name.
}

var languages = map[string]Language{
	"go": {
		ID: "go", Name: "Go", extension: ".go",
		isTest: func(name string) bool { return strings.HasSuffix(name, "_test.go") },
		test:   regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]*)\(t \*testing\.T\)`),
	},
	"python": {
		ID: "python", Name: "Python", extension: ".py",
		isTest: func(name string) bool {
			return strings.HasPrefix(name, "test_") || strings.HasSuffix(name, "_test.py") || name == "conftest.py"
		},
		test: regexp.MustCompile(`(?m)^def (test_[A-Za-z0-9_]*)\(`),
	},
}

// Case is one test of a drill. The learner sees and can run the example tests.
// The others run only in a check.
type Case struct {
	ID      string `json:"id"` // The name of the test function.
	Title   string `json:"title"`
	Example bool   `json:"example,omitempty"`
}

// Wrong is a solution that looks right and is not. verify-drill proves that the
// named cases refuse it.
type Wrong struct {
	Name  string   `json:"name"` // The folder in _files/wrong.
	Why   string   `json:"why"`
	Fails []string `json:"fails"`
}

type Drill struct {
	ID       string       `json:"id"`
	Kind     string       `json:"kind"`
	Language string       `json:"language"`
	Title    string       `json:"title"`
	Summary  string       `json:"summary"`
	Level    string       `json:"level"`
	Minutes  int          `json:"minutes"`
	Roles    []string     `json:"roles"`
	Edit     []string     `json:"edit"` // The files the learner changes.
	Cases    []Case       `json:"cases"`
	Hints    []string     `json:"hints"`
	Solution []lab.Change `json:"solution"`
	Wrong    []Wrong      `json:"wrong,omitempty"`  // Code drills.
	Broken   []Broken     `json:"broken,omitempty"` // Testing drills.

	// Of an architecture drill, from design.json and solution.json.
	Design *model.Design `json:"-"`
	Answer *Answer       `json:"-"`

	files fs.FS
}

var validID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// LoadAll reads every drill under drills/ in name order. roles are the role
// paths a drill may name.
func LoadAll(root fs.FS, roles []string) ([]*Drill, error) {
	entries, err := fs.ReadDir(root, "drills")
	if err != nil {
		return nil, err
	}
	var drills []*Drill
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		d, err := load(root, e.Name(), roles)
		if err != nil {
			return nil, fmt.Errorf("drill %s: %w", e.Name(), err)
		}
		drills = append(drills, d)
	}
	return drills, nil
}

func load(root fs.FS, dir string, roles []string) (*Drill, error) {
	files, err := fs.Sub(root, path.Join("drills", dir))
	if err != nil {
		return nil, err
	}
	raw, err := fs.ReadFile(files, "drill.json")
	if err != nil {
		return nil, err
	}
	d := &Drill{files: files}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(d); err != nil {
		return nil, fmt.Errorf("drill.json: %w", err)
	}
	return d, d.validate(dir, roles)
}

func (d *Drill) validate(dir string, roles []string) error {
	switch {
	case d.ID != dir || !validID.MatchString(d.ID):
		return fmt.Errorf("id %q must match the folder name and use a-z, 0-9 and hyphens", d.ID)
	case !slices.Contains(Kinds, d.Kind):
		return fmt.Errorf("kind %q must be one of %s", d.Kind, strings.Join(Kinds, ", "))
	case d.Title == "" || d.Summary == "":
		return errors.New("title and summary are required")
	case !slices.Contains(lab.Levels, d.Level):
		return fmt.Errorf("level %q must be one of %s", d.Level, strings.Join(lab.Levels, ", "))
	case d.Minutes < 15 || d.Minutes > 40:
		return fmt.Errorf("a drill takes 15 to 40 minutes, not %d", d.Minutes)
	case len(d.Hints) == 0:
		return errors.New("at least one hint is required")
	}
	for i, role := range d.Roles {
		if !slices.Contains(roles, role) || slices.Contains(d.Roles[:i], role) {
			return fmt.Errorf("role %q is unknown or listed twice", role)
		}
	}
	if _, err := fs.Stat(d.files, "TASK.md"); err != nil {
		return err
	}
	if d.Kind == KindArchitecture {
		return d.validateArchitecture()
	}
	language, known := languages[d.Language]
	switch {
	case !known:
		return fmt.Errorf("language %q must be go or python", d.Language)
	case len(d.Edit) == 0:
		return errors.New("name the files the learner changes")
	}
	start, err := d.folder("start")
	if err != nil {
		return err
	}
	if d.Kind == KindTesting {
		return d.validateTesting(language, start)
	}
	return d.validateCode(language, start)
}

func (d *Drill) validateCode(language Language, start map[string][]byte) error {
	switch {
	case len(d.Broken) > 0:
		return errors.New("a code drill has no \"broken\" versions")
	case len(d.Wrong) == 0:
		return errors.New("name at least one wrong solution that looks right")
	}
	checks, err := d.folder("checks")
	if err != nil {
		return err
	}
	for name := range checks {
		if !language.isTest(path.Base(name)) {
			return fmt.Errorf("checks/%s is not a test file", name)
		}
	}
	for _, name := range d.Edit {
		if _, ok := start[name]; !ok || language.isTest(path.Base(name)) {
			return fmt.Errorf("edit: %q must be a file of start/ that is not a test", name)
		}
	}
	if err := d.validateCases(language, start, checks); err != nil {
		return err
	}
	if err := d.validateSolution(); err != nil {
		return err
	}
	if _, err := d.overlay("second"); err != nil {
		return err
	}
	for _, w := range d.Wrong {
		if !validID.MatchString(w.Name) || w.Why == "" || len(w.Fails) == 0 {
			return fmt.Errorf("wrong solution %q needs a name, why and the cases it fails", w.Name)
		}
		if _, err := d.overlay("wrong/" + w.Name); err != nil {
			return err
		}
		for _, id := range w.Fails {
			if !slices.ContainsFunc(d.Cases, func(c Case) bool { return c.ID == id && !c.Example }) {
				return fmt.Errorf("wrong solution %s: %q is not a case that only a check runs", w.Name, id)
			}
		}
	}
	return nil
}

// validateCases holds the listed cases and the test functions to each other, so
// that no test is left out of the result and no case waits for a test.
func (d *Drill) validateCases(language Language, start, checks map[string][]byte) error {
	defined := map[string]bool{} // The value says whether it is an example.
	for example, files := range map[bool]map[string][]byte{true: start, false: checks} {
		for name, content := range files {
			if !language.isTest(path.Base(name)) {
				continue
			}
			for _, m := range language.test.FindAllSubmatch(content, -1) {
				if _, ok := defined[string(m[1])]; ok {
					return fmt.Errorf("the test %s is defined twice", m[1])
				}
				defined[string(m[1])] = example
			}
		}
	}
	examples := 0
	seen := map[string]bool{}
	for _, c := range d.Cases {
		example, ok := defined[c.ID]
		switch {
		case seen[c.ID] || c.Title == "":
			return fmt.Errorf("case %q needs a title and may be listed once", c.ID)
		case !ok:
			return fmt.Errorf("case %q has no test function", c.ID)
		case example != c.Example:
			return fmt.Errorf("case %q: an example is a test in start/, and no other case is", c.ID)
		}
		seen[c.ID] = true
		if example {
			examples++
		}
	}
	for name := range defined {
		if !seen[name] {
			return fmt.Errorf("the test %s is not listed under \"cases\"", name)
		}
	}
	if examples == 0 || examples == len(d.Cases) {
		return errors.New("a drill needs example cases and cases that only a check runs")
	}
	return nil
}

// validateSolution requires one reason for every file of the reference.
func (d *Drill) validateSolution() error {
	files, err := d.overlay("solution")
	if err != nil {
		return err
	}
	for _, c := range d.Solution {
		if _, ok := files[c.File]; !ok || c.Why == "" || !slices.Contains(d.Edit, c.File) {
			return fmt.Errorf("solution: %q needs a reason, and to be in solution/ and in \"edit\"", c.File)
		}
		delete(files, c.File)
	}
	for name := range files {
		return fmt.Errorf("solution/%s is not listed once under \"solution\"", name)
	}
	return nil
}

// folder reads the files of _files/<name>, by their paths in it.
func (d *Drill) folder(name string) (map[string][]byte, error) {
	files := map[string][]byte{}
	base := path.Join("_files", name)
	err := fs.WalkDir(d.files, base, func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		b, err := fs.ReadFile(d.files, p)
		files[strings.TrimPrefix(p, base+"/")] = b
		return err
	})
	if err == nil && len(files) == 0 {
		err = fmt.Errorf("_files/%s is empty", name)
	}
	return files, err
}

// overlay reads the files of a folder that replace those of start/: a program,
// except that what a learner of a testing drill writes is tests.
func (d *Drill) overlay(name string) (map[string][]byte, error) {
	files, err := d.folder(name)
	if err != nil {
		return nil, err
	}
	language := languages[d.Language]
	tests := d.Kind == KindTesting && !strings.HasPrefix(name, "correct/") && !strings.HasPrefix(name, "broken/")
	for file := range files {
		switch {
		case path.Ext(file) != language.extension || !tests && language.isTest(path.Base(file)):
			return nil, fmt.Errorf("_files/%s/%s is not a source file of the program", name, file)
		case tests && !language.isTest(path.Base(file)):
			return nil, fmt.Errorf("_files/%s/%s is not a test file", name, file)
		}
	}
	return files, nil
}

// LanguageName is the language as it is written.
func (d *Drill) LanguageName() string { return languages[d.Language].Name }

// Task is the description of what the program must do.
func (d *Drill) Task() (string, error) {
	b, err := fs.ReadFile(d.files, "TASK.md")
	return string(b), err
}

// Reference returns one file of the reference solution.
func (d *Drill) Reference(name string) (string, error) {
	b, err := fs.ReadFile(d.files, path.Join("_files", "solution", name))
	return string(b), err
}
