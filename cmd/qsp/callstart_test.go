package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/k9mls/qsp/internal/calls"
	"github.com/k9mls/qsp/internal/protocol/hbp"
)

// What the console is given for a DMR call: when it began, so the On air
// row can count each second between polls instead of standing still for
// ten and jumping.
//
// Break it: leave StartedAt out of peerViews.callView, or set it from now
// instead of from the first frame, and the live rows fail. Make the field
// omitempty instead of omitzero and the "never started" row fails, because
// a zero time.Time is a struct and omitempty keeps it as 0001-01-01. Drop
// c.VoiceHeader from Voice and the opened-by-a-header check fails.
func TestADMRCallCarriesWhenItStarted(t *testing.T) {
	now := time.Date(2026, 12, 22, 14, 30, 0, 0, time.UTC)
	central := time.FixedZone("CST", -6*60*60)
	tests := []struct {
		name     string
		call     calls.Call
		wantAt   time.Time
		wantJSON string // a fragment the payload must hold, or must not
		present  bool
	}{
		{"live on timeslot 1",
			calls.Call{Key: calls.Key{Timeslot: hbp.Timeslot1}, Source: 315544, Target: 3100, Group: true,
				Started: now.Add(-7 * time.Second), Frames: 117, Voice: true},
			now.Add(-7 * time.Second), `"started_at":"2026-12-22T14:29:53Z"`, true},
		{"started in another zone is reported in UTC",
			calls.Call{Key: calls.Key{Timeslot: hbp.Timeslot2}, Source: 3132910, Target: 9, Group: true,
				Started: time.Date(2026, 12, 22, 8, 29, 50, 0, central), Frames: 10, Voice: true},
			time.Date(2026, 12, 22, 14, 29, 50, 0, time.UTC), `"started_at":"2026-12-22T14:29:50Z"`, true},
		{"finished calls keep theirs too",
			calls.Call{Key: calls.Key{Timeslot: hbp.Timeslot1}, Source: 3155413, Target: 3100, Group: true,
				Started: now.Add(-time.Minute), Ended: now.Add(-50 * time.Second), Frames: 160, Voice: true},
			now.Add(-time.Minute), `"started_at":"2026-12-22T14:29:00Z"`, true},
		{"never started says nothing rather than 0001",
			calls.Call{Key: calls.Key{Timeslot: hbp.Timeslot1}, Source: 1, Target: 2, Group: true},
			time.Time{}, `"started_at"`, false},
	}
	var p peerViews

	// The console asks the moment a call starts, before any voice frame.
	opened := calls.Call{Key: calls.Key{Timeslot: hbp.Timeslot2}, Source: 3132910, Target: 2, Group: true,
		Started: now, Frames: 1, VoiceHeader: true}
	if !p.callView(opened, now, nil).Voice {
		t.Error("a call opened by a voice header is not voice to the console, so On air leaves it out")
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := p.callView(tc.call, now, nil)
			if !got.StartedAt.Equal(tc.wantAt) {
				t.Errorf("StartedAt = %v, want %v", got.StartedAt, tc.wantAt)
			}
			if !got.StartedAt.IsZero() && got.StartedAt.Location() != time.UTC {
				t.Errorf("StartedAt is in %v, want UTC", got.StartedAt.Location())
			}
			body, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if has := strings.Contains(string(body), tc.wantJSON); has != tc.present {
				t.Errorf("payload %s: holds %s = %v, want %v", body, tc.wantJSON, has, tc.present)
			}
		})
	}
}
