package interview

import "time"

// Reading is one look at the machine's clocks. The date can be changed by
// anyone; the time since the machine started cannot, but begins again at zero
// after a restart. An interview needs both.
type Reading struct {
	Wall   time.Time     `json:"wall"`
	Uptime time.Duration `json:"uptime,omitempty"` // Zero when it cannot be read.
	Boot   string        `json:"boot,omitempty"`   // Changes with every restart, when known.
}

// Now reads the clocks.
func Now() Reading {
	uptime, boot := sinceBoot()
	return Reading{Wall: time.Now().Round(0), Uptime: uptime, Boot: boot}
}

// elapsed is the time that passed between two readings.
func elapsed(from, to Reading) time.Duration {
	if from.Uptime > 0 && to.Uptime > 0 && from.Boot == to.Boot && to.Uptime >= from.Uptime {
		return to.Uptime - from.Uptime
	}
	// The machine restarted, or its uptime cannot be read, so the date is what
	// there is. At least the time since this start has certainly passed.
	return max(to.Wall.Sub(from.Wall), to.Uptime, 0)
}

// Clock counts the time of an interview across commands, closed terminals and
// restarts.
type Clock struct {
	Limit   time.Duration `json:"limit"`
	Used    time.Duration `json:"used"`
	Anchor  Reading       `json:"anchor"` // The last time Used was brought up to date.
	Running bool          `json:"running"`
	Untimed bool          `json:"untimed,omitempty"` // Carried on after the time ended.
}

func startClock(limit time.Duration, now Reading) Clock {
	return Clock{Limit: limit, Anchor: now, Running: true}
}

// tick adds the time since the last reading, if the clock is running. Once the
// time is over, nothing more is counted until the candidate chooses to go on.
func (c *Clock) tick(now Reading) {
	if c.Running {
		c.Used += elapsed(c.Anchor, now)
		if !c.Untimed {
			c.Used = min(c.Used, c.Limit)
		}
	}
	c.Anchor = now
}

// Left is the time that remains.
func (c Clock) Left() time.Duration { return max(c.Limit-c.Used, 0) }

// Over reports that the time has ended and no choice has been made yet.
func (c Clock) Over() bool { return !c.Untimed && c.Used >= c.Limit }
