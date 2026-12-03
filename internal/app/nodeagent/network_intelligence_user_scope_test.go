package nodeagent

import (
	"encoding/json"
	"net/netip"
	"strconv"
	"testing"
	"time"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
)

func TestNetworkIntelligenceUserSelectionPrecedesPublicationCap(t *testing.T) {
	s := New(Config{NetworkIntelligenceEnabled: true, DataDir: t.TempDir()})
	defer s.stopNetworkIntelligence()
	now := time.Now().UTC()
	for index, user := range []int64{42, 43} {
		binding := ni.Binding{NodeID: 7, UserID: user, Interface: "scope-fixture", Address: netip.AddrFrom4([4]byte{10, 0, 0, byte(index + 2)}), Session: "private-peer-" + strconv.FormatInt(user, 10), Generation: 1, Since: now.Add(-time.Second)}
		if err := s.networkIntelligenceTracker.Bind(binding); err != nil {
			t.Fatal(err)
		}
		count := 300
		at := now
		if user == 42 {
			count = 2
			at = now.Add(-500 * time.Millisecond)
		}
		for i := range count {
			if !s.networkIntelligenceTracker.Observe(ni.Observation{Binding: binding, CollectorEpoch: s.networkIntelligenceTracker.Epoch(), Sequence: 1, At: at, Tuple: ni.Tuple{Source: netip.AddrPortFrom(binding.Address, uint16(10000+i)), Destination: netip.MustParseAddrPort("192.0.2.1:443"), Protocol: "tcp"}}, now) {
				t.Fatal("fixture observation refused")
			}
		}
	}
	for _, tc := range []struct {
		user      int64
		want      int
		truncated bool
	}{{0, 250, true}, {42, 2, false}, {43, 250, true}, {99, 0, false}} {
		var snapshot struct {
			User      int64 `json:"flow_user_id_filter"`
			Truncated bool  `json:"truncated"`
			Flows     []struct {
				User int64 `json:"user_id"`
			} `json:"flows"`
		}
		if err := json.Unmarshal([]byte(s.networkIntelligenceSnapshotForUser(tc.user)), &snapshot); err != nil {
			t.Fatal(err)
		}
		if snapshot.User != tc.user || len(snapshot.Flows) != tc.want || snapshot.Truncated != tc.truncated {
			t.Fatalf("scope %d: %+v", tc.user, snapshot)
		}
		for _, flow := range snapshot.Flows {
			if tc.user > 0 && flow.User != tc.user {
				t.Fatal("another account entered scoped response")
			}
		}
	}
}
