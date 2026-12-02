package nodecontroller

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
)

type NetworkHistoryPoint struct {
	NodeID          int64     `json:"node_id"`
	UserID          int64     `json:"user_id"`
	At              time.Time `json:"at"`
	RTT             *float64  `json:"ack_rtt_ms"`
	Jitter          *float64  `json:"jitter_ms"`
	Retransmissions *int64    `json:"retransmission_delta"`
}

type NetworkHistorySource interface {
	List(context.Context, Request) (NodeListResult, error)
	NetworkIntelligence(context.Context, int64) (json.RawMessage, error)
}

// RunNetworkHistoryCollector rotates through eligible nodes on each tick and
// persists a bounded set of their most recent account samples.
func RunNetworkHistoryCollector(ctx context.Context, ticks <-chan time.Time, source NetworkHistorySource, repo *ni.HistoryRepository, clock func() time.Time) {
	offset := 0
	cursors := make(map[int64]int64)
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-ticks:
			if !ok || ctx.Err() != nil {
				return
			}
			poll, cancel := context.WithTimeout(ctx, 15*time.Second)
			nodes, err := source.List(poll, Request{})
			if err == nil {
				nodes.Nodes = slices.DeleteFunc(nodes.Nodes, func(node NodeListItem) bool {
					return node.ID <= 0 || node.Status == "disabled" || node.Status == "limited"
				})
				active := make(map[int64]bool, len(nodes.Nodes))
				for _, node := range nodes.Nodes {
					active[node.ID] = true
				}
				for id := range cursors {
					if !active[id] {
						delete(cursors, id)
					}
				}
			}
			if err == nil && len(nodes.Nodes) != 0 {
				for range min(4, len(nodes.Nodes)) {
					node := nodes.Nodes[offset%len(nodes.Nodes)]
					offset = (offset + 1) % len(nodes.Nodes)
					cursors[node.ID] = collectNetworkHistory(poll, source, repo, node.ID, cursors[node.ID], clock)
				}
			}
			cancel()
		}
	}
}

func collectNetworkHistory(ctx context.Context, source NetworkHistorySource, repo *ni.HistoryRepository, nodeID, cursor int64, clock func() time.Time) int64 {
	poll, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	raw, err := source.NetworkIntelligence(poll, nodeID)
	if err != nil {
		return cursor
	}
	var snapshot struct {
		History struct {
			Points    []NetworkHistoryPoint `json:"points"`
			UDPPoints []ni.UDPHistoryPoint  `json:"udp_points"`
		} `json:"history"`
	}
	if json.Unmarshal(raw, &snapshot) != nil || len(snapshot.History.Points)+len(snapshot.History.UDPPoints) > 128 {
		return cursor
	}
	now := clock().UTC()
	latest := make(map[int64]NetworkHistoryPoint)
	udp := make(map[int64]map[string]ni.DurableUDPQualityPoint)
	for _, p := range snapshot.History.Points {
		if p.NodeID != nodeID || p.UserID <= 0 || p.At.Before(now.Add(-time.Minute)) || p.At.After(now) {
			continue
		}
		if p.At.After(latest[p.UserID].At) {
			latest[p.UserID] = p
		}
	}
	if repo.IncludeUDP {
		for _, p := range snapshot.History.UDPPoints {
			point, valid := p.Durable(now)
			// These are buffered historical measurements, not live quality. The
			// node retains at most thirty minutes across panel polling gaps.
			if !valid || p.NodeID != nodeID || p.At.Before(now.Add(-30*time.Minute)) {
				continue
			}
			if udp[p.UserID] == nil {
				udp[p.UserID] = make(map[string]ni.DurableUDPQualityPoint)
			}
			if point.ObservedAt.After(udp[p.UserID][p.Leg].ObservedAt) {
				udp[p.UserID][p.Leg] = point
			}
		}
	}
	userSet := make(map[int64]bool, len(latest)+len(udp))
	for id := range latest {
		userSet[id] = true
	}
	for id := range udp {
		userSet[id] = true
	}
	users := make([]int64, 0, len(userSet))
	for id := range userSet {
		users = append(users, id)
	}
	slices.Sort(users)
	start, found := slices.BinarySearch(users, cursor)
	if found {
		start++
	}
	for i := range min(8, len(users)) {
		id := users[(start+i)%len(users)]
		cursor = id
		if p, exists := latest[id]; exists {
			_ = repo.Add(ctx, ni.DurableQualityPoint{
				NodeID: nodeID, UserID: p.UserID, ObservedAt: p.At,
				ACKRTTMilliseconds: p.RTT, JitterMilliseconds: p.Jitter, RetransmissionDelta: p.Retransmissions,
			}, now)
		}
		for _, leg := range []string{"upload", "download"} {
			if point, exists := udp[id][leg]; exists {
				_ = repo.AddUDP(ctx, point, now)
			}
		}
	}
	return cursor
}
