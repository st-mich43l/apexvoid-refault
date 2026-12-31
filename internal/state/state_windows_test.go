package state

import (
	"os"
	"testing"
	"time"
)

// Something else, such as a virus scanner, can have the file open for a moment.
func TestSavingWaitsForAnOpenFile(t *testing.T) {
	home := t.TempDir()
	set := func(active string) error {
		_, err := Update(home, func(s *State) error { s.Active = active; return nil })
		return err
	}
	if err := set("first"); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open((&State{home: home}).path())
	if err != nil {
		t.Fatal(err)
	}
	// Update reads the file itself, so it can stay open until the save is under way.
	closed := make(chan struct{})
	time.AfterFunc(200*time.Millisecond, func() { f.Close(); close(closed) })
	err = set("second")
	<-closed
	if err != nil {
		t.Fatal(err)
	}
	s, err := Load(home)
	if err != nil || s.Active != "second" {
		t.Fatalf("got %+v, %v", s, err)
	}
}
