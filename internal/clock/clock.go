package clock

import "time"

// Clock abstracts the current time so the engine can be tested deterministically.
type Clock interface {
	Now() time.Time
}

// RealClock reports the actual wall-clock time.
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

// FakeClock always reports a fixed time.
type FakeClock struct {
	T time.Time
}

func (f FakeClock) Now() time.Time { return f.T }
