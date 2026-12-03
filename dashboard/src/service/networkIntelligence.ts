import { fetch } from "./http";

export type NetworkPresence = {
	user_id: number;
	username: string;
	node_id: number;
	node_name: string;
	vpn_protocol: string;
	last_seen_at: string;
};
export type ACKQuality = {
	measurement_at?: string;
	min_ms?: number | null;
	max_ms?: number | null;
	p50_ms?: number | null;
	p99_ms?: number | null;
	samples: number;
	mean_ms: number | null;
	p95_ms: number | null;
	jitter_ms: number | null;
};
export type NetworkFlow = {
	flow_id?: string;
	user_id: number;
	node_id: number;
	interface: string;
	source: string;
	destination: string;
	protocol: string;
	upload_packets: number;
	download_packets: number;
	upload_bytes: number;
	download_bytes: number;
	observed_at: string;
	application?: { application: string; confidence: string; scope?: string; revision?: string; evidence?: string[] };
	protocol_detection?: { application: string; confidence: string; evidence?: string[] };
	udp_quality?: {
		method: string;
		protocol: string;
		observed_at: string;
		measurement_at: string | null;
		upload_exchange: ACKQuality;
		download_exchange: ACKQuality;
		packet_loss: number | null;
		limited: boolean;
		timing_unavailable_reason?: string;
	} | null;
	tcp_quality?: {
		method: string;
		upload_ack: ACKQuality;
		download_ack: ACKQuality;
		observed_retransmissions: number;
		observed_duplicate_acks: number;
	} | null;
};
export type NetworkSnapshot = {
	flow_user_id_filter?: number;
	flow_filter_applied_before_limit?: boolean;
	sample_uptime_ms?: number;
	alerts?: { node_id: number; user_id?: number; observed_at: string; finding: DiagnosticFinding }[];
	alerts_truncated?: boolean;
	node_resources?: {
		cpu_usage_percent?: number | null;
		cpu_cores?: number;
		memory_used_bytes: number;
		memory_total_bytes: number;
		sampled_at_unix: number;
	};
	infrastructure?: {
		sampled_at: string;
		interval_seconds: number;
		cpu_cores?: { core: number; execution_percent: number; steal_percent: number; softirq_percent: number; iowait_percent: number }[];
		cpu_cores_truncated?: boolean;
		interfaces: { name: string; mtu: number; oper_state?: string }[];
		counter_rates_per_second?: Record<string, number>;
	};
	available?: boolean;
	version?: number;
	observed_at?: string;
	truncated?: boolean;
	flows?: NetworkFlow[];
};
export const getNetworkPresence = (signal: AbortSignal) =>
	fetch<{ observations: NetworkPresence[]; limit: number }>(
		"/network-intelligence/presence",
		{ signal, retry: 0 },
	);
export const getNetworkSnapshot = (nodeID: number, signal: AbortSignal, userID?: number) =>
	fetch<NetworkSnapshot>("/network-intelligence/node", {
		query: { node_id: nodeID, ...(userID ? { user_id: userID } : {}) },
		signal,
		retry: 0,
	});
export type DiagnosticFinding = {
	code: string;
	severity: string;
	confidence: string;
	evidence: string;
	recommendation: string;
};

export type NetworkHistoryPoint = {
	node_id: number;
	user_id: number;
	at: string;
	method: string;
	ack_rtt_ms: number | null;
	jitter_ms: number | null;
	retransmission_delta: number | null;
	findings: DiagnosticFinding[];
};
export type NetworkHistory = {
	available: boolean;
	storage: string;
	collection: string;
	truncated: boolean;
	points: NetworkHistoryPoint[];
	udp_points?: UDPHistoryPoint[];
};

export type UDPHistoryPoint = {
	node_id: number;
	user_id: number;
	at: string;
	method: "udp_transaction_observation";
	leg: "upload" | "download";
	transaction_rtt_ms: number | null;
	jitter_ms: number | null;
	samples: number;
	packet_loss: null;
	findings: DiagnosticFinding[];
};
export const getNetworkHistory = (
	nodeID: number,
	userID: number,
	signal: AbortSignal,
) =>
	fetch<NetworkHistory>("/network-intelligence/history", {
		query: { node_id: nodeID, user_id: userID },
		signal,
		retry: 0,
	});
export const getNetworkDiagnostics = (nodeID: number, signal: AbortSignal, userID?: number) =>
	fetch<{
		results: {
			scope?: "node";
			user_id?: number;
			destination?: string;
			interface?: string;
			source?: string;
			protocol?: string;
			findings: DiagnosticFinding[];
		}[];
	}>("/network-intelligence/node", {
		query: { node_id: nodeID, diagnose: true, ...(userID ? { user_id: userID } : {}) },
		signal,
		retry: 0,
	});

export type NetworkOptimizationOperation = {
	operation_id: string;
	tcp_mss: number;
	state: string;
};

export const getNetworkOptimizations = (
	nodeID: number,
	userID: number,
	signal: AbortSignal,
) =>
	fetch<{ node_id: number; user_id: number; operations: NetworkOptimizationOperation[] }>(
		"/network-intelligence/optimization",
		{ query: { node_id: nodeID, user_id: userID }, signal, retry: 0 },
	);

export const applyNetworkTCPMSS = (
	nodeID: number,
	userID: number,
	tcpMSS: number,
) =>
	fetch<{ operation_id: string; state: string; applied: boolean }>(
		"/network-intelligence/optimization",
		{ method: "POST", body: { action: "apply_tcp_mss", node_id: nodeID, user_id: userID, tcp_mss: tcpMSS } },
	);

export const rollbackNetworkOptimization = (
	nodeID: number,
	userID: number,
	operationID: string,
) =>
	fetch<{ operation_id: string; state: string; applied: boolean }>(
		"/network-intelligence/optimization",
		{ method: "POST", body: { action: "rollback", node_id: nodeID, user_id: userID, operation_id: operationID } },
	);
