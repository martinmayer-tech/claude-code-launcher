package tui

import (
	"fmt"
	"time"
)

// WaitText is the badge text of a session that has waited since the given time.
// It counts whole minutes, hours, or days, rounded down. A zero start gives
// the bare word.
func WaitText(since, now time.Time) string {
	if since.IsZero() {
		return "waiting"
	}
	switch d := now.Sub(since); {
	case d < time.Minute:
		return "waiting <1m"
	case d < time.Hour:
		return fmt.Sprintf("waiting %dm", d/time.Minute)
	case d < 24*time.Hour:
		return fmt.Sprintf("waiting %dh", d/time.Hour)
	default:
		return fmt.Sprintf("waiting %dd", d/(24*time.Hour))
	}
}
