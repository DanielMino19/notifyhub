package message

import (
	"strings"
	"testing"
	"time"
)

func attempt(status string, ago time.Duration, now time.Time) *DeliveryAttempt {
	return &DeliveryAttempt{Status: status, CreatedAt: now.Add(-ago)}
}

func TestDecide(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		last        *DeliveryAttempt
		count       int
		wantSkip    bool
		wantAttempt int
		wantReason  string
	}{
		{"never attempted", nil, 0, false, 1, ""},
		{"success inside cooldown is skipped", attempt(AttemptStatusSuccess, time.Minute, now), 1, true, 0, "wait"},
		{"success just before cooldown ends is skipped", attempt(AttemptStatusSuccess, successCooldown-time.Second, now), 1, true, 0, "wait"},
		{"success at cooldown boundary may resend", attempt(AttemptStatusSuccess, successCooldown, now), 1, false, 2, ""},
		{"success after cooldown may resend", attempt(AttemptStatusSuccess, time.Hour, now), 4, false, 5, ""},
		{"first failure retries immediately", attempt(AttemptStatusFailed, time.Second, now), 1, false, 2, ""},
		{"second failure retries immediately", attempt(AttemptStatusFailed, time.Second, now), 2, false, 3, ""},
		{"third failure waits base backoff", attempt(AttemptStatusFailed, time.Minute, now), 3, true, 0, "too many failed attempts"},
		{"third failure retries after base backoff", attempt(AttemptStatusFailed, baseBackoff, now), 3, false, 4, ""},
		{"fourth failure doubles backoff (still waiting)", attempt(AttemptStatusFailed, baseBackoff+time.Minute, now), 4, true, 0, "too many failed attempts"},
		{"fourth failure retries after 2x backoff", attempt(AttemptStatusFailed, 2*baseBackoff, now), 4, false, 5, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := decide(tt.last, tt.count, now)
			if got.skip != tt.wantSkip {
				t.Fatalf("skip = %v, want %v (reason %q)", got.skip, tt.wantSkip, got.reason)
			}
			if !tt.wantSkip && got.attemptNum != tt.wantAttempt {
				t.Fatalf("attemptNum = %d, want %d", got.attemptNum, tt.wantAttempt)
			}
			if tt.wantSkip && !strings.Contains(got.reason, tt.wantReason) {
				t.Fatalf("reason = %q, want containing %q", got.reason, tt.wantReason)
			}
		})
	}
}

func TestBackoffFor(t *testing.T) {
	tests := []struct {
		count int
		want  time.Duration
	}{
		{0, 5 * time.Minute},
		{3, 5 * time.Minute},
		{4, 10 * time.Minute},
		{5, 20 * time.Minute},
		{6, 40 * time.Minute},
		{10, 0}, // 5min * 2^7 = 640min, below the cap; asserted separately
		{50, maxBackoff},
		{1000, maxBackoff},
	}
	for _, tt := range tests {
		got := backoffFor(tt.count)
		if tt.count == 10 {
			if got != 640*time.Minute {
				t.Errorf("backoffFor(10) = %v, want 10h40m", got)
			}
			continue
		}
		if got != tt.want {
			t.Errorf("backoffFor(%d) = %v, want %v", tt.count, got, tt.want)
		}
	}
}

func TestBackoffMonotonicAndCapped(t *testing.T) {
	prev := time.Duration(0)
	for c := maxFailedAttempts; c < 200; c++ {
		d := backoffFor(c)
		if d < prev {
			t.Fatalf("backoff decreased at count %d: %v < %v", c, d, prev)
		}
		if d > maxBackoff {
			t.Fatalf("backoff %v exceeds cap at count %d", d, c)
		}
		prev = d
	}
}
