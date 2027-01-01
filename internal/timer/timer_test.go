package timer

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestValidateMinutes(t *testing.T) {
	tests := []struct {
		name    string
		minutes int64
		want    time.Duration
		wantErr bool
	}{
		{name: "one minute", minutes: 1, want: time.Minute},
		{name: "twenty five minutes", minutes: 25, want: 25 * time.Minute},
		{name: "max allowed", minutes: MaxMinutes, want: time.Duration(MaxMinutes) * time.Minute},
		{name: "zero", minutes: 0, wantErr: true},
		{name: "negative", minutes: -5, wantErr: true},
		{name: "over max", minutes: MaxMinutes + 1, wantErr: true},
		{name: "max int64", minutes: math.MaxInt64, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateMinutes(tt.minutes)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ValidateMinutes(%d) expected error, got nil", tt.minutes)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateMinutes(%d) unexpected error: %v", tt.minutes, err)
			}
			if got != tt.want {
				t.Fatalf("ValidateMinutes(%d) = %v, want %v", tt.minutes, got, tt.want)
			}
		})
	}
}

func TestFormatStartMessage(t *testing.T) {
	end := time.Unix(1700000000, 0)

	one := FormatStartMessage(1, end)
	if !strings.Contains(one, "1 minute!") {
		t.Errorf("singular message = %q, want '1 minute!'", one)
	}
	if !strings.Contains(one, "<t:1700000000:R>") || !strings.Contains(one, "<t:1700000000:T>") {
		t.Errorf("message missing Discord timestamps: %q", one)
	}

	many := FormatStartMessage(15, end)
	if !strings.Contains(many, "15 minutes!") {
		t.Errorf("plural message = %q, want '15 minutes!'", many)
	}
}

func TestFormatDoneMessage(t *testing.T) {
	withUser := FormatDoneMessage("123456", 5)
	wantWithUser := "<@123456> Your 5 minutes timer is up!"
	if withUser != wantWithUser {
		t.Errorf("FormatDoneMessage with user = %q, want %q", withUser, wantWithUser)
	}

	oneMin := FormatDoneMessage("123456", 1)
	wantOneMin := "<@123456> Your 1 minute timer is up!"
	if oneMin != wantOneMin {
		t.Errorf("FormatDoneMessage 1 min = %q, want %q", oneMin, wantOneMin)
	}

	noUser := FormatDoneMessage("", 10)
	wantNoUser := "Your 10 minutes timer is up!"
	if noUser != wantNoUser {
		t.Errorf("FormatDoneMessage without user = %q, want %q", noUser, wantNoUser)
	}
}

func TestScheduleFiresAndCancels(t *testing.T) {
	done := make(chan struct{}, 1)
	tm := Schedule(15*time.Millisecond, func() {
		done <- struct{}{}
	})
	defer tm.Stop()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Schedule did not fire in time")
	}

	canceled := make(chan struct{}, 1)
	ct := Schedule(50*time.Millisecond, func() {
		canceled <- struct{}{}
	})
	ct.Stop()

	select {
	case <-canceled:
		t.Fatal("canceled timer should not fire")
	case <-time.After(100 * time.Millisecond):
	}
}
