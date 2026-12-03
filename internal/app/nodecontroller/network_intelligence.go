package nodecontroller

import (
	"context"
	"encoding/json"
	"errors"
	"math"

	nodev1 "github.com/antimage/antimage/internal/proto/node/v1"
)

// NetworkIntelligence reads optional metadata without changing node runtime.
// Older agents return an empty field and remain compatible.
func (c Controller) NetworkIntelligence(ctx context.Context, nodeID int64) (json.RawMessage, error) {
	return c.NetworkIntelligenceForUser(ctx, nodeID, 0)
}

func (c Controller) NetworkIntelligenceForUser(ctx context.Context, nodeID, userID int64) (json.RawMessage, error) {
	if nodeID <= 0 || userID < 0 {
		return nil, errors.New("valid network telemetry scope required")
	}
	client, _, err := c.dial(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	res, err := client.Runtime().Metrics(ctx, &nodev1.MetricsRequest{IncludeNetworkIntelligence: true, NetworkIntelligenceUserId: userID})
	if err != nil {
		return nil, err
	}
	raw := res.GetNetworkIntelligenceJson()
	if raw == "" {
		return json.RawMessage(`{"available":false}`), nil
	}
	if len(raw) > 512*1024 || !json.Valid([]byte(raw)) {
		return nil, errors.New("invalid network intelligence snapshot")
	}
	var snapshot map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil || snapshot == nil {
		return nil, errors.New("network intelligence snapshot must be an object")
	}
	if userID > 0 {
		if err := scopeNetworkFlowPublication(snapshot, userID); err != nil {
			return nil, err
		}
	}
	if system := res.GetSystem(); system.GetMemoryTotal() > 0 {
		var cpu *float64
		if value := system.GetCpuUsagePercent(); system.GetCpuCores() > 0 && !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0 && value <= 100 {
			cpu = &value
		}
		data, err := json.Marshal(struct {
			MemoryUsed  uint64   `json:"memory_used_bytes"`
			MemoryTotal uint64   `json:"memory_total_bytes"`
			SampledAt   int64    `json:"sampled_at_unix"`
			CPU         *float64 `json:"cpu_usage_percent,omitempty"`
			Cores       int32    `json:"cpu_cores,omitempty"`
		}{system.GetMemoryUsed(), system.GetMemoryTotal(), res.GetSampledAtUnix(), cpu, system.GetCpuCores()})
		if err == nil {
			snapshot["node_resources"] = data
		}
	}
	return json.Marshal(snapshot)
}

// Old agents ignore the additive request field. Always filter their returned
// rows as well and mark incomplete coverage rather than pretending the user
// was selected before the old global cap. Node-scoped resource/history fields
// retain their existing contract; the separate history API selects an account.
func scopeNetworkFlowPublication(snapshot map[string]json.RawMessage, userID int64) error {
	var applied int64
	_ = json.Unmarshal(snapshot["flow_user_id_filter"], &applied)
	var rows []json.RawMessage
	if raw := snapshot["flows"]; len(raw) != 0 {
		if err := json.Unmarshal(raw, &rows); err != nil || len(rows) > 250 {
			return errors.New("invalid bounded network flow publication")
		}
	}
	filtered := make([]json.RawMessage, 0, len(rows))
	for _, raw := range rows {
		var identity struct {
			UserID int64 `json:"user_id"`
		}
		if err := json.Unmarshal(raw, &identity); err != nil {
			return errors.New("invalid network flow account identity")
		}
		if identity.UserID == userID {
			filtered = append(filtered, raw)
		}
	}
	snapshot["flows"], _ = json.Marshal(filtered)
	snapshot["flow_user_id_filter"], _ = json.Marshal(userID)
	snapshot["flow_filter_applied_before_limit"], _ = json.Marshal(applied == userID)
	if applied != userID {
		snapshot["truncated"] = json.RawMessage("true")
	}
	return nil
}

// ManageNetworkOptimization invokes only the additive, optional Node Agent
// operation. Older agents return UNIMPLEMENTED; callers must fail closed.
func (c Controller) ManageNetworkOptimization(ctx context.Context, request *nodev1.NetworkOptimizationRequest) (*nodev1.NetworkOptimizationResponse, error) {
	if request == nil || request.GetNodeId() <= 0 {
		return nil, errors.New("valid optimization node is required")
	}
	client, _, err := c.dial(ctx, request.GetNodeId())
	if err != nil {
		return nil, err
	}
	response, err := client.Runtime().ManageNetworkOptimization(ctx, request)
	if err != nil {
		return nil, err
	}
	if response == nil || response.GetOperationId() != request.GetOperationId() {
		return nil, errors.New("node returned an invalid optimization operation identity")
	}
	return response, nil
}
