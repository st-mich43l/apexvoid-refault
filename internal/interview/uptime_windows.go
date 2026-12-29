package interview

import (
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

var tickCount = syscall.NewLazyDLL("kernel32.dll").NewProc("GetTickCount64")

// sinceBoot reads how long the machine has been up, sleep included.
func sinceBoot() (time.Duration, string) {
	ms, _, _ := tickCount.Call()
	return time.Duration(ms) * time.Millisecond, bootID()
}

// bootID is a counter that Windows raises at every start.
func bootID() string {
	path, err := syscall.UTF16PtrFromString(`SYSTEM\CurrentControlSet\Control\Session Manager\Memory Management\PrefetchParameters`)
	if err != nil {
		return ""
	}
	var key syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, path, 0, syscall.KEY_READ, &key) != nil {
		return ""
	}
	defer syscall.RegCloseKey(key)
	name, err := syscall.UTF16PtrFromString("BootId")
	if err != nil {
		return ""
	}
	var kind, value uint32
	size := uint32(unsafe.Sizeof(value))
	if syscall.RegQueryValueEx(key, name, nil, &kind, (*byte)(unsafe.Pointer(&value)), &size) != nil {
		return ""
	}
	return strconv.FormatUint(uint64(value), 10)
}
