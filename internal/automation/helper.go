package automation

import "time"

func newWantCost(want int) *wantCost {
	return &wantCost{
		start:    time.Now(),
		duration: time.Duration(want) * time.Millisecond,
	}
}

type wantCost struct {
	start    time.Time
	duration time.Duration
}

func (c *wantCost) Wait() {
	if c == nil {
		return
	}
	if remaining := time.Until(c.start.Add(c.duration)); remaining > 0 {
		time.Sleep(remaining)
	}
}
