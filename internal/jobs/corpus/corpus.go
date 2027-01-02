// Package corpus keeps the job ads the maintainer collected. They stay on this
// computer, in a folder only its owner can read: nothing in them is ever written
// into the repository. Every ad is cleaned of personal data as it is saved.
package corpus

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/jobs/extract"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// DateLayout is how dates are written.
const DateLayout = "2006-01-02"

// Manual is the source of an ad added by hand.
const Manual = "manual"

// Location is one place an ad is for.
type Location struct {
	Name   string `json:"name"`
	Remote bool   `json:"remote,omitempty"`
	Region string `json:"region"`
}

// Ad is one posting. Role is set only when the title does not say it and the
// maintainer does.
type Ad struct {
	ID        string     `json:"id"`
	Source    string     `json:"source"`
	Board     string     `json:"board"`
	SourceID  string     `json:"sourceId"`
	Employer  string     `json:"employer"`
	Title     string     `json:"title"`
	Role      string     `json:"role,omitempty"`
	Locations []Location `json:"locations"`
	Posted    string     `json:"posted,omitempty"`
	FirstSeen string     `json:"firstSeen"`
	LastSeen  string     `json:"lastSeen"`
	Text      string     `json:"text"`
	Hash      string     `json:"hash"`

	// Same are the ids of the postings this one stands for in Ads.
	Same []string `json:"-"`
}

// Result is what saving an ad did.
type Result int

const (
	New Result = iota
	Updated
	Unchanged
)

// Store is the folder the ads are kept in.
type Store struct {
	dir    string
	titles *extract.Titles
}

// Open makes the folder if needed, and closes it to everyone but its owner.
func Open(home string, titles *extract.Titles) (*Store, error) {
	dir := filepath.Join(home, "ads")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	for _, d := range []string{home, dir} {
		if err := os.Chmod(d, 0o700); err != nil {
			return nil, err
		}
	}
	return &Store{dir: dir, titles: titles}, nil
}

func hash(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

// ID is the id of a posting, which stays the same from one fetch to the next.
func ID(source, board, sourceID string) string { return hash(source, board, sourceID)[:10] }

// textHash ignores case and spacing, so that copies of one ad match.
func textHash(text string) string {
	return hash(strings.Join(strings.Fields(strings.ToLower(text)), " "))[:16]
}

// oneLine is a field shown on a line of its own.
func oneLine(s string) string { return strings.Join(strings.Fields(Scrub(s)), " ") }

// Save cleans an ad and writes it. seen is the day it was seen.
func (s *Store) Save(ad Ad, seen time.Time) (Result, error) {
	ad.ID = ID(ad.Source, ad.Board, ad.SourceID)
	ad.Employer, ad.Title, ad.Text = oneLine(ad.Employer), oneLine(ad.Title), Scrub(ad.Text)
	if ad.Employer == "" || ad.Title == "" || ad.Text == "" {
		return 0, errors.New("an ad needs an employer, a title and a text")
	}
	var places []Location
	for _, l := range ad.Locations {
		l.Name = oneLine(l.Name)
		l.Region = s.titles.Region(l.Name, l.Remote)
		if !slices.Contains(places, l) {
			places = append(places, l)
		}
	}
	ad.Locations, ad.Hash = places, textHash(ad.Text)
	day := seen.Format(DateLayout)
	ad.FirstSeen, ad.LastSeen = day, day

	result := New
	old, err := s.read(ad.ID + ".json")
	switch {
	case err == nil:
		// A hand-added ad may be dated before one already saved.
		ad.FirstSeen, ad.LastSeen = min(old.FirstSeen, day), max(old.LastSeen, day)
		result = Updated
		if old.Hash == ad.Hash && old.Title == ad.Title && old.Role == ad.Role && old.Posted == ad.Posted && slices.Equal(old.Locations, ad.Locations) {
			result = Unchanged
		}
	case !errors.Is(err, fs.ErrNotExist):
		return 0, err
	}
	return result, s.write(ad)
}

func (s *Store) write(ad Ad) error {
	data, err := json.MarshalIndent(ad, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(s.dir, "*.tmp") // Made with mode 0600.
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(append(data, '\n'))
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return state.Replace(f.Name(), filepath.Join(s.dir, ad.ID+".json"))
}

func (s *Store) read(name string) (Ad, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil {
		return Ad{}, err
	}
	var ad Ad
	if err := json.Unmarshal(data, &ad); err != nil {
		return Ad{}, fmt.Errorf("%s: %w", filepath.Join(s.dir, name), err)
	}
	// The rules may have changed since the ad was saved.
	for i, l := range ad.Locations {
		ad.Locations[i].Region = s.titles.Region(l.Name, l.Remote)
	}
	return ad, nil
}

func (s *Store) postings() ([]Ad, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	var all []Ad
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		ad, err := s.read(e.Name())
		if err != nil {
			return nil, err
		}
		all = append(all, ad)
	}
	// The posting seen first speaks for its copies.
	sort.Slice(all, func(i, j int) bool {
		if all[i].FirstSeen != all[j].FirstSeen {
			return all[i].FirstSeen < all[j].FirstSeen
		}
		return all[i].ID < all[j].ID
	})
	return all, nil
}

// EmployerKey matches the ways one employer's name is written.
func EmployerKey(name string) string {
	words := strings.Fields(extract.Words(name))
	for len(words) > 1 && slices.Contains([]string{"inc", "ltd", "llc", "jsc", "corp", "co", "gmbh", "pte", "limited"}, words[len(words)-1]) {
		words = words[:len(words)-1]
	}
	return strings.Join(words, "")
}

// Ads lists the ads. Postings of one employer with the same text are one ad,
// with all their locations.
func (s *Store) Ads() ([]Ad, error) {
	all, err := s.postings()
	if err != nil {
		return nil, err
	}
	var ads []Ad
	at := map[string]int{}
	for _, p := range all {
		key := EmployerKey(p.Employer) + "\x00" + p.Hash
		i, found := at[key]
		if !found {
			p.Same = []string{p.ID}
			at[key] = len(ads)
			ads = append(ads, p)
			continue
		}
		one := &ads[i]
		one.Same = append(one.Same, p.ID)
		for _, l := range p.Locations {
			if !slices.Contains(one.Locations, l) {
				one.Locations = append(one.Locations, l)
			}
		}
		one.LastSeen = max(one.LastSeen, p.LastSeen)
		if one.Posted == "" || (p.Posted != "" && p.Posted < one.Posted) {
			one.Posted = p.Posted
		}
	}
	return ads, nil
}

// Remove deletes an ad and the postings that are copies of it, and returns how
// many files that was.
func (s *Store) Remove(id string) (int, error) {
	ads, err := s.Ads()
	if err != nil {
		return 0, err
	}
	for _, ad := range ads {
		if !slices.Contains(ad.Same, id) {
			continue
		}
		for _, same := range ad.Same {
			if err := os.Remove(filepath.Join(s.dir, same+".json")); err != nil {
				return 0, err
			}
		}
		return len(ad.Same), nil
	}
	return 0, fmt.Errorf("there is no ad %q. See `refault-jobs list`", id)
}

// Prune deletes the postings last seen before a day.
func (s *Store) Prune(before time.Time) (int, error) {
	all, err := s.postings()
	if err != nil {
		return 0, err
	}
	n, day := 0, before.Format(DateLayout)
	for _, p := range all {
		if p.LastSeen >= day {
			continue
		}
		if err := os.Remove(filepath.Join(s.dir, p.ID+".json")); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
