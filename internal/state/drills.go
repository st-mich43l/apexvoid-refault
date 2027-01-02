package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Drills is the learner's work on drills. It has a file of its own: a version of
// refault that knows nothing of drills rewrites state.json with only the fields
// it knows, and would drop them.
type Drills struct {
	Last   string               `json:"last,omitempty"` // The last one started.
	Drills map[string]*Progress `json:"drills"`
	// Designs are the changes made in architecture drills, by drill.
	Designs map[string][]Choice `json:"designs,omitempty"`
}

// Choice is one change to a design, with the learner's sentence on it.
type Choice struct {
	ID      string `json:"id"`
	Because string `json:"because"`
}

// LoadDrills reads the progress on drills as it is now.
func LoadDrills(home string) (*Drills, error) {
	if _, err := os.Stat(drillsPath(home)); err == nil {
		// Windows cannot replace a file that is being read, so reading waits too.
		if unlock, err := lock(home); err == nil {
			defer unlock()
		}
	}
	return readDrills(home)
}

// UpdateDrills changes the progress on drills while no other process can, as
// Update does for labs.
func UpdateDrills(home string, change func(*Drills) error) error {
	if err := os.MkdirAll(home, 0o755); err != nil {
		return err
	}
	unlock, err := lock(home)
	if err != nil {
		return fmt.Errorf("could not lock %s: %w", home, err)
	}
	defer unlock()
	d, err := readDrills(home)
	if err != nil {
		return err
	}
	if err := change(d); err != nil {
		return err
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	tmp := drillsPath(home) + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return Replace(tmp, drillsPath(home))
}

func readDrills(home string) (*Drills, error) {
	d := &Drills{}
	b, err := os.ReadFile(drillsPath(home))
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal(b, d); err != nil {
			return nil, fmt.Errorf("%s is damaged: %w", drillsPath(home), err)
		}
	}
	if d.Drills == nil {
		d.Drills = map[string]*Progress{}
	}
	if d.Designs == nil {
		d.Designs = map[string][]Choice{}
	}
	return d, nil
}

func drillsPath(home string) string { return filepath.Join(home, "drills.json") }
