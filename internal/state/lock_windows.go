package state

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var lockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")

const exclusive = 2 // LOCKFILE_EXCLUSIVE_LOCK; without FAIL_IMMEDIATELY it waits.

// lock waits until this process holds the lock of the home folder. The system
// releases it if the process dies.
func lock(home string) (unlock func(), err error) {
	f, err := os.OpenFile(filepath.Join(home, "state.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	var at syscall.Overlapped // The first byte of the file.
	ok, _, err := lockFileEx.Call(f.Fd(), exclusive, 0, 1, 0, uintptr(unsafe.Pointer(&at)))
	if ok == 0 {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil // Closing releases the lock.
}
