package nodeagent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
)

// Poll-only identity salted by the random tracker epoch. Peer/session values
// stay local; the digest is neither persisted nor computed on the packet path.
func networkIntelligenceFlowID(epoch string, flow ni.Flow) string {
	identity := struct {
		Epoch, Interface, Session, Source, Destination, Protocol string
		Node, User, Since                                        int64
		Generation                                               uint64
	}{epoch, flow.Binding.Interface, flow.Binding.Session, flow.Tuple.Source.String(), flow.Tuple.Destination.String(), flow.Tuple.Protocol, flow.Binding.NodeID, flow.Binding.UserID, flow.Binding.Since.UnixNano(), flow.Binding.Generation}
	encoded, err := json.Marshal(identity)
	if err != nil {
		return ""
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:])
}
