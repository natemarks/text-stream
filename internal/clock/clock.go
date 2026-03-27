package clock

import "time"

// Clock provides a testable time source for retry and dedupe logic.
type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time {
	return time.Now()
}
