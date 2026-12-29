// Package interview holds the rules of interview practice: what an interview
// asks, how its clock runs, what is shown when, and what the report says. It
// prints nothing and never calls Docker, so every interface behaves the same.
package interview

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

// Level is how experienced the candidate is. Years are a guide, not a rule.
type Level struct{ ID, Name, Who string }

var Levels = []Level{
	{"entry", "Entry", "First role, up to about two years"},
	{"mid", "Mid", "Owns services and joins on-call"},
	{"senior", "Senior", "Leads incidents"},
	{"staff", "Staff", "Sets direction across teams"},
}

// Round is one kind of interview.
type Round struct {
	ID, Name, What string
	Minutes        int
}

var Rounds = []Round{
	{"troubleshooting", "Troubleshooting", "Find and fix a live failure while you explain your thinking", 45},
	{"code-change", "Code change", "Read unfamiliar code, change it, and prove the change", 45},
	{"systems", "Systems questions", "Linux, networks, databases and containers, with follow-ups", 30},
	{"design-review", "Design review", "Redesign a system so that its outage cannot repeat", 45},
	{"incident-story", "Incident story", "Tell what happened, what you did and what you learned", 30},
}

// Skills are what the questions of a troubleshooting interview look at, one each.
var Skills = []string{"investigation", "cause", "fix", "prevention", "communication"}

// FindLevel and FindRound look one up by id.
func FindLevel(id string) (Level, bool) {
	i := slices.IndexFunc(Levels, func(l Level) bool { return strings.EqualFold(l.ID, id) })
	if i < 0 {
		return Level{}, false
	}
	return Levels[i], true
}

func FindRound(id string) (Round, bool) {
	i := slices.IndexFunc(Rounds, func(r Round) bool { return strings.EqualFold(r.ID, id) })
	if i < 0 {
		return Round{}, false
	}
	return Rounds[i], true
}

// Examples describe what a listener would see or hear at each mark.
type Examples struct {
	NotYet string `json:"notYet"`
	Good   string `json:"good"`
	Strong string `json:"strong"`
}

// Question is one thing the interviewer asks.
type Question struct {
	ID         string   `json:"id"`
	Skill      string   `json:"skill"`
	Prompt     string   `json:"prompt"`
	FollowUps  []string `json:"followUps"`
	Examples   Examples `json:"examples"`
	AlsoAccept []string `json:"alsoAccept"` // For the interviewer: other answers that are just as good.
	// NeedsReview marks a question nobody has confirmed yet. It is never asked.
	NeedsReview bool `json:"needsReview"`
}

// Set is the material for one lab at one level.
type Set struct {
	Opening   string     `json:"opening"` // Short enough to read aloud.
	Checks    []string   `json:"checks"`  // Ids of the lab checks that must pass.
	Questions []Question `json:"questions"`
}

// Usable returns the questions that may be asked.
func (s *Set) Usable() []Question {
	var list []Question
	for _, q := range s.Questions {
		if !q.NeedsReview {
			list = append(list, q)
		}
	}
	return list
}

// Story is the outline of a finished lab, for telling it afterwards.
type Story struct {
	Saw     string `json:"saw"`
	Found   string `json:"found"`
	Changed string `json:"changed"`
	Next    string `json:"next"`
}

// Content is the interview material of one lab, from its interview.json.
type Content struct {
	Troubleshooting map[string]*Set `json:"troubleshooting"` // By level.
	Story           Story           `json:"story"`
}

// Sets returns the material for a round, by level.
func (c *Content) Sets(round string) map[string]*Set {
	if c == nil || round != "troubleshooting" {
		return nil
	}
	return c.Troubleshooting
}

// Set returns the material for a round and level, or nil when there is nothing to ask.
func (c *Content) Set(round, level string) *Set {
	s := c.Sets(round)[level]
	if s == nil || len(s.Usable()) == 0 {
		return nil
	}
	return s
}

// Load reads and validates the interview material of a lab. A lab without any
// returns nil and no error.
func Load(l *lab.Lab) (*Content, error) {
	text, err := l.Text("interview.json")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var c Content
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&c); err != nil {
		return nil, fmt.Errorf("lab %s: interview.json: %w", l.ID, err)
	}
	if err := c.validate(l); err != nil {
		return nil, fmt.Errorf("lab %s: interview.json: %w", l.ID, err)
	}
	return &c, nil
}

func (c *Content) validate(l *lab.Lab) error {
	if c.Story.Saw == "" || c.Story.Found == "" || c.Story.Changed == "" || c.Story.Next == "" {
		return errors.New("the story needs saw, found, changed and next")
	}
	if len(c.Troubleshooting) == 0 {
		return errors.New("there is no material for any round")
	}
	var all []string
	for _, check := range l.Checks {
		all = append(all, check.ID)
	}
	for level, set := range c.Troubleshooting {
		if _, ok := FindLevel(level); !ok {
			return fmt.Errorf("%q is not a level", level)
		}
		if err := set.validate(level, all); err != nil {
			return fmt.Errorf("%s: %w", level, err)
		}
	}
	return nil
}

func (s *Set) validate(level string, all []string) error {
	if strings.TrimSpace(s.Opening) == "" {
		return errors.New("the opening is missing")
	}
	seen := map[string]bool{}
	for _, id := range s.Checks {
		if !slices.Contains(all, id) || seen[id] {
			return fmt.Errorf("check %q is not a check of this lab, or is listed twice", id)
		}
		seen[id] = true
	}
	// Entry may require some of the checks. Every other level requires all.
	if len(s.Checks) == 0 || (level != "entry" && len(s.Checks) != len(all)) {
		return fmt.Errorf("it requires %d of %d checks", len(s.Checks), len(all))
	}
	ids, skills := map[string]bool{}, map[string]bool{}
	for _, q := range s.Questions {
		if q.ID == "" || ids[q.ID] || q.Prompt == "" {
			return fmt.Errorf("question %q needs a unique id and a prompt", q.ID)
		}
		ids[q.ID] = true
		if !slices.Contains(Skills, q.Skill) || skills[q.Skill] {
			return fmt.Errorf("question %s: skill %q is unknown or asked twice", q.ID, q.Skill)
		}
		skills[q.Skill] = true
		if len(q.FollowUps) < 1 || len(q.FollowUps) > 3 || slices.Contains(q.FollowUps, "") {
			return fmt.Errorf("question %s: it needs one to three follow-ups", q.ID)
		}
		if q.Examples.NotYet == "" || q.Examples.Good == "" || q.Examples.Strong == "" {
			return fmt.Errorf("question %s: it needs an example for not yet, good and strong", q.ID)
		}
	}
	if len(s.Questions) != len(Skills) {
		return fmt.Errorf("it needs %d questions, one for each skill, and has %d", len(Skills), len(s.Questions))
	}
	return nil
}
