package api

import (
	"encoding/json"
	"errors"
	"time"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
)

type networkEvidenceAlert struct {
	NodeID     int64      `json:"node_id"`
	UserID     int64      `json:"user_id,omitempty"`
	ObservedAt time.Time  `json:"observed_at"`
	Finding    ni.Finding `json:"finding"`
}

// Reuses the existing observation and classifiers; no second RPC, worker,
// packet-path hook, notification sender, or durable endpoint data is added.
// Lifetime retransmission counters are deliberately excluded from active alerts.
func networkSnapshotAlerts(raw json.RawMessage, nodeID int64, now time.Time) (json.RawMessage, error) {
	var snapshot struct {
		Infrastructure *struct {
			At       time.Time          `json:"sampled_at"`
			Interval float64            `json:"interval_seconds"`
			Rates    map[string]float64 `json:"counter_rates_per_second"`
			CPUs     []ni.CPUInterval   `json:"cpu_cores"`
		} `json:"infrastructure"`
		Flows []struct {
			UserID   int64              `json:"user_id"`
			At       time.Time          `json:"observed_at"`
			Protocol string             `json:"protocol"`
			TCP      *ni.TCPFlowQuality `json:"tcp_quality"`
			UDP      *ni.UDPFlowQuality `json:"udp_quality"`
		} `json:"flows"`
	}
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return nil, err
	}
	alerts := []networkEvidenceAlert{}
	type key struct {
		user int64
		code string
	}
	seen := map[key]bool{}
	truncated := false
	add := func(user int64, at time.Time, findings []ni.Finding) {
		for _, finding := range findings {
			id := key{user, finding.Code}
			if seen[id] {
				continue
			}
			if len(alerts) >= 64 {
				truncated = true
				continue
			}
			seen[id] = true
			alerts = append(alerts, networkEvidenceAlert{nodeID, user, at, finding})
		}
	}
	fresh := func(at time.Time) bool { return !at.IsZero() && !at.After(now) && now.Sub(at) < time.Minute }
	if infra := snapshot.Infrastructure; infra != nil {
		add(0, infra.At, ni.DiagnoseInfrastructure(infra.At, now, infra.Interval, infra.Rates))
		add(0, infra.At, ni.DiagnoseCPU(infra.At, now, infra.Interval, infra.CPUs))
	}
	for _, flow := range snapshot.Flows {
		if flow.UserID <= 0 || !fresh(flow.At) {
			continue
		}
		if flow.Protocol == "tcp" && flow.TCP != nil {
			leg := flow.TCP.UploadACK
			if leg.MeasurementAt != nil && fresh(*leg.MeasurementAt) && !leg.MeasurementAt.After(flow.At) && leg.Samples > 0 {
				if leg.Samples < 2 {
					leg.Jitter = nil
				}
				add(flow.UserID, *leg.MeasurementAt, ni.Diagnose(ni.DiagnosticInput{ObservedAt: *leg.MeasurementAt, ACKRTT: millisecondsDuration(leg.Mean), Jitter: millisecondsDuration(leg.Jitter)}, now))
			}
		}
		if flow.Protocol == "udp" && flow.UDP != nil {
			for index, leg := range []ni.LatencyMilliseconds{flow.UDP.UploadExchange, flow.UDP.DownloadExchange} {
				if leg.MeasurementAt == nil || !fresh(*leg.MeasurementAt) || leg.MeasurementAt.After(flow.UDP.ObservedAt) {
					continue
				}
				q := *flow.UDP
				q.UploadExchange, q.DownloadExchange = ni.LatencyMilliseconds{}, ni.LatencyMilliseconds{}
				if index == 0 {
					q.UploadExchange = leg
				} else {
					q.DownloadExchange = leg
				}
				q.MeasurementAt = leg.MeasurementAt
				add(flow.UserID, *leg.MeasurementAt, ni.DiagnoseUDP(&q, now))
			}
		}
	}
	// Preserve opaque numeric/optional fields from older/newer node versions.
	var result map[string]json.RawMessage
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	if result == nil {
		return nil, errors.New("network snapshot object required")
	}
	encoded, err := json.Marshal(alerts)
	if err != nil {
		return nil, err
	}
	result["alerts"] = encoded
	result["alerts_truncated"], _ = json.Marshal(truncated)
	return json.Marshal(result)
}
