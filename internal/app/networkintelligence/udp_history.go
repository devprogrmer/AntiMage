package networkintelligence

import "time"

type UDPHistoryPoint struct {
	NodeID         int64     `json:"node_id"`
	UserID         int64     `json:"user_id"`
	At             time.Time `json:"at"`
	Method         string    `json:"method"`
	Leg            string    `json:"leg"`
	TransactionRTT *float64  `json:"transaction_rtt_ms"`
	Jitter         *float64  `json:"jitter_ms"`
	Samples        int64     `json:"samples"`
	PacketLoss     *float64  `json:"packet_loss"`
	Findings       []Finding `json:"findings"`
}

func (p UDPHistoryPoint) Durable(now time.Time) (DurableUDPQualityPoint, bool) {
	point := DurableUDPQualityPoint{NodeID: p.NodeID, UserID: p.UserID, Leg: p.Leg, ObservedAt: p.At, TransactionRTTMilliseconds: p.TransactionRTT, JitterMilliseconds: p.Jitter, Samples: p.Samples}
	return point, p.Method == "udp_transaction_observation" && p.PacketLoss == nil && validUDPHistoryPoint(point, now)
}

func UDPHistorySample(p DurableUDPQualityPoint) UDPHistoryPoint {
	findings := []Finding{}
	if validUDPHistoryPoint(p, p.ObservedAt) {
		findings = diagnoseUDPLeg("Aggregate validated UDP", p.Leg, LatencyMilliseconds{Samples: int(p.Samples), Mean: p.TransactionRTTMilliseconds, Jitter: p.JitterMilliseconds})
	}
	return UDPHistoryPoint{NodeID: p.NodeID, UserID: p.UserID, At: p.ObservedAt, Method: "udp_transaction_observation", Leg: p.Leg, TransactionRTT: p.TransactionRTTMilliseconds, Jitter: p.JitterMilliseconds, Samples: p.Samples, Findings: findings}
}
