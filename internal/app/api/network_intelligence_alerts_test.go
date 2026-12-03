package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestNetworkEvidenceAlertsBoundedFreshScopedAndNoLifetimeCounter(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	flows := []string{}
	for i := range 100 {
		flows = append(flows, fmt.Sprintf(`{"user_id":%d,"protocol":"tcp","observed_at":%q,"destination":"private-destination","tcp_quality":{"upload_ack":{"samples":2,"mean_ms":250,"measurement_at":%q},"observed_retransmissions":12345}}`, i+1, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano)))
	}
	raw := json.RawMessage(fmt.Sprintf(`{"observed_at":%q,"opaque_counter":9007199254740993,"flows":[%s]}`, now.Format(time.RFC3339Nano), strings.Join(flows, ",")))
	result, err := networkSnapshotAlerts(raw, 7, now)
	if err != nil {
		t.Fatal(err)
	}
	var snapshot struct {
		Alerts    []networkEvidenceAlert `json:"alerts"`
		Truncated bool                   `json:"alerts_truncated"`
		Counter   json.Number            `json:"opaque_counter"`
	}
	if err := json.Unmarshal(result, &snapshot); err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Alerts) != 64 || !snapshot.Truncated || snapshot.Counter.String() != "9007199254740993" {
		t.Fatalf("budget/opaque fields: %s", result)
	}
	for _, alert := range snapshot.Alerts {
		if alert.NodeID != 7 || alert.UserID <= 0 || alert.Finding.Code != "high_tcp_ack_rtt" || !alert.ObservedAt.Equal(now) {
			t.Fatalf("alert=%+v", alert)
		}
		encoded, _ := json.Marshal(alert)
		if strings.Contains(string(encoded), "private-destination") {
			t.Fatal("endpoint escaped alert")
		}
	}
	for _, at := range []time.Time{now.Add(-2 * time.Minute), now.Add(time.Minute)} {
		stale := json.RawMessage(fmt.Sprintf(`{"observed_at":%q,"flows":[{"user_id":42,"protocol":"tcp","observed_at":%q,"tcp_quality":{"upload_ack":{"samples":2,"mean_ms":250,"measurement_at":%q},"observed_retransmissions":12345}}]}`, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano), at.Format(time.RFC3339Nano)))
		output, err := networkSnapshotAlerts(stale, 7, now)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Alerts []networkEvidenceAlert `json:"alerts"`
		}
		_ = json.Unmarshal(output, &got)
		if len(got.Alerts) != 0 {
			t.Fatalf("stale timing/cumulative count emitted active alert: %s", output)
		}
	}
}

func TestNetworkEvidenceAlertsDeduplicateAndRejectNull(t *testing.T) {
	now := time.Now().UTC()
	flow := fmt.Sprintf(`{"user_id":42,"protocol":"tcp","observed_at":%q,"tcp_quality":{"upload_ack":{"samples":2,"mean_ms":250,"measurement_at":%q}}}`, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
	result, err := networkSnapshotAlerts(json.RawMessage(`{"flows":[`+flow+`,`+flow+`]}`), 7, now)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Alerts    []networkEvidenceAlert `json:"alerts"`
		Truncated bool                   `json:"alerts_truncated"`
	}
	if err := json.Unmarshal(result, &got); err != nil || len(got.Alerts) != 1 || got.Truncated {
		t.Fatalf("dedup failed: %s %v", result, err)
	}
	if _, err := networkSnapshotAlerts(json.RawMessage(`null`), 7, now); err == nil {
		t.Fatal("null node snapshot accepted")
	}
}

func TestNetworkCPUAlertsReuseMeasuredIntervalWithoutUser(t *testing.T) {
	now := time.Now().UTC()
	for _, age := range []time.Duration{0, time.Minute} {
		raw := json.RawMessage(fmt.Sprintf(`{"opaque_counter":9007199254740993,"infrastructure":{"sampled_at":%q,"interval_seconds":5,"cpu_cores":[{"core":1,"execution_percent":90,"steal_percent":10,"softirq_percent":30,"iowait_percent":0}]},"flows":[]}`, now.Add(-age).Format(time.RFC3339Nano)))
		out, err := networkSnapshotAlerts(raw, 7, now)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Alerts  []networkEvidenceAlert `json:"alerts"`
			Counter json.Number            `json:"opaque_counter"`
		}
		if err = json.Unmarshal(out, &got); err != nil {
			t.Fatal(err)
		}
		expected := 3
		if age != 0 {
			expected = 0
		}
		if len(got.Alerts) != expected || got.Counter.String() != "9007199254740993" {
			t.Fatalf("invalid CPU alert evidence: %s", out)
		}
		for _, alert := range got.Alerts {
			if alert.UserID != 0 || alert.NodeID != 7 || !alert.ObservedAt.Equal(now) || alert.Finding.Confidence != "observed" {
				t.Fatal(alert)
			}
		}
	}
}
