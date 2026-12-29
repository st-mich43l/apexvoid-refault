//go:build !linux && !darwin && !windows

package interview

import "time"

// sinceBoot is not known here, so only the date is used.
func sinceBoot() (time.Duration, string) { return 0, "" }
