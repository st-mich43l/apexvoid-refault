package interview

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// Source is the documentation that supports the answer to a question.
type Source struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// atLeast is how many systems questions each level has to offer.
const atLeast = 8

// ErrNoFinishedLab says that there is nothing to tell a story about yet.
var ErrNoFinishedLab = errors.New("an incident story is about a lab you have finished, and there is none yet")

// Shared is the material of the rounds that do not belong to one lab, by round
// and level.
type Shared map[string]map[string]*Set

var sharedFiles = map[string]string{
	"systems":        "interviews/systems.json",
	"incident-story": "interviews/incident-story.json",
}

// LoadShared reads and validates the material in interviews/.
func LoadShared(files fs.FS) (Shared, error) {
	all := Shared{}
	for id, name := range sharedFiles {
		text, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		var sets map[string]*Set
		decoder := json.NewDecoder(strings.NewReader(string(text)))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&sets); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		round, _ := FindRound(id)
		seen := map[string]bool{}
		for level, set := range sets {
			if !slices.Contains(round.Levels, level) {
				return nil, fmt.Errorf("%s: %q is not a level of this round", name, level)
			}
			if err := set.validate(round, level, nil); err != nil {
				return nil, fmt.Errorf("%s, %s: %w", name, level, err)
			}
			if id != "systems" {
				continue
			}
			if len(set.Questions) < atLeast {
				return nil, fmt.Errorf("%s, %s: it has %d questions and needs %d", name, level, len(set.Questions), atLeast)
			}
			for _, q := range set.Questions {
				if seen[q.ID] {
					return nil, fmt.Errorf("%s: question %q is there twice", name, q.ID)
				}
				seen[q.ID] = true
				if q.Source == nil || q.Source.Name == "" || !strings.HasPrefix(q.Source.URL, "https://") {
					return nil, fmt.Errorf("%s: question %q needs a source with a name and an https link", name, q.ID)
				}
			}
		}
		all[id] = sets
	}
	return all, nil
}

// Draw makes one sitting of systems questions: one for each area, preferring
// those not asked before.
func Draw(set *Set, asked []string, pick func(n int) int) *Set {
	round, _ := FindRound("systems")
	drawn := &Set{Opening: set.Opening}
	for _, area := range round.Skills {
		var all, fresh []Question
		for _, q := range set.Usable() {
			if q.Skill != area {
				continue
			}
			all = append(all, q)
			if !slices.Contains(asked, q.ID) {
				fresh = append(fresh, q)
			}
		}
		if len(fresh) > 0 {
			all = fresh
		}
		if len(all) > 0 {
			drawn.Questions = append(drawn.Questions, all[pick(len(all))])
		}
	}
	return drawn
}

// Only returns the set with just these questions, in this order.
func (s *Set) Only(ids []string) *Set {
	kept := &Set{Opening: s.Opening, Checks: s.Checks, Numbers: s.Numbers}
	for _, id := range ids {
		if i := slices.IndexFunc(s.Questions, func(q Question) bool { return q.ID == id }); i >= 0 {
			kept.Questions = append(kept.Questions, s.Questions[i])
		}
	}
	return kept
}

// ChooseFinished picks the lab for an incident story among those that have been
// passed, and not the one used last time if there is another.
func ChooseFinished(candidates []Candidate, previous string, pick func(n int) int) (string, error) {
	var done []string
	for _, c := range candidates {
		if c.Passed {
			done = append(done, c.Lab)
		}
	}
	if len(done) == 0 {
		return "", ErrNoFinishedLab
	}
	if len(done) > 1 {
		done = slices.DeleteFunc(done, func(id string) bool { return id == previous })
	}
	return done[pick(len(done))], nil
}
