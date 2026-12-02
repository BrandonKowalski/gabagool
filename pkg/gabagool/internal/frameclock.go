package internal

import "time"

const MaxFrameDelta = 50 * time.Millisecond

func FrameInterval(refreshHz int) time.Duration {
	if refreshHz <= 0 {
		refreshHz = 60
	}
	return time.Second / time.Duration(refreshHz)
}

type FrameClock struct {
	interval time.Duration
	vsync    bool
	last     time.Time
	deadline time.Time
}

func NewFrameClock(interval time.Duration, vsync bool, now time.Time) *FrameClock {
	return &FrameClock{interval: interval, vsync: vsync, last: now, deadline: now}
}

func (c *FrameClock) Remaining(now time.Time) time.Duration {
	if c.vsync {
		return 0
	}
	if r := c.deadline.Sub(now); r > 0 {
		return r
	}
	return 0
}

func (c *FrameClock) Tick(now time.Time) time.Duration {
	dt := min(now.Sub(c.last), MaxFrameDelta)
	c.last = now
	c.deadline = c.deadline.Add(c.interval)
	if now.Sub(c.deadline) > c.interval {
		c.deadline = now.Add(c.interval)
	}
	return dt
}
