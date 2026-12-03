package nodeagent

import (
	"encoding/json"
	"net/netip"
	"testing"
	"time"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
)

func TestNetworkIntelligenceSnapshotSuppressesExpiredACK(t *testing.T) {
	s := New(Config{NetworkIntelligenceEnabled: true, DataDir: t.TempDir()})
	defer s.stopNetworkIntelligence()
	now := time.Now().UTC()
	flow := historyTestFlow(now.Add(-30*time.Second), "192.0.2.1:443", 3, 40, 7)
	flow.Binding.Address = netip.MustParseAddr("10.0.0.2")
	flow.Binding.Since = now.Add(-2 * time.Minute)
	flow.CollectorEpoch = s.networkIntelligenceTracker.Epoch()
	flow.Sequence = 1
	flow.TCPQuality.UploadACK.MeasurementAt = timePointer(now.Add(-time.Minute - time.Second))
	if err := s.networkIntelligenceTracker.Bind(flow.Binding); err != nil {
		t.Fatal(err)
	}
	if !s.networkIntelligenceTracker.Observe(flow.Observation, now) {
		t.Fatal("fixture observation refused")
	}
	var response struct {
		Flows []struct {
			Quality *ni.TCPFlowQuality `json:"tcp_quality"`
		} `json:"flows"`
	}
	if err := json.Unmarshal([]byte(s.networkIntelligenceSnapshot()), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Flows) != 1 || response.Flows[0].Quality == nil {
		t.Fatal("idle flow/counters lost")
	}
	q := response.Flows[0].Quality
	if q.UploadACK.Samples != 0 || q.UploadACK.Mean != nil || q.Retransmissions != 7 {
		t.Fatalf("publication presented old ACK RTT as live: %+v", q)
	}
}

func TestNetworkIntelligenceTCPPublicationExpiresACKWithoutTraffic(t *testing.T) {
	now := time.Now().UTC()
	for _, stamp := range []*time.Time{nil, new(time.Time), timePointer(now.Add(time.Nanosecond)), timePointer(now.Add(-time.Minute))} {
		quality := historyTestFlow(now, "192.0.2.1:443", 3, 40, 7).TCPQuality
		quality.UploadACK.MeasurementAt = stamp
		quality.DownloadACK = ni.LatencyMilliseconds{Samples: 2, Mean: quality.UploadACK.Mean, MeasurementAt: timePointer(now.Add(-time.Second))}
		got := liveNetworkTCPQuality(quality, now)
		if got.UploadACK.Samples != 0 || got.UploadACK.Mean != nil || got.UploadACK.MeasurementAt != nil {
			t.Fatal("stale ACK displayed as live", got)
		}
		if got.DownloadACK.Samples != 2 || got.DownloadACK.Mean == nil || *got.DownloadACK.Mean != 40 || got.Retransmissions != 7 {
			t.Fatal("independent leg or observed counters lost", got)
		}
		if quality.UploadACK.Samples != 3 || quality.UploadACK.Mean == nil || *quality.UploadACK.Mean != 40 {
			t.Fatal("publication mutated retained source")
		}
	}
	quality := historyTestFlow(now, "192.0.2.1:443", 3, 40, 7).TCPQuality
	if got := liveNetworkTCPQuality(quality, now); got != quality {
		t.Fatal("fresh immutable quality needlessly copied")
	}
	if liveNetworkTCPQuality(nil, now) != nil {
		t.Fatal("missing quality fabricated")
	}
}

func timePointer(at time.Time) *time.Time { return &at }
