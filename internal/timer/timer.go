package timer

import (
	"fmt"
	"time"

	"crabot/timestamp"
)

// MaxMinutes is the maximum allowed timer duration (24 hours).
const MaxMinutes int64 = 24 * 60

// ValidateMinutes checks that minutes is within [1, MaxMinutes] and returns
// the corresponding time.Duration.
func ValidateMinutes(minutes int64) (time.Duration, error) {
	if minutes <= 0 {
		return 0, fmt.Errorf("minutes must be a positive number (got %d)", minutes)
	}
	if minutes > MaxMinutes {
		return 0, fmt.Errorf("minutes must be at most %d (24 hours) (got %d)", MaxMinutes, minutes)
	}
	return time.Duration(minutes) * time.Minute, nil
}

func formatMinutes(minutes int64) string {
	if minutes == 1 {
		return "1 minute"
	}
	return fmt.Sprintf("%d minutes", minutes)
}

// FormatStartMessage builds the immediate confirmation message with Discord
// relative and long-time timestamp markers for endTime.
func FormatStartMessage(minutes int64, endTime time.Time) string {
	unix := endTime.Unix()
	return fmt.Sprintf(
		"Timer set for %s! Ends %s (at %s).",
		formatMinutes(minutes),
		timestamp.UnixRelativeTime(unix),
		timestamp.UnixLongTime(unix),
	)
}

// FormatDoneMessage builds the completion message posted when the timer fires.
// When userID is non-empty, the user is mentioned.
func FormatDoneMessage(userID string, minutes int64) string {
	if userID != "" {
		return fmt.Sprintf("<@%s> Your %s timer is up!", userID, formatMinutes(minutes))
	}
	return fmt.Sprintf("Your %s timer is up!", formatMinutes(minutes))
}

// Schedule runs onDone after duration elapses and returns the underlying Timer
// so callers can cancel it if needed.
func Schedule(duration time.Duration, onDone func()) *time.Timer {
	return time.AfterFunc(duration, onDone)
}
