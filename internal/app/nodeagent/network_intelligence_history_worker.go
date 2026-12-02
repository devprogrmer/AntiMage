package nodeagent

import (
	"context"
	"time"
)

// One bounded sampler per node preserves short exchanges while the panel rotates
// between nodes. No per-user worker, packet-path callback or active probe exists.
// Both flags are required; New alone never starts a goroutine.
func (s *Server) startNetworkHistorySampler(ctx context.Context) func() {
	if !s.cfg.NetworkIntelligenceEnabled || !s.cfg.NetworkHistoryPersistence || s.networkIntelligenceTracker == nil || s.networkIntelligenceLifecycle == nil || !s.networkIntelligenceLifecycle.Enabled() {
		return func() {}
	}
	ticker := time.NewTicker(5 * time.Second)
	stop := s.startNetworkHistorySamplerWithTicks(ctx, ticker.C)
	return func() { stop(); ticker.Stop() }
}

func (s *Server) startNetworkHistorySamplerWithTicks(ctx context.Context, ticks <-chan time.Time) func() {
	if !s.cfg.NetworkIntelligenceEnabled || !s.cfg.NetworkHistoryPersistence || s.networkIntelligenceTracker == nil || s.networkIntelligenceLifecycle == nil || !s.networkIntelligenceLifecycle.Enabled() || !s.networkHistorySampling.CompareAndSwap(false, true) {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	done, ready := make(chan struct{}), make(chan struct{})
	sample := func() {
		if ctx.Err() != nil {
			return
		}
		now := time.Now().UTC()
		s.networkIntelligenceHistory.Snapshot(s.networkIntelligenceTracker.Snapshot(now), s.networkIntelligenceTracker.Epoch(), now)
	}
	go func() {
		defer close(done)
		defer s.networkHistorySampling.Store(false)
		sample()
		close(ready)
		for {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-ticks:
				if !ok {
					return
				}
				sample()
			}
		}
	}()
	<-ready
	return func() { cancel(); <-done }
}
