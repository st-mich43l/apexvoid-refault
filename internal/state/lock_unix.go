//go:build unix

package state

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// lock waits until this process holds the lock of the home folder. The system
// releases it if the process dies.
func lock(home string) (unlock func(), err error) {
	f, err := os.OpenFile(filepath.Join(home, "state.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil // Closing releases the lock.
}

// Replace renames from over to.
func Replace(from, to string) error { return os.Rename(from, to) }
