package interview

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// sinceBoot reads how long the machine has been up, sleep included.
func sinceBoot() (time.Duration, string) {
	text, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, ""
	}
	first, _, _ := strings.Cut(string(text), " ")
	seconds, err := strconv.ParseFloat(first, 64)
	if err != nil {
		return 0, ""
	}
	boot, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	return time.Duration(seconds * float64(time.Second)), strings.TrimSpace(string(boot))
}
