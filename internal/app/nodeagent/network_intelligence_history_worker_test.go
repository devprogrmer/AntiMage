package nodeagent

import (
	"context"
	"testing"
	"time"
)

func TestNetworkHistorySamplerRequiresBothFlagsAndJoins(t *testing.T) {
	for _, cfg := range []Config{{}, {NetworkIntelligenceEnabled: true}, {NetworkHistoryPersistence: true}, {NetworkIntelligenceEnabled: true, NetworkHistoryPersistence: true}} {
		cfg.DataDir = t.TempDir()
		agent := New(cfg)
		defer agent.stopNetworkIntelligence()
		ticks := make(chan time.Time)
		ctx, cancel := context.WithCancel(context.Background())
		stop := agent.startNetworkHistorySamplerWithTicks(ctx, ticks)
		if want := cfg.NetworkIntelligenceEnabled && cfg.NetworkHistoryPersistence; agent.networkHistorySampling.Load() != want {
			t.Fatalf("worker flags=%+v running=%t", cfg, agent.networkHistorySampling.Load())
		}
		cancel()
		stop()
		stop()
		if agent.networkHistorySampling.Load() {
			t.Fatal("sampler survived join")
		}
	}
}

func TestNetworkHistorySamplerKeepsUnpolledObservedUDP(t *testing.T) {
	agent := New(Config{NetworkIntelligenceEnabled: true, NetworkHistoryPersistence: true, DataDir: t.TempDir()})
	defer agent.stopNetworkIntelligence()
	now := time.Now().UTC().Add(-time.Second)
	flow := udpHistoryTestFlow(now)
	flow.Binding.Address = flow.Tuple.Source.Addr()
	flow.Binding.Generation = 1
	flow.Binding.Since = now.Add(-time.Second)
	if err := agent.networkIntelligenceTracker.Bind(flow.Binding); err != nil {
		t.Fatal(err)
	}
	flow.Observation.CollectorEpoch = agent.networkIntelligenceTracker.Epoch()
	flow.Observation.Sequence = 1
	flow.Observation.UploadPackets = 2
	if !agent.networkIntelligenceTracker.Observe(flow.Observation, time.Now().UTC()) {
		t.Fatal("UDP observation rejected")
	}
	stop := agent.startNetworkHistorySamplerWithTicks(context.Background(), make(chan time.Time))
	stop()
	// Remove live data before the first panel poll; historical measurement stays.
	agent.networkIntelligenceTracker.Unbind(flow.Binding)
	result := agent.networkIntelligenceHistory.Snapshot(nil, "new-epoch", time.Now().UTC())
	if len(result.UDPPoints) != 1 || !result.UDPPoints[0].At.Equal(now) || result.UDPPoints[0].TransactionRTT == nil || *result.UDPPoints[0].TransactionRTT != 20 {
		t.Fatalf("unpolled measurement lost: %+v", result)
	}
}
