// Package state keeps the learner's progress in one local JSON file.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

type Progress struct {
	StartedAt  time.Time  `json:"startedAt"`
	Prediction string     `json:"prediction,omitempty"`
	HintsUsed  int        `json:"hintsUsed"`
	PassedAt   *time.Time `json:"passedAt,omitempty"`

	Outcome       string             `json:"outcome,omitempty"`  // Recorded at the first pass.
	Answers       map[string]*Answer `json:"answers,omitempty"`  // By question id.
	Expected      map[string]string  `json:"expected,omitempty"` // Probe results, by question id.
	SolutionShown bool               `json:"solutionShown,omitempty"`
}

// Answer is what the learner did with one question.
type Answer struct {
	Attempts int  `json:"attempts,omitempty"`
	Solved   bool `json:"solved,omitempty"`
	Revealed bool `json:"revealed,omitempty"` // The answer was shown before it was solved.
}

type State struct {
	Active string               `json:"active,omitempty"`
	Labs   map[string]*Progress `json:"labs"`
	// Agreed holds the labs whose wide permissions the learner has accepted.
	Agreed []string `json:"agreed,omitempty"`

	home string
}

// Home returns REFAULT_HOME, or ~/.refault when it is not set.
func Home() (string, error) {
	if h := os.Getenv("REFAULT_HOME"); h != "" {
		return filepath.Abs(h)
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, ".refault"), nil
}

// Load reads the state as it is now. To change it, use Update.
func Load(home string) (*State, error) {
	s := &State{home: home}
	// Nothing is created just by looking.
	if _, err := os.Stat(s.path()); err == nil {
		// Windows cannot replace a file that is being read, so reading waits too.
		if unlock, err := lock(home); err == nil {
			defer unlock()
		}
	}
	return s, s.read()
}

// Update changes the state while no other process can: it locks the file, reads
// it again, applies change and saves. Nothing is saved when change fails. Keep
// change quick, because every other command waits for it.
func Update(home string, change func(*State) error) (*State, error) {
	if err := os.MkdirAll(home, 0o755); err != nil {
		return nil, err
	}
	unlock, err := lock(home)
	if err != nil {
		return nil, fmt.Errorf("could not lock %s: %w", home, err)
	}
	defer unlock()
	s := &State{home: home}
	if err := s.read(); err != nil {
		return nil, err
	}
	if err := change(s); err != nil {
		return nil, err
	}
	return s, s.save()
}

func (s *State) read() error {
	b, err := os.ReadFile(s.path())
	if errors.Is(err, fs.ErrNotExist) {
		s.Labs = map[string]*Progress{}
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, s); err != nil {
		return fmt.Errorf("%s is damaged: %w", s.path(), err)
	}
	if s.Labs == nil {
		s.Labs = map[string]*Progress{}
	}
	return nil
}

// save replaces the file in one step, so an interrupted write cannot damage it.
func (s *State) save() error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path() + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path())
}

func (s *State) Workspace(id string) string { return Workspace(s.home, id) }

// Workspace is the folder with the learner's files of a lab.
func Workspace(home, id string) string { return filepath.Join(home, "labs", id) }

func (s *State) path() string { return filepath.Join(s.home, "state.json") }
