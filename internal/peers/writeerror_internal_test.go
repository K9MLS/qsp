package peers

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/k9mls/qsp/internal/health"
)

// A failed send degrades the listener while it is recent, and ages out.
//
// It was degraded from the first failed send until QSP restarted, so one
// hotspot dropping off mid-reply left an amber line nobody could clear.
//
// Break it: test s.WriteErrors > 0 alone in HealthCheck.Check, and the
// "only long ago" row goes amber; compare the age with > instead of <, and
// the two recent rows go green.
func TestAFailedSendDegradesOnlyWhileRecent(t *testing.T) {
	tests := []struct {
		name   string
		count  uint64
		ago    time.Duration // since the last failure; zero means never
		want   health.Status
		saying string
	}{
		{"never", 0, 0, health.StatusHealthy, "listening on"},
		{"a moment ago", 3, 10 * time.Second, health.StatusDegraded, "in the last 5m0s (3 since start)"},
		{"just inside the window", 1, WriteErrorWindow - time.Second, health.StatusDegraded, "1 since start"},
		{"only long ago", 7, WriteErrorWindow + time.Minute, health.StatusHealthy, "listening on"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := &Listener{}
			l.running.Store(true)
			l.writeErr.Store(tc.count)
			if tc.count > 0 {
				l.lastWriteErr.Store(time.Now().Add(-tc.ago).UnixNano())
			}
			res := HealthCheck{Listener: l}.Check(context.Background())
			if res.Status != tc.want {
				t.Errorf("status %q, want %q (%s)", res.Status, tc.want, res.Summary)
			}
			if !strings.Contains(res.Summary, tc.saying) {
				t.Errorf("summary %q does not say %q", res.Summary, tc.saying)
			}
			if got := res.Detail["write_errors"]; got != strconv.FormatUint(tc.count, 10) {
				t.Errorf("detail write_errors = %q, want %d: the total is kept", got, tc.count)
			}
		})
	}
}

// noteWriteError records the time as well as the count.
func TestNotingAWriteErrorRecordsWhen(t *testing.T) {
	l := &Listener{}
	before := time.Now()
	l.noteWriteError()
	s := l.Stats()
	if s.WriteErrors != 1 {
		t.Errorf("WriteErrors = %d, want 1", s.WriteErrors)
	}
	if s.LastWriteError.Before(before) || s.LastWriteError.After(time.Now()) {
		t.Errorf("LastWriteError = %v, want the moment it was noted", s.LastWriteError)
	}
}
