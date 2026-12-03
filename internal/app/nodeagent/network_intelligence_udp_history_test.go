package nodeagent

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
)

// Measures sampler work separately from the forwarding benchmark. This is not
// a replacement for Linux OFF/ON encrypted-traffic CPU/RSS/drop measurements.
func BenchmarkNetworkHistorySamplerUDP(b *testing.B) {
	for _, count := range []int{8, 128, 4096} {
		b.Run(fmt.Sprintf("flows_%d", count), func(b *testing.B) {
			now := time.Now().UTC()
			flows := make([]ni.Flow, count)
			for i := range flows {
				flows[i] = udpHistoryTestFlow(now)
				flows[i].Binding.UserID = int64(i + 1)
			}
			var sampler networkHistorySampler
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				at := now.Add(time.Duration(i) * 5 * time.Second)
				for j := range flows {
					flows[j].At = at
					flows[j].UDPQuality.ObservedAt = at
					flows[j].UDPQuality.MeasurementAt = &at
					flows[j].UDPQuality.UploadExchange.MeasurementAt = &at
				}
				sampler.Snapshot(flows, "benchmark", at)
			}
		})
	}
}

func udpHistoryTestFlow(now time.Time) ni.Flow {
	flow := historyTestFlow(now, "192.0.2.1:3478", 0, 0, 0)
	flow.Tuple.Protocol = "udp"
	flow.TCPQuality = nil
	mean, jitter := 20.0, 2.0
	flow.UDPQuality = &ni.UDPFlowQuality{Method: "udp_request_response_observation", Protocol: "stun_binding", ObservedAt: now, MeasurementAt: &now, UploadExchange: ni.LatencyMilliseconds{Samples: 2, Mean: &mean, Jitter: &jitter, MeasurementAt: &now}}
	return flow
}

func TestNetworkHistoryUDPPublicationRotatesBeyondResponseLimit(t *testing.T) {
	now := time.Now().UTC()
	flows := make([]ni.Flow, 200)
	for i := range flows {
		flows[i] = udpHistoryTestFlow(now)
		flows[i].Binding.UserID = int64(i + 1)
	}
	var sampler networkHistorySampler
	seen := map[int64]bool{}
	for range 2 {
		sampler.sample(flows, "epoch", now)
		result := sampler.Snapshot(flows, "epoch", now)
		if !result.Truncated || len(result.UDPPoints) != 128 {
			t.Fatalf("publication budget: %+v", result)
		}
		for _, p := range result.UDPPoints {
			seen[p.UserID] = true
		}
	}
	if len(seen) != 200 {
		t.Fatalf("publication repeatedly hides accounts outside first response: covered=%d", len(seen))
	}
}

func TestNetworkHistoryTCPPublicationRotatesBeyondResponseLimit(t *testing.T) {
	now := time.Now().UTC()
	flows := make([]ni.Flow, 200)
	for i := range flows {
		flows[i] = historyTestFlow(now, "192.0.2.1:443", 2, 50, 0)
		flows[i].Binding.UserID = int64(i + 1)
	}
	var sampler networkHistorySampler
	seen := map[int64]bool{}
	for range 2 {
		sampler.sample(flows, "epoch", now)
		result := sampler.Snapshot(flows, "epoch", now)
		if !result.Truncated || len(result.Points) != 128 {
			t.Fatalf("TCP response budget: %+v", result)
		}
		for _, p := range result.Points {
			seen[p.UserID] = true
		}
	}
	if len(seen) != 200 {
		t.Fatalf("TCP account coverage=%d", len(seen))
	}
}

func TestNetworkHistoryRotationPreservesOrderAndCopies(t *testing.T) {
	points := []int{0, 1, 2, 3, 4}
	cursor := 3
	got := publishHistoryRotation(points, 3, &cursor)
	if len(got) != 3 || got[0] != 0 || got[1] != 3 || got[2] != 4 || cursor != 1 {
		t.Fatalf("wrapped order/cursor: %v %d", got, cursor)
	}
	got[0] = 99
	if points[0] != 0 {
		t.Fatal("publication aliases retained history")
	}
}

func TestNetworkHistoryUDPUsesMeasurementTimeAndSeparateSeries(t *testing.T) {
	now := time.Now().UTC()
	flow := udpHistoryTestFlow(now)
	var sampler networkHistorySampler
	first := sampler.Snapshot([]ni.Flow{flow}, "epoch", now)
	if len(first.Points) != 0 || len(first.UDPPoints) != 1 || first.UDPPoints[0].Method != "udp_transaction_observation" || first.UDPPoints[0].Leg != "upload" || first.UDPPoints[0].Samples != 2 || *first.UDPPoints[0].TransactionRTT != 20 {
		t.Fatalf("history=%+v", first)
	}
	flow.At = now.Add(10 * time.Second)
	flow.UDPQuality.ObservedAt = flow.At
	second := sampler.Snapshot([]ni.Flow{flow}, "epoch", flow.At)
	if len(second.UDPPoints) != 1 || !second.UDPPoints[0].At.Equal(now) {
		t.Fatalf("activity fabricated a fresh UDP sample: %+v", second)
	}
	raw, _ := json.Marshal(second)
	if strings.Contains(string(raw), "192.0.2.1") || strings.Contains(string(raw), "private-session") || strings.Contains(string(raw), "ack_rtt_ms") {
		t.Fatalf("UDP retained private endpoint/ACK field: %s", raw)
	}
	if got := sampler.Snapshot(nil, "epoch", now.Add(31*time.Minute)); len(got.UDPPoints) != 0 {
		t.Fatal("UDP volatile retention failed", got)
	}
}

func TestNetworkHistoryUDPRejectsUnsupportedAndStaleTiming(t *testing.T) {
	now := time.Now().UTC()
	for _, change := range []func(*ni.Flow){
		func(f *ni.Flow) { f.UDPQuality = nil }, func(f *ni.Flow) { f.UDPQuality.MeasurementAt = nil },
		func(f *ni.Flow) { f.UDPQuality.Protocol = "unknown" }, func(f *ni.Flow) { f.UDPQuality.Protocol = "source_server_query" },
		func(f *ni.Flow) { at := now.Add(-2 * time.Minute); f.UDPQuality.MeasurementAt = &at },
		func(f *ni.Flow) { at := now.Add(time.Second); f.UDPQuality.MeasurementAt = &at },
	} {
		flow := udpHistoryTestFlow(now)
		change(&flow)
		var sampler networkHistorySampler
		if got := sampler.Snapshot([]ni.Flow{flow}, "epoch", now); len(got.UDPPoints) != 0 {
			t.Fatal("invalid UDP timing acquired history", got)
		}
	}
}

func TestNetworkHistoryUDPBoundsAndCombinedResponse(t *testing.T) {
	now := time.Now().UTC()
	var sampler networkHistorySampler
	flows := make([]ni.Flow, 300)
	for i := range flows {
		flows[i] = udpHistoryTestFlow(now)
		flows[i].Binding.UserID = int64(i + 1)
		flows[i].UDPQuality.DownloadExchange = flows[i].UDPQuality.UploadExchange
	}
	for tick := range 7 {
		at := now.Add(time.Duration(tick) * 6 * time.Second)
		for i := range flows {
			flows[i].At = at
			flows[i].UDPQuality.ObservedAt = at
			flows[i].UDPQuality.MeasurementAt = &at
			flows[i].UDPQuality.UploadExchange.MeasurementAt = &at
			flows[i].UDPQuality.DownloadExchange.MeasurementAt = &at
		}
		result := sampler.Snapshot(flows, "epoch", at)
		if !result.Truncated || len(result.UDPPoints) > 128 || len(sampler.udpLast) > 512 || len(sampler.udpPoints) > 2048 {
			t.Fatalf("unbounded UDP history: points=%d scopes=%d retained=%d", len(result.UDPPoints), len(sampler.udpLast), len(sampler.udpPoints))
		}
	}
	at := now.Add(42 * time.Second)
	tcp := historyTestFlow(at, "192.0.2.1:443", 2, 20, 0)
	flows = append(flows, tcp)
	result := sampler.Snapshot(flows, "epoch", at)
	if len(result.Points)+len(result.UDPPoints) > 128 || len(result.Points) == 0 || len(result.UDPPoints) == 0 {
		t.Fatal("combined response starved a protocol or exceeded budget", result)
	}
}

func TestNetworkHistoryUDPLegsHaveIndependentMeasurementTimes(t *testing.T) {
	now := time.Now().UTC()
	flow := udpHistoryTestFlow(now)
	var sampler networkHistorySampler
	sampler.Snapshot([]ni.Flow{flow}, "epoch", now)
	later := now.Add(6 * time.Second)
	flow.At = later
	flow.UDPQuality.ObservedAt = later
	flow.UDPQuality.MeasurementAt = &later
	flow.UDPQuality.DownloadExchange = flow.UDPQuality.UploadExchange
	flow.UDPQuality.DownloadExchange.MeasurementAt = &later
	result := sampler.Snapshot([]ni.Flow{flow}, "epoch", later)
	if len(result.UDPPoints) != 2 {
		t.Fatalf("one leg refreshed the other: %+v", result)
	}
	for _, p := range result.UDPPoints {
		if (p.Leg == "upload" && !p.At.Equal(now)) || (p.Leg == "download" && !p.At.Equal(later)) {
			t.Fatal("wrong leg measurement time", p)
		}
	}
}
