import { expect, it } from "vitest";
import type { ACKQuality, NetworkFlow } from "service/networkIntelligence";
import { measuredNetworkTiming, networkTimingView } from "./networkTiming";

it("requires independent valid timing timestamps, not flow activity",()=>{
	const now="2026-12-03T00:00:00Z";
	const quality:ACKQuality={samples:2,measurement_at:now,mean_ms:40,p95_ms:50,jitter_ms:5};
	expect(measuredNetworkTiming(quality,now)).toBe(true);
	for(const stamp of [undefined,"invalid","2026-12-02T23:59:00Z","2026-12-03T00:00:01Z"]) expect(measuredNetworkTiming({...quality,measurement_at:stamp},now)).toBe(false);
	expect(measuredNetworkTiming(quality,undefined)).toBe(false);
	for(const mean of [0,-1,Number.NaN,Number.POSITIVE_INFINITY]) expect(measuredNetworkTiming({...quality,mean_ms:mean},now)).toBe(false);
	const flow={protocol:"tcp",observed_at:now,tcp_quality:{upload_ack:{...quality,measurement_at:undefined},download_ack:quality,observed_retransmissions:7,observed_duplicate_acks:3}} as NetworkFlow;
	const visible=networkTimingView(flow,now);
	expect(visible.tcp_quality!.upload_ack.mean_ms).toBeNull();
	expect(visible.tcp_quality!.download_ack.mean_ms).toBe(40);
	expect(visible.tcp_quality!.observed_retransmissions).toBe(7);
	expect(flow.tcp_quality!.upload_ack.mean_ms).toBe(40);
});
