package interview

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

// enough is how many labs a path needs before it can prepare anybody.
const enough = 4

// Role is a path of labs towards one kind of job, from interviews/roles.json.
type Role struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Why  string `json:"why"`
	// Rounds are the ones that matter most for this role, the first most of all.
	Rounds []string `json:"rounds"`
	Labs   []string `json:"labs"` // In the order to work through them.
}

// Thin reports a path with too few labs to prepare from. It is not filled with
// unrelated ones.
func (r Role) Thin() bool { return len(r.Labs) < enough }

// LoadRoles reads and validates the role paths against the labs that exist.
func LoadRoles(files fs.FS, labs []*lab.Lab) ([]Role, error) {
	text, err := fs.ReadFile(files, "interviews/roles.json")
	if err != nil {
		return nil, err
	}
	var roles []Role
	decoder := json.NewDecoder(strings.NewReader(string(text)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&roles); err != nil {
		return nil, fmt.Errorf("interviews/roles.json: %w", err)
	}
	exists := map[string]bool{}
	for _, l := range labs {
		exists[l.ID] = true
	}
	ids := map[string]bool{}
	for _, r := range roles {
		if r.ID == "" || ids[r.ID] || r.Name == "" || r.Why == "" {
			return nil, fmt.Errorf("interviews/roles.json: role %q needs a unique id, a name and why", r.ID)
		}
		ids[r.ID] = true
		if len(r.Rounds) == 0 || len(r.Labs) == 0 {
			return nil, fmt.Errorf("interviews/roles.json: role %s needs rounds and labs", r.ID)
		}
		for i, id := range r.Rounds {
			if _, ok := FindRound(id); !ok || slices.Contains(r.Rounds[:i], id) {
				return nil, fmt.Errorf("interviews/roles.json: role %s: round %q is unknown or listed twice", r.ID, id)
			}
		}
		for i, id := range r.Labs {
			if !exists[id] || slices.Contains(r.Labs[:i], id) {
				return nil, fmt.Errorf("interviews/roles.json: role %s: lab %q is unknown or listed twice", r.ID, id)
			}
		}
	}
	return roles, nil
}

// RoundsToTry lists the rounds of a path in the order to offer them: the one
// practised least at this level first, and otherwise as the path lists them.
func RoundsToTry(role Role, level string, list []*Record) []string {
	done := map[string]int{}
	for _, r := range list {
		if r.Role == role.ID && r.Level == level {
			done[r.Round]++
		}
	}
	rounds := slices.Clone(role.Rounds)
	slices.SortStableFunc(rounds, func(a, b string) int { return done[a] - done[b] })
	return rounds
}
