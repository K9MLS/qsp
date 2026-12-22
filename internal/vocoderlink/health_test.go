package vocoderlink

import (
	"context"
	"strings"
	"testing"

	"github.com/k9mls/qsp/internal/ambe"
	"github.com/k9mls/qsp/internal/health"
)

// TestHealthIsAmberOnlyForAFault.
//
// It was green only once both directions had carried a call, so a working
// Zello link read degraded after every restart until somebody talked both
// ways (2026-12-22). Now it is green unless the vocoder encodes frames radios
// will not play, and the direction not yet used is named in the summary.
//
// To see a row fail: put back "toUSRP > 0 && fromUSRP > 0" as the test for
// healthy, and the not-yet rows go amber; drop the txBadFEC test, and the
// FEC row goes green.
func TestHealthIsAmberOnlyForAFault(t *testing.T) {
	tests := []struct {
		name        string
		to, from    uint64
		badFEC      uint64
		wantStatus  health.Status
		wantSummary string
	}{
		{"nothing yet", 0, 0, 0, health.StatusHealthy, "nothing has crossed yet"},
		{"DMR out only", 3, 0, 0, health.StatusHealthy, "none yet from USRP"},
		{"USRP in only", 0, 2, 0, health.StatusHealthy, "none yet from DMR"},
		{"both ways", 3, 2, 0, health.StatusHealthy, "3 call(s) from DMR to USRP, 2 from USRP to DMR"},
		{"both ways with frames needing FEC", 3, 2, 5, health.StatusDegraded, ""},
		{"one way with frames needing FEC", 0, 2, 5, health.StatusDegraded, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ch := newChannel(t, &fakeChip{rate: ambe.RateIndexDMR}, &fakeRadio{})
			ch.calls.Store(tc.to)
			ch.txCalls.Store(tc.from)
			ch.txBadFEC.Store(tc.badFEC)
			res := ch.Check(context.Background())
			if res.Status != tc.wantStatus {
				t.Errorf("status %q, want %q (%s)", res.Status, tc.wantStatus, res.Summary)
			}
			if !strings.Contains(res.Summary, tc.wantSummary) {
				t.Errorf("summary %q does not say %q", res.Summary, tc.wantSummary)
			}
			// **Since when, every time.** Counts start with QSP, so twice on
			// 2026-09-16 a working transcoder read as broken after a restart.
			if !strings.Contains(res.Summary, "since QSP started at") {
				t.Errorf("summary %q does not say since when it counts", res.Summary)
			}
			if tc.wantStatus == health.StatusDegraded && !strings.Contains(res.Fix, "not DMR's") {
				t.Errorf("fix %q does not name the FEC fault", res.Fix)
			}
		})
	}
}
