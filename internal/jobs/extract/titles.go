package extract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Regions an ad can be in.
const (
	Vietnam    = "vietnam"
	AsiaRemote = "asia-remote"
	Other      = "other"
)

// Unknown is the level of an ad that does not say.
const Unknown = "unknown"

// Titles are the rules of jobs/titles.json.
type Titles struct {
	About string `json:"about"`
	Roles []struct {
		ID  string   `json:"id"`
		Any []string `json:"any"`
		Not []string `json:"not"`
	} `json:"roles"`
	NotTheJob []string `json:"notTheJob"`
	Levels    struct {
		Staff  []string `json:"staff"`
		Senior []string `json:"senior"`
		Mid    []string `json:"mid"`
		Entry  []string `json:"entry"`
	} `json:"levels"`
	// Years of experience from which a title that says nothing is mid, or senior.
	Years struct {
		Mid    int `json:"mid"`
		Senior int `json:"senior"`
	} `json:"years"`
	Experience       []string `json:"experience"`
	AboutTheEmployer []string `json:"aboutTheEmployer"`
	Regions          struct {
		Vietnam   []string `json:"vietnam"`
		Remote    []string `json:"remote"`
		Worldwide []string `json:"worldwide"`
		Asia      []string `json:"asia"`
	} `json:"regions"`
}

// LoadTitles reads and validates the rules. roles are the ids that exist.
func LoadTitles(data []byte, roles []string) (*Titles, error) {
	var t Titles
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&t); err != nil {
		return nil, fmt.Errorf("jobs/titles.json: %w", err)
	}
	var have []string
	for _, r := range t.Roles {
		if !slices.Contains(roles, r.ID) || slices.Contains(have, r.ID) || len(r.Any) == 0 {
			return nil, fmt.Errorf("jobs/titles.json: role %q is unknown, listed twice or has no words", r.ID)
		}
		have = append(have, r.ID)
	}
	if len(have) != len(roles) {
		return nil, fmt.Errorf("jobs/titles.json: it has rules for %d of %d roles", len(have), len(roles))
	}
	if t.Years.Mid <= 0 || t.Years.Senior <= t.Years.Mid {
		return nil, errors.New("jobs/titles.json: the years for mid and senior are out of order")
	}
	return &t, nil
}

// has reports whether words, as made by Words, contains any of the terms.
func has(words string, terms []string) bool {
	return slices.ContainsFunc(terms, func(term string) bool { return strings.Contains(words, Words(term)) })
}

// Has reports whether the rules know a role.
func (t *Titles) Has(role string) bool {
	for _, r := range t.Roles {
		if r.ID == role {
			return true
		}
	}
	return false
}

// Role is the role path a title points to, or "" for any other job.
func (t *Titles) Role(title string) string {
	words := Words(title)
	if has(words, t.NotTheJob) {
		return ""
	}
	for _, r := range t.Roles {
		if has(words, r.Any) && !has(words, r.Not) {
			return r.ID
		}
	}
	return ""
}

var years = regexp.MustCompile(`(\d{1,2})\s*\+?\s*(?:(?:-|–|—|to|đến)\s*\d{1,2}\s*\+?\s*)?(?:years?|yrs?|năm)`)

// Level reads the level from the title, and from the years of experience asked
// for only when the title says nothing. A title that names two levels stays
// unknown, except that "senior staff" and "senior principal" are staff.
func (t *Titles) Level(title, text string) string {
	words := Words(title)
	var found []string
	for _, level := range []struct {
		id    string
		terms []string
	}{{"staff", t.Levels.Staff}, {"senior", t.Levels.Senior}, {"mid", t.Levels.Mid}, {"entry", t.Levels.Entry}} {
		if has(words, level.terms) {
			found = append(found, level.id)
		}
	}
	switch {
	case len(found) > 0 && found[0] == "staff":
		return "staff"
	case len(found) == 1:
		return found[0]
	case len(found) > 1:
		return Unknown
	}
	// The largest of the minimums asked for is the one for the job as a whole:
	// "5+ years of experience, 2 years of Kubernetes".
	most := -1
	for _, line := range strings.Split(Clean(text), "\n") {
		words := Words(line)
		if !has(words, t.Experience) || has(words, t.AboutTheEmployer) {
			continue
		}
		for _, m := range years.FindAllStringSubmatch(strings.ToLower(line), -1) {
			if n, err := strconv.Atoi(m[1]); err == nil && n <= 20 {
				most = max(most, n)
			}
		}
	}
	switch {
	case most < 0:
		return Unknown
	case most >= t.Years.Senior:
		return "senior"
	case most >= t.Years.Mid:
		return "mid"
	}
	return "entry"
}

// Region places one location. remote says that the source marks the job remote.
func (t *Titles) Region(location string, remote bool) string {
	words := Words(location)
	switch {
	case has(words, t.Regions.Vietnam):
		return Vietnam
	case (remote || has(words, t.Regions.Remote)) && (has(words, t.Regions.Asia) || has(words, t.Regions.Worldwide)):
		return AsiaRemote
	}
	return Other
}
