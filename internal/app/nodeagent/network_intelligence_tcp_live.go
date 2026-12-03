package nodeagent

import (
	"time"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
)

// Quality windows update when packets arrive. Polling an idle flow must not
// revive an old ACK measurement. Copies affect publication only; observed
// transport counters and retained source/history are left intact.
func liveNetworkTCPQuality(quality *ni.TCPFlowQuality, now time.Time) *ni.TCPFlowQuality {
	if quality == nil {
		return nil
	}
	fresh := func(leg ni.LatencyMilliseconds) ni.LatencyMilliseconds {
		if leg.Samples <= 0 || leg.MeasurementAt == nil || leg.MeasurementAt.IsZero() || leg.MeasurementAt.After(now) || now.Sub(*leg.MeasurementAt) >= time.Minute {
			return ni.LatencyMilliseconds{}
		}
		return leg
	}
	up, down := fresh(quality.UploadACK), fresh(quality.DownloadACK)
	if up == quality.UploadACK && down == quality.DownloadACK {
		return quality
	}
	copy := *quality
	copy.UploadACK, copy.DownloadACK = up, down
	return &copy
}
