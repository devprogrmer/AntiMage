import type { ACKQuality, NetworkFlow } from "service/networkIntelligence";

export const measuredNetworkTiming = (quality: ACKQuality | undefined, reference: string | undefined): quality is ACKQuality => {
	const at=Date.parse(quality?.measurement_at || ""); const published=Date.parse(reference || "");
	return !!quality && Number.isSafeInteger(quality.samples) && quality.samples > 0 && typeof quality.mean_ms === "number" && Number.isFinite(quality.mean_ms) && quality.mean_ms > 0 && Number.isFinite(at) && Number.isFinite(published) && at <= published && published-at < 60000;
};
const unavailable: ACKQuality = {samples:0,mean_ms:null,p95_ms:null,jitter_ms:null};

// View-only normalization also protects mixed-version/legacy responses. It
// never refreshes timing with activity time or mutates the retained snapshot.
export function networkTimingView(flow: NetworkFlow, reference?: string): NetworkFlow {
	const visible = (quality: ACKQuality) => measuredNetworkTiming(quality,reference) ? quality : unavailable;
	return {...flow,
		tcp_quality:flow.tcp_quality ? {...flow.tcp_quality,upload_ack:visible(flow.tcp_quality.upload_ack),download_ack:visible(flow.tcp_quality.download_ack)} : flow.tcp_quality,
		udp_quality:flow.udp_quality ? {...flow.udp_quality,upload_exchange:visible(flow.udp_quality.upload_exchange),download_exchange:visible(flow.udp_quality.download_exchange)} : flow.udp_quality,
	};
}
