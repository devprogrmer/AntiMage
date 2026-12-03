import type { NetworkFlow, NetworkSnapshot } from "service/networkIntelligence";

export type ObservedFlowRate = { upload: number; download: number };
const validID = (id: string | undefined): id is string => !!id && /^[0-9a-f]{64}$/.test(id);
const validCounter = (value: number) => Number.isSafeInteger(value) && value >= 0;
const validFlowTime = (flow: NetworkFlow, observed: number) => {
	const at = Date.parse(flow.observed_at);
	return Number.isFinite(observed) && Number.isFinite(at) && at <= observed && observed - at <= 60000;
};
const sameScope = (a: NetworkFlow, b: NetworkFlow) => a.node_id === b.node_id && a.user_id === b.user_id && a.interface === b.interface && a.source === b.source && a.destination === b.destination && a.protocol === b.protocol;

// Rates describe observed capture bytes, never billed VPN usage. Only one
// bounded pair of same-node/same-lease snapshots participates in a rate.
export function networkFlowRates(previous: NetworkSnapshot | null | undefined, current: NetworkSnapshot | null | undefined, nodeID: number): Map<string, ObservedFlowRate> {
	const rates = new Map<string, ObservedFlowRate>();
	if (!previous || !current || previous.available === false || current.available === false || !Number.isSafeInteger(nodeID) || nodeID <= 0) return rates;
	const before = Date.parse(previous.observed_at || ""); const after = Date.parse(current.observed_at || "");
	const start = previous.sample_uptime_ms; const end = current.sample_uptime_ms;
	if (typeof start !== "number" || typeof end !== "number" || !Number.isSafeInteger(start) || !Number.isSafeInteger(end) || start < 0 || end < 0) return rates;
	const seconds = (end - start) / 1000;
	if (!Number.isFinite(seconds) || seconds < 0.5 || seconds > 15) return rates;
	const baseline = new Map((previous.flows || []).slice(0, 250).filter(flow => flow.node_id === nodeID && validID(flow.flow_id) && validFlowTime(flow, before)).map(flow => [flow.flow_id!, flow]));
	for (const flow of (current.flows || []).slice(0, 250)) {
		if (flow.node_id !== nodeID || !Number.isSafeInteger(flow.user_id) || flow.user_id <= 0 || !validID(flow.flow_id)) continue;
		const old = baseline.get(flow.flow_id);
		if (!old || !sameScope(old, flow) || !validFlowTime(flow, after)) continue;
		if (![old.upload_bytes, old.download_bytes, flow.upload_bytes, flow.download_bytes].every(validCounter) || flow.upload_bytes < old.upload_bytes || flow.download_bytes < old.download_bytes) continue;
		rates.set(flow.flow_id, { upload: (flow.upload_bytes - old.upload_bytes) / seconds, download: (flow.download_bytes - old.download_bytes) / seconds });
	}
	return rates;
}

export function networkAccountRate(snapshot: NetworkSnapshot | null, rates: Map<string, ObservedFlowRate>, nodeID: number, userID: number): (ObservedFlowRate & { partial: boolean }) | undefined {
	if (!snapshot || snapshot.available === false || !Number.isSafeInteger(nodeID) || !Number.isSafeInteger(userID) || nodeID <= 0 || userID <= 0) return undefined;
	const seen = new Set<string>(); let missing = 0; let measured = 0; let upload = 0; let download = 0;
	for (const flow of (snapshot?.flows || []).slice(0, 250)) {
		if (flow.node_id !== nodeID || flow.user_id !== userID) continue;
		if (!validID(flow.flow_id)) { missing++; continue; }
		if (seen.has(flow.flow_id)) continue;
		seen.add(flow.flow_id);
		const rate = rates.get(flow.flow_id);
		if (!rate) { missing++; continue; }
		measured++; upload += rate.upload; download += rate.download;
	}
	return measured ? { upload, download, partial: !!snapshot?.truncated || missing > 0 } : undefined;
}
