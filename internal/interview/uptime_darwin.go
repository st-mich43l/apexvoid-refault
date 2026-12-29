package interview

import (
	"encoding/binary"
	"syscall"
	"time"
)

// sinceBoot reads how long the machine has been up. macOS moves kern.boottime
// when the date is changed, so the difference between the two stays true.
func sinceBoot() (time.Duration, string) {
	raw, err := syscall.Sysctl("kern.boottime")
	if err != nil {
		return 0, ""
	}
	// Sysctl drops a trailing zero byte. The seconds are the first eight.
	var seconds [8]byte
	copy(seconds[:], raw)
	started := time.Unix(int64(binary.LittleEndian.Uint64(seconds[:])), 0)
	boot, _ := syscall.Sysctl("kern.bootsessionuuid")
	return time.Since(started), boot
}
