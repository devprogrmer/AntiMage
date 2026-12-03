package api

import (
	"context"
	ni "github.com/antimage/antimage/internal/app/networkintelligence"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNetworkDiagnosticDoesNotRefreshACKWithActivity(t *testing.T) {
	now := time.Now().UTC()
	mean, jitter := 300.0, 5.0
	for _, at := range []*time.Time{nil, new(time.Time), diagnosticTime(now.Add(time.Nanosecond)), diagnosticTime(now.Add(-time.Minute))} {
		q := &ni.TCPFlowQuality{Retransmissions: 7, UploadACK: ni.LatencyMilliseconds{Samples: 2, Mean: &mean, Jitter: &jitter, MeasurementAt: at}}
		got := networkDiagnosticTCPInput(now, now, q)
		if got.ACKRTT != nil || got.Jitter != nil || got.Retransmissions != 7 {
			t.Fatalf("old ACK became current diagnostic: %+v", got)
		}
	}
	q := &ni.TCPFlowQuality{UploadACK: ni.LatencyMilliseconds{Samples: 1, Mean: &mean, Jitter: &jitter, MeasurementAt: diagnosticTime(now)}}
	got := networkDiagnosticTCPInput(now, now, q)
	if got.ACKRTT == nil || *got.ACKRTT != 300*time.Millisecond || got.Jitter != nil {
		t.Fatal("single sample fabricated jitter", got)
	}
}

func diagnosticTime(at time.Time) *time.Time { return &at }

func TestNetworkIntelligenceNodeRejectsUnauthorizedAndInvalidNode(t *testing.T) {
	for _, tc := range []struct {
		role, query string
		status      int
	}{
		{"standard", "1", http.StatusForbidden},
		{"sudo", "1", http.StatusForbidden},
		{"full_access", "-1", http.StatusBadRequest},
		{"full_access", "invalid", http.StatusBadRequest},
		{"full_access", "1&user_id=-1", http.StatusBadRequest},
		{"full_access", "1&user_id=0", http.StatusBadRequest},
		{"full_access", "1&user_id=", http.StatusBadRequest},
		{"full_access", "1&user_id=invalid", http.StatusBadRequest},
		{"full_access", "1&user_id=42&user_id=43", http.StatusBadRequest},
	} {
		r := httptest.NewRequest(http.MethodGet, "/api/network-intelligence/node?node_id="+tc.query, nil)
		r = r.WithContext(context.WithValue(r.Context(), adminContextKey, adminPrincipal{Role: tc.role}))
		w := httptest.NewRecorder()
		(&Server{}).handleNetworkIntelligenceNode(w, r)
		if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("role=%s query=%s status=%d", tc.role, tc.query, w.Code)
		}
	}
}

func TestDiagnosticDurationRejectsInvalidMeasurements(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), -1, 0, 600001} {
		if millisecondsDuration(&value) != nil {
			t.Fatalf("accepted %v", value)
		}
	}
	value := 123.5
	if duration := millisecondsDuration(&value); duration == nil || duration.Microseconds() != 123500 {
		t.Fatal(duration)
	}
}
