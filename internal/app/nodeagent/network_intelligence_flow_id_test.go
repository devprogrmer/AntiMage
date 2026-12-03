package nodeagent

import (
	"strings"
	"testing"
	"time"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
)

func TestNetworkIntelligenceFlowIDIsStableAndLeaseScoped(t *testing.T) {
	now := time.Now().UTC()
	flow := historyTestFlow(now, "192.0.2.1:443", 2, 40, 0)
	flow.Binding.Since = now.Add(-time.Second)
	first := networkIntelligenceFlowID("epoch-one", flow)
	if len(first) != 64 || strings.Contains(first, "private-session") {
		t.Fatal("opaque flow identity required", first)
	}
	activity := flow
	activity.At = now.Add(time.Second)
	activity.UploadBytes += 100
	if networkIntelligenceFlowID("epoch-one", activity) != first {
		t.Fatal("packet activity changed identity")
	}
	for _, change := range []func(*ni.Flow){
		func(f *ni.Flow) { f.Binding.UserID++ }, func(f *ni.Flow) { f.Binding.NodeID++ },
		func(f *ni.Flow) { f.Binding.Generation++ }, func(f *ni.Flow) { f.Binding.Session = "another-private-session" },
		func(f *ni.Flow) { f.Binding.Interface = "another-interface" }, func(f *ni.Flow) { f.Binding.Since = now },
		func(f *ni.Flow) { f.Tuple.Protocol = "udp" },
	} {
		changed := flow
		change(&changed)
		if networkIntelligenceFlowID("epoch-one", changed) == first {
			t.Fatal("different owner/session shared rate identity")
		}
	}
	if networkIntelligenceFlowID("epoch-two", flow) == first {
		t.Fatal("node restart retained identity")
	}
}
