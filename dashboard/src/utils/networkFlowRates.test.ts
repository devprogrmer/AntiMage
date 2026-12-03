import { describe, expect, it } from "vitest";
import type { NetworkSnapshot } from "service/networkIntelligence";
import { networkFlowRates, networkAccountRate } from "./networkFlowRates";

const id = "a".repeat(64);
const snapshot = (seconds: number, upload: number, download: number): NetworkSnapshot => ({ sample_uptime_ms: seconds * 1000, observed_at: new Date(Date.UTC(2026, 0, 1, 0, 0, seconds)).toISOString(), flows: [{ flow_id: id, node_id: 7, user_id: 42, interface: "wg-test", source: "192.0.2.1:1234", destination: "198.51.100.1:443", protocol: "tcp", upload_bytes: upload, download_bytes: download, upload_packets: 1, download_packets: 1, observed_at: new Date(Date.UTC(2026, 0, 1, 0, 0, seconds)).toISOString() }] });

describe("observed capture rates", () => {
	it("uses monotonic node time across wall-clock adjustments", () => {
		const before = snapshot(0, 100, 200); const after = snapshot(5, 200, 400);
		after.observed_at = new Date(Date.UTC(2026, 0, 1, 1)).toISOString();
		after.flows![0].observed_at = after.observed_at;
		expect(networkFlowRates(before, after, 7).get(id)).toEqual({upload:20,download:40});
		after.sample_uptime_ms = undefined;
		expect(networkFlowRates(before, after, 7).size).toBe(0);
	});
	it("rejects malformed or future baseline observations", () => {
		for (const at of ["invalid", new Date(Date.UTC(2026, 0, 1, 0, 1)).toISOString()]) {
			const before = snapshot(0, 100, 200); before.flows![0].observed_at = at;
			expect(networkFlowRates(before, snapshot(5, 200, 400), 7).size).toBe(0);
		}
	});
	it("aggregates distinct account flows only and marks missing/truncated samples", () => {
		const current = snapshot(5, 200, 400);
		const second = { ...current.flows![0], flow_id: "b".repeat(64), destination: "198.51.100.2:443" };
		current.flows!.push(second, { ...second, flow_id: "c".repeat(64), user_id: 43 }, current.flows![0]);
		const rates = new Map([[id, { upload: 20, download: 40 }], [second.flow_id, { upload: 5, download: 6 }], ["c".repeat(64), { upload: 1000, download: 1000 }]]);
		expect(networkAccountRate(current, rates, 7, 42)).toEqual({upload:25, download:46, partial:false});
		rates.delete(second.flow_id);
		expect(networkAccountRate(current, rates, 7, 42)).toEqual({upload:20, download:40, partial:true});
		current.truncated = true;
		expect(networkAccountRate(current, rates, 7, 42)?.partial).toBe(true);
		expect(networkAccountRate(current, rates, 8, 42)).toBeUndefined();
		expect(networkAccountRate(current, new Map(), 7, 42)).toBeUndefined();
	});
	it("uses counter deltas between same-node, same-lease observations", () => {
		expect(networkFlowRates(snapshot(0, 100, 200), snapshot(5, 200, 400), 7).get(id)).toEqual({ upload: 20, download: 40 });
	});
	it("keeps missing baselines, invalid windows and counter reset unavailable", () => {
		for (const [before, after] of [[null, snapshot(5, 200, 400)], [snapshot(0, 100, 200), null], [snapshot(0, 100, 200), snapshot(0, 200, 400)], [snapshot(0, 100, 200), snapshot(16, 200, 400)], [snapshot(5, 100, 200), snapshot(0, 200, 400)], [snapshot(0, 100, 200), snapshot(5, 1, 400)]]) {
			expect(networkFlowRates(before, after, 7).size).toBe(0);
		}
	});
	it("does not transfer rates across user, node, source or session changes", () => {
		const before = snapshot(0, 100, 200);
		for (const change of [{ user_id: 43 }, { user_id: Number.MAX_SAFE_INTEGER + 1 }, { node_id: 8 }, { source: "192.0.2.2:1234" }, { flow_id: "b".repeat(64) }, { flow_id: undefined }, { upload_bytes: Number.MAX_SAFE_INTEGER + 1 }]) {
			const after = snapshot(5, 200, 400); Object.assign(after.flows![0], change);
			expect(networkFlowRates(before, after, 7).size).toBe(0);
		}
	});
});
