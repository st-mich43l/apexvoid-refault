// Package lab loads lab definitions and unpacks them for the learner.
package lab

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
)

type Check struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Service string `json:"service"`
	Script  string `json:"script"`
}

type Source struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Lab struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Track   string   `json:"track"`
	Level   string   `json:"level"`
	Minutes int      `json:"minutes"`
	Skills  []string `json:"skills"`
	Source  Source   `json:"source"`
	Shell   string   `json:"shell"`
	Checks  []Check  `json:"checks"`
	Hints   []string `json:"hints"`

	files fs.FS
}

var validID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// LoadAll reads every lab under labs/ in name order.
func LoadAll(root fs.FS) ([]*Lab, error) {
	entries, err := fs.ReadDir(root, "labs")
	if err != nil {
		return nil, err
	}
	var labs []*Lab
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		l, err := load(root, e.Name())
		if err != nil {
			return nil, fmt.Errorf("lab %s: %w", e.Name(), err)
		}
		labs = append(labs, l)
	}
	return labs, nil
}

func load(root fs.FS, dir string) (*Lab, error) {
	files, err := fs.Sub(root, path.Join("labs", dir))
	if err != nil {
		return nil, err
	}
	raw, err := fs.ReadFile(files, "lab.json")
	if err != nil {
		return nil, err
	}
	l := &Lab{files: files}
	if err := json.Unmarshal(raw, l); err != nil {
		return nil, fmt.Errorf("lab.json: %w", err)
	}
	return l, l.validate(dir)
}

func (l *Lab) validate(dir string) error {
	switch {
	case l.ID != dir || !validID.MatchString(l.ID):
		return fmt.Errorf("id %q must match the folder name and use a-z, 0-9 and hyphens", l.ID)
	case l.Title == "" || l.Summary == "" || l.Track == "" || l.Shell == "":
		return errors.New("title, summary, track and shell are required")
	case len(l.Checks) == 0 || len(l.Hints) == 0:
		return errors.New("at least one check and one hint are required")
	}
	for _, name := range []string{"BRIEF.md", "POSTMORTEM.md", "workspace/compose.yaml", "solution"} {
		if _, err := fs.Stat(l.files, name); err != nil {
			return err
		}
	}
	for _, c := range l.Checks {
		if c.ID == "" || c.Title == "" || c.Service == "" {
			return errors.New("every check needs an id, title and service")
		}
		if _, err := l.CheckScript(c); err != nil {
			return err
		}
	}
	return nil
}

func (l *Lab) CheckScript(c Check) (string, error) { return l.Text(path.Join("checks", c.Script)) }

// Text returns a text file from the lab folder.
func (l *Lab) Text(name string) (string, error) {
	b, err := fs.ReadFile(l.files, name)
	return string(b), err
}

// Unpack writes the broken system to dir, which must not exist yet.
func (l *Lab) Unpack(dir string) error {
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("%s already exists", dir)
	}
	return l.copyTree("workspace", dir)
}

// ApplySolution copies the reference fix over the workspace in dir.
func (l *Lab) ApplySolution(dir string) error { return l.copyTree("solution", dir) }

func (l *Lab) copyTree(from, to string) error {
	return fs.WalkDir(l.files, from, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(filepath.FromSlash(from), filepath.FromSlash(name))
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := fs.ReadFile(l.files, name)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
}
