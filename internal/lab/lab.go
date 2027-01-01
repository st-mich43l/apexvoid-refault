// Package lab loads lab definitions and unpacks them for the learner.
package lab

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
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

// Levels a lab may have, easiest first. The website groups its list by them.
var Levels = []string{"Entry", "Mid", "Senior"}

// Question stages, in the order a learner meets them.
const (
	StageEvidence   = "evidence"
	StageCause      = "cause"
	StagePrevention = "prevention"
)

// Question types.
const (
	TypeValue  = "value"
	TypeChoice = "choice"
)

// Question tests what the learner understands. The checks test the fix.
type Question struct {
	ID          string   `json:"id"`
	Stage       string   `json:"stage"`
	Prompt      string   `json:"prompt"`
	Type        string   `json:"type"`
	Probe       *Probe   `json:"probe"`
	Accept      []string `json:"accept"`
	Options     []Option `json:"options"`
	Explanation string   `json:"explanation"`
}

// Probe is a script in probes/ that reads the expected value from the running lab.
type Probe struct {
	Service string `json:"service"`
	Script  string `json:"script"`
}

type Option struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Correct  bool   `json:"correct"`
	Feedback string `json:"feedback"`
}

// Change explains one file of the reference fix.
type Change struct {
	File string `json:"file"`
	Why  string `json:"why"`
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
	// Memory is what the lab needs while it runs, in MB.
	Memory int `json:"memory"`
	// Elevated marks a lab whose containers get power over the computer. The
	// runner asks the learner before it starts one.
	Elevated bool     `json:"elevated"`
	Checks   []Check  `json:"checks"`
	Hints    []string `json:"hints"`

	Questions []Question `json:"questions"`
	Solution  []Change   `json:"solution"`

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
	case !slices.Contains(Levels, l.Level):
		return fmt.Errorf("level %q must be one of %s", l.Level, strings.Join(Levels, ", "))
	case l.Memory <= 0:
		return errors.New("say how much memory the lab needs, in MB")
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
	if err := l.validateAccess(); err != nil {
		return err
	}
	if err := l.validateQuestions(); err != nil {
		return err
	}
	return l.validateSolution()
}

// widening matches the Compose settings that give a container power over the
// computer it runs on.
var widening = regexp.MustCompile(`(?m)^\s*(privileged|cap_add|security_opt|devices|device_cgroup_rules)\s*:` +
	`|^\s*(pid|ipc|cgroup|network_mode|userns_mode)\s*:\s*["']?host\b|docker\.sock`)

// validateAccess makes sure that no lab takes such power without saying so.
func (l *Lab) validateAccess() error {
	compose, err := l.Text("workspace/compose.yaml")
	if err != nil {
		return err
	}
	switch asks := widening.MatchString(compose); {
	case asks && !l.Elevated:
		return errors.New(`compose.yaml gives a container wide permissions, so lab.json needs "elevated": true`)
	case !asks && l.Elevated:
		return errors.New(`lab.json says "elevated", but compose.yaml asks for no wide permissions`)
	}
	return nil
}

func (l *Lab) validateQuestions() error {
	stages := map[string]int{}
	ids := map[string]bool{}
	for _, q := range l.Questions {
		if !validID.MatchString(q.ID) || ids[q.ID] {
			return fmt.Errorf("question id %q must be unique and use a-z, 0-9 and hyphens", q.ID)
		}
		ids[q.ID] = true
		if q.Prompt == "" || q.Explanation == "" {
			return fmt.Errorf("question %s: prompt and explanation are required", q.ID)
		}
		switch q.Stage {
		case StageEvidence:
		case StageCause, StagePrevention:
			if q.Type != TypeChoice {
				return fmt.Errorf("question %s: a %s question must be a choice", q.ID, q.Stage)
			}
		default:
			return fmt.Errorf("question %s: stage %q is not evidence, cause or prevention", q.ID, q.Stage)
		}
		stages[q.Stage]++

		var err error
		switch q.Type {
		case TypeChoice:
			err = q.validateChoice()
		case TypeValue:
			err = l.validateValue(q)
		default:
			err = fmt.Errorf("type %q is not value or choice", q.Type)
		}
		if err != nil {
			return fmt.Errorf("question %s: %w", q.ID, err)
		}
	}
	switch {
	case stages[StageEvidence] < 2 || stages[StageEvidence] > 3:
		return fmt.Errorf("a lab needs two or three evidence questions, got %d", stages[StageEvidence])
	case stages[StageCause] != 1:
		return fmt.Errorf("a lab needs one cause question, got %d", stages[StageCause])
	case stages[StagePrevention] != 1:
		return fmt.Errorf("a lab needs one prevention question, got %d", stages[StagePrevention])
	}
	return nil
}

func (q Question) validateChoice() error {
	if q.Probe != nil || len(q.Accept) > 0 {
		return errors.New("a choice has no probe or accept list")
	}
	if len(q.Options) < 3 || len(q.Options) > 5 {
		return fmt.Errorf("a choice needs three to five options, got %d", len(q.Options))
	}
	ids := map[string]bool{}
	var right []string
	for _, o := range q.Options {
		if !validID.MatchString(o.ID) || ids[o.ID] || o.Text == "" {
			return fmt.Errorf("option %q needs a text and a unique id of a-z, 0-9 and hyphens", o.ID)
		}
		ids[o.ID] = true
		if o.Correct {
			right = append(right, o.Text)
		}
	}
	if len(right) != 1 {
		return fmt.Errorf("a choice needs exactly one correct option, got %d", len(right))
	}
	answer := strings.ToLower(strings.TrimRight(right[0], "."))
	for _, o := range q.Options {
		if o.Correct {
			continue
		}
		if o.Feedback == "" {
			return fmt.Errorf("wrong option %q needs feedback", o.ID)
		}
		if strings.Contains(strings.ToLower(o.Feedback), answer) {
			return fmt.Errorf("feedback on option %q states the correct answer", o.ID)
		}
	}
	return nil
}

func (l *Lab) validateValue(q Question) error {
	switch {
	case len(q.Options) > 0:
		return errors.New("a value question has no options")
	case (q.Probe == nil) == (len(q.Accept) == 0):
		return errors.New("a value question needs a probe or an accept list, and not both")
	}
	for _, a := range q.Accept {
		if strings.TrimSpace(a) == "" {
			return errors.New("the accept list has an empty value")
		}
	}
	if q.Probe == nil {
		return nil
	}
	if q.Probe.Service == "" || q.Probe.Script == "" {
		return errors.New("a probe needs a service and a script")
	}
	_, err := l.ProbeScript(q)
	return err
}

// validateSolution requires one reason for every file in solution/.
func (l *Lab) validateSolution() error {
	files := map[string]bool{}
	err := fs.WalkDir(l.files, "solution", func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files[strings.TrimPrefix(name, "solution/")] = true
		}
		return err
	})
	if err != nil {
		return err
	}
	for _, c := range l.Solution {
		if !files[c.File] {
			return fmt.Errorf("solution lists %q, which is not in solution/ or is listed twice", c.File)
		}
		if c.Why == "" {
			return fmt.Errorf("solution file %q needs a reason", c.File)
		}
		delete(files, c.File)
	}
	for name := range files {
		return fmt.Errorf("solution/%s is not listed under \"solution\" in lab.json", name)
	}
	return nil
}

// ProbeScript returns the script of a value question that has a probe.
func (l *Lab) ProbeScript(q Question) (string, error) {
	return l.Text(path.Join("probes", q.Probe.Script))
}

// ReferenceFile returns one file of the reference fix.
func (l *Lab) ReferenceFile(name string) (string, error) {
	return l.Text(path.Join("solution", name))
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

// Unchanged reports whether every file of the broken system is still in dir as
// shipped. Files the learner added are ignored.
func (l *Lab) Unchanged(dir string) bool {
	err := fs.WalkDir(l.files, "workspace", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		shipped, err := fs.ReadFile(l.files, name)
		if err != nil {
			return err
		}
		yours, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(name, "workspace/"))))
		if err == nil && !bytes.Equal(yours, shipped) {
			err = errors.New("changed")
		}
		return err
	})
	return err == nil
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
