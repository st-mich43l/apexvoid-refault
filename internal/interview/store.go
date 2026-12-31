package interview

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// Store keeps each interview in a folder of its own, apart from the learner's
// labs and their progress. The folder's name says nothing about the lab.
type Store struct{ Home string }

func (s Store) Dir(id int) string {
	return filepath.Join(s.Home, "interviews", strconv.Itoa(id))
}

// Workspace holds the interview's own copy of the lab.
func (s Store) Workspace(id int) string { return filepath.Join(s.Dir(id), "work") }

// Project is the name of the interview's own Compose project.
func (s Store) Project(id int) string { return "refault-interview-" + strconv.Itoa(id) }

func (s Store) file(id int) string { return filepath.Join(s.Dir(id), "interview.json") }

// Save replaces the file in one step, so an interrupted write cannot damage it.
func (s Store) Save(r *Record) error {
	if err := os.MkdirAll(s.Dir(r.ID), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.file(r.ID) + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return state.Replace(tmp, s.file(r.ID))
}

// Load reads one interview.
func (s Store) Load(id int) (*Record, error) {
	b, err := os.ReadFile(s.file(id))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("there is no interview %d", id)
	}
	if err != nil {
		return nil, err
	}
	var r Record
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("%s is damaged: %w", s.file(id), err)
	}
	return &r, nil
}

// List returns every saved interview, oldest first.
func (s Store) List() ([]*Record, error) {
	entries, err := os.ReadDir(filepath.Join(s.Home, "interviews"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []int
	for _, e := range entries {
		if id, err := strconv.Atoi(e.Name()); err == nil && e.IsDir() {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	var list []*Record
	for _, id := range ids {
		if _, err := os.Stat(s.file(id)); errors.Is(err, fs.ErrNotExist) {
			continue // A start that did not get as far as saving.
		}
		r, err := s.Load(id)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, nil
}

// Delete removes an interview, its answers and its files.
func (s Store) Delete(id int) error { return os.RemoveAll(s.Dir(id)) }

// Open returns the unfinished interview, or nil.
func Open(list []*Record) *Record {
	for i := len(list) - 1; i >= 0; i-- {
		if list[i].Finished == nil {
			return list[i]
		}
	}
	return nil
}

// NextID is one more than the highest in use.
func NextID(list []*Record) int {
	if len(list) == 0 {
		return 1
	}
	return list[len(list)-1].ID + 1
}
