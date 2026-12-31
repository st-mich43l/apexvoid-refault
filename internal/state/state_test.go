package state

import (
	"os"
	"os/exec"
	"strconv"
	"testing"
)

const writes = 50

// TestMain plays the other process of TestTwoProcessesLoseNothing.
func TestMain(m *testing.M) {
	if home := os.Getenv("REFAULT_TEST_WRITER"); home != "" {
		if err := write(home, os.Getenv("REFAULT_TEST_LAB")); err != nil {
			os.Stderr.WriteString(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// write adds to a lab of its own and to one that every writer shares.
func write(home, own string) error {
	for range writes {
		_, err := Update(home, func(s *State) error {
			for _, id := range []string{own, "shared"} {
				if s.Labs[id] == nil {
					s.Labs[id] = &Progress{}
				}
				s.Labs[id].HintsUsed++
			}
			return nil
		})
		if err != nil {
			return err
		}
		if _, err := Load(home); err != nil {
			return err
		}
	}
	return nil
}

func TestTwoProcessesLoseNothing(t *testing.T) {
	home := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const writers = 4
	var running []*exec.Cmd
	for i := range writers {
		c := exec.Command(self)
		c.Env = append(os.Environ(), "REFAULT_TEST_WRITER="+home, "REFAULT_TEST_LAB=lab-"+strconv.Itoa(i))
		c.Stderr = os.Stderr
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		running = append(running, c)
	}
	for _, c := range running {
		if err := c.Wait(); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Load(home)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Labs["shared"].HintsUsed; got != writers*writes {
		t.Errorf("the shared lab has %d writes, want %d", got, writers*writes)
	}
	for i := range writers {
		if got := s.Labs["lab-"+strconv.Itoa(i)].HintsUsed; got != writes {
			t.Errorf("writer %d has %d writes, want %d", i, got, writes)
		}
	}
}

func TestAChangeThatFailsSavesNothing(t *testing.T) {
	home := t.TempDir()
	if _, err := Update(home, func(s *State) error { s.Active = "kept"; return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := Update(home, func(s *State) error { s.Active = "lost"; return os.ErrInvalid }); err == nil {
		t.Fatal("the error was lost")
	}
	s, err := Load(home)
	if err != nil || s.Active != "kept" {
		t.Fatalf("got %+v, %v", s, err)
	}
}

func TestLookingCreatesNothing(t *testing.T) {
	home := t.TempDir() + "/not-there"
	if _, err := Load(home); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(home); err == nil {
		t.Fatal("Load made the folder")
	}
}
