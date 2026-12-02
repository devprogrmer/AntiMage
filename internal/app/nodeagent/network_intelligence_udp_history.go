package nodeagent

import (
	"sort"
	"time"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
)

type udpHistoryScope struct {
	node, user int64
	leg        string
}
type udpHistoryAggregate struct {
	at                     time.Time
	total, jitterTotal     float64
	samples, jitterSamples int64
}

// Caller holds networkHistorySampler.mu. Memory and publication are bounded;
// identifiers, destinations and packet data are never retained in this series.
func (s *networkHistorySampler) udpSnapshot(flows []ni.Flow, now time.Time) []ni.UDPHistoryPoint {
	s.udpLimited = false
	if s.udpLast == nil {
		s.udpLast = make(map[udpHistoryScope]time.Time)
	}
	cutoff := now.Add(-30 * time.Minute)
	for key, at := range s.udpLast {
		if !at.After(cutoff) {
			delete(s.udpLast, key)
		}
	}
	kept := s.udpPoints[:0]
	for _, point := range s.udpPoints {
		if point.At.After(cutoff) {
			kept = append(kept, point)
		}
	}
	s.udpPoints = kept
	aggregates := make(map[udpHistoryScope]*udpHistoryAggregate)
	for _, flow := range flows {
		q := flow.UDPQuality
		if flow.Tuple.Protocol != "udp" || flow.At.After(now) || !flow.At.After(now.Add(-time.Minute)) || flow.Binding.NodeID <= 0 || flow.Binding.UserID <= 0 || q == nil || q.Protocol == "source_server_query" || ni.UDPApplicationDetection(q, now).Application == "Unknown" || q.MeasurementAt == nil || q.MeasurementAt.After(q.ObservedAt) || q.MeasurementAt.After(now) || !q.MeasurementAt.After(now.Add(-time.Minute)) {
			continue
		}
		for _, leg := range []struct {
			name    string
			quality ni.LatencyMilliseconds
		}{{"upload", q.UploadExchange}, {"download", q.DownloadExchange}} {
			quality := leg.quality
			if quality.MeasurementAt == nil || quality.MeasurementAt.After(q.ObservedAt) || quality.MeasurementAt.After(now) || !quality.MeasurementAt.After(now.Add(-time.Minute)) || quality.Samples < 1 || quality.Samples > 32 || !validNetworkHistoryMilliseconds(quality.Mean) || *quality.Mean <= 0 || *quality.Mean > 10000 {
				continue
			}
			key := udpHistoryScope{flow.Binding.NodeID, flow.Binding.UserID, leg.name}
			a := aggregates[key]
			if a == nil {
				a = &udpHistoryAggregate{}
				aggregates[key] = a
			}
			if quality.MeasurementAt.After(a.at) {
				a.at = *quality.MeasurementAt
			}
			a.total += *quality.Mean * float64(quality.Samples)
			a.samples += int64(quality.Samples)
			if quality.Samples > 1 && validNetworkHistoryMilliseconds(quality.Jitter) && *quality.Jitter <= 10000 {
				a.jitterTotal += *quality.Jitter * float64(quality.Samples-1)
				a.jitterSamples += int64(quality.Samples - 1)
			}
		}
	}
	keys := make([]udpHistoryScope, 0, len(aggregates))
	for key := range aggregates {
		keys = append(keys, key)
	}
	// Admission order is stable, independent of Go map iteration.
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].node != keys[j].node {
			return keys[i].node < keys[j].node
		}
		if keys[i].user != keys[j].user {
			return keys[i].user < keys[j].user
		}
		return keys[i].leg < keys[j].leg
	})
	for _, key := range keys {
		a := aggregates[key]
		last, exists := s.udpLast[key]
		if !exists && len(s.udpLast) >= 512 {
			s.udpLimited = true
			continue
		}
		if a.samples > 131072 || (exists && a.at.Sub(last) < 5*time.Second) {
			continue
		}
		mean := a.total / float64(a.samples)
		point := ni.DurableUDPQualityPoint{NodeID: key.node, UserID: key.user, Leg: key.leg, ObservedAt: a.at, TransactionRTTMilliseconds: &mean, Samples: a.samples}
		if a.jitterSamples > 0 {
			jitter := a.jitterTotal / float64(a.jitterSamples)
			point.JitterMilliseconds = &jitter
		}
		s.udpPoints = append(s.udpPoints, ni.UDPHistorySample(point))
		s.udpLast[key] = a.at
	}
	// Preserve at most the newest 2048 aggregate samples globally.
	sort.Slice(s.udpPoints, func(i, j int) bool {
		a, b := s.udpPoints[i], s.udpPoints[j]
		if !a.At.Equal(b.At) {
			return a.At.After(b.At)
		}
		if a.NodeID != b.NodeID {
			return a.NodeID < b.NodeID
		}
		if a.UserID != b.UserID {
			return a.UserID < b.UserID
		}
		return a.Leg < b.Leg
	})
	if len(s.udpPoints) > 2048 {
		clear(s.udpPoints[2048:])
		s.udpPoints = s.udpPoints[:2048]
	}
	// Borrowed only while the caller holds mu. Snapshot copies the bounded
	// publication slice after truncation, rather than all retained samples.
	return s.udpPoints
}
