package nodecontroller

import (
	"encoding/json"
	"testing"
)

func TestNetworkFlowScopeLegacyAndCurrentPublication(t *testing.T) {
	for _, current := range []bool{false, true} {
		snapshot := map[string]json.RawMessage{"flows": json.RawMessage(`[{"user_id":42,"destination":"192.0.2.1:443"},{"user_id":43,"destination":"198.51.100.1:443"}]`), "truncated": json.RawMessage("false")}
		if current {
			snapshot["flow_user_id_filter"] = json.RawMessage("42")
		}
		if err := scopeNetworkFlowPublication(snapshot, 42); err != nil {
			t.Fatal(err)
		}
		var flows []struct {
			User int64 `json:"user_id"`
		}
		var supported, truncated bool
		if err := json.Unmarshal(snapshot["flows"], &flows); err != nil || len(flows) != 1 || flows[0].User != 42 {
			t.Fatal(flows, err)
		}
		if json.Unmarshal(snapshot["flow_filter_applied_before_limit"], &supported) != nil || json.Unmarshal(snapshot["truncated"], &truncated) != nil || supported != current || truncated == current {
			t.Fatal("incorrect coverage claim", snapshot)
		}
	}
	for _, raw := range []string{`{}`, `[{"user_id":"invalid"}]`} {
		if err := scopeNetworkFlowPublication(map[string]json.RawMessage{"flows": json.RawMessage(raw)}, 42); err == nil {
			t.Fatal("malformed identity publication accepted")
		}
	}
}
