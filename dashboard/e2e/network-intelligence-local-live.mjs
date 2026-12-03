import { chromium, expect } from "@playwright/test";

// Real local HTTP/API/mTLS Node Agent responses. No page.route or request mocks.
const origin = process.argv[2];
if (!origin || new URL(origin).hostname !== "127.0.0.1") throw new Error("Local loopback panel required");
const browser = await chromium.launch({ executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH });
try {
	const page = await browser.newPage();
	const errors = [];
	const rateSnapshots = [];
	page.on("response", async res => {
		const url = new URL(res.url());
		if (res.status() === 200 && url.pathname.endsWith("/network-intelligence/node") && !url.searchParams.has("diagnose")) {
			rateSnapshots.push(await res.json());
			if (rateSnapshots.length > 4) rateSnapshots.shift();
		}
	});
	page.on("pageerror", error => errors.push(error.message));
	await page.addInitScript(() => localStorage.setItem("i18nextLng", "en"));
	for (const suffix of ["node?node_id=7", "node?node_id=7&diagnose=true", "presence"]) {
		const res = await page.request.get(`${origin}/api/network-intelligence/${suffix}`);
		expect(res.status()).toBe(401);
	}
	const login = await page.request.post(`${origin}/api/auth/login`, {
		headers: { Origin: origin }, data: { username: "local-admin", password: "local-fixture-password" },
	});
	expect(login.status()).toBe(200);
	await page.goto(`${origin}/dashboard/network-intelligence/`);
	await expect(page.getByRole("heading", { name: "Network Intelligence" })).toBeVisible();
	const [response] = await Promise.all([
		page.waitForResponse(res => new URL(res.url()).pathname.endsWith("/network-intelligence/node") && !new URL(res.url()).searchParams.has("diagnose")),
		page.getByLabel("Node", { exact: true }).selectOption("7"),
	]);
	expect(response.status()).toBe(200);
	expect(response.headers()["cache-control"]).toContain("no-store");
	const snapshot = await response.json();
	expect(snapshot.node_resources.cpu_cores).toBeGreaterThan(0);
	expect(snapshot.node_resources.cpu_usage_percent).toBeGreaterThanOrEqual(0);
	expect(snapshot.node_resources.cpu_usage_percent).toBeLessThanOrEqual(100);
	await expect(page.getByLabel("Node CPU (reported)",{exact:true})).toHaveText(`Node CPU (reported) ${snapshot.node_resources.cpu_usage_percent.toFixed(1)}% · vCPU ${snapshot.node_resources.cpu_cores}`);
	expect(snapshot.alerts).toHaveLength(2);
	expect(snapshot.alerts.every(alert=>alert.node_id===7 && alert.user_id===42 && alert.finding.confidence==="observed")).toBe(true);
	const automaticAlerts=page.getByRole("region",{name:"Observed network alerts",exact:true});
	await expect(automaticAlerts.getByRole("alert")).toHaveCount(2);
	expect(snapshot.flows).toHaveLength(4);
	const slow = snapshot.flows.find(flow => flow.interface === "lab-session-a");
	const fast = snapshot.flows.find(flow => flow.interface === "lab-session-b" && flow.protocol === "udp");
	const unknown = snapshot.flows.find(flow => flow.interface === "lab-session-c");
	const tcp = snapshot.flows.find(flow => flow.protocol === "tcp");
	expect(slow.destination).toBe(fast.destination);
	expect(fast.destination).toBe(unknown.destination);
	for (const flow of [slow, fast]) {
		expect(flow.user_id).toBe(42);
		expect(flow.udp_quality.upload_exchange.samples).toBe(2);
		expect(flow.udp_quality.packet_loss).toBeNull();
		expect(flow.application.application).toBe("STUN connectivity checks");
		expect(flow.application.scope).toBe("protocol");
		expect(flow.upload_packets).toBe(2);
		expect(flow.download_packets).toBe(2);
	}
	expect(slow.udp_quality.upload_exchange.mean_ms).toBeGreaterThanOrEqual(250);
	expect(slow.udp_quality.upload_exchange.jitter_ms).toBeGreaterThan(30);
	expect(unknown.user_id).toBe(43);
	expect(unknown.application.application).toBe("Unknown");
	expect(unknown.udp_quality).toBeNull();
	expect(tcp.user_id).toBe(42);
	expect(tcp.tcp_quality.upload_ack.mean_ms).toBeNull();
	for (const secret of ["local-private-session", "unclassified-private-body", "private-tcp-body"]) {
		expect(JSON.stringify(snapshot)).not.toContain(secret);
	}
	const rows = page.getByRole("row");
	const slowRow = rows.filter({ hasText: slow.destination }).filter({ hasText: slow.interface });
	await expect(slowRow.getByText("lab-session-a", { exact: true })).toBeVisible();
	await expect(slowRow.getByRole("cell", { name: `${slow.udp_quality.upload_exchange.mean_ms.toFixed(1)} ms Samples: 2`, exact: true })).toBeVisible();
	await slowRow.getByText("Observed RTT distribution",{exact:true}).click();
	const timing=slowRow.getByRole("region",{name:"Node → destination RTT",exact:true});
	for(const [name,key] of [["Min","min_ms"],["Mean","mean_ms"],["P50","p50_ms"],["P95","p95_ms"],["P99","p99_ms"],["Max","max_ms"]]) {
		const actual=slow.udp_quality.upload_exchange[key];
		if(typeof actual!=="number") throw new Error(`Real UDP timing missing ${key}`);
		await expect(timing.getByRole("row").filter({has:page.getByRole("cell",{name,exact:true})}).getByRole("cell",{name:`${actual.toFixed(1)} ms`,exact:true})).toBeVisible();
	}
	await expect(timing.getByText(`Last timing sample: ${slow.udp_quality.upload_exchange.measurement_at}`,{exact:true})).toBeVisible();
	await slowRow.getByText("Detection evidence", { exact: true }).click();
	await expect(slowRow.getByText("udp-protocols-v1", { exact: true })).toBeVisible();
	await expect(rows.filter({ hasText: unknown.destination }).filter({ hasText: unknown.interface }).getByText("Unknown", { exact: true })).toBeVisible();
	await expect(rows.filter({ hasText: tcp.destination }).getByText("TCP ACK", { exact: true })).toBeVisible();
	const [historyResponse]=await Promise.all([
		page.waitForResponse(res=>new URL(res.url()).pathname.endsWith("/network-intelligence/history") && new URL(res.url()).searchParams.get("user_id")==="42"),
		page.getByLabel("History account",{exact:true}).selectOption("42"),
	]);
	expect(historyResponse.status()).toBe(200);
	const history=await historyResponse.json();expect(history.storage).toBe("durable");expect(history.udp_points).toHaveLength(1);
	const udpPoint=history.udp_points[0];expect(udpPoint.method).toBe("udp_transaction_observation");expect(udpPoint.samples).toBe(4);expect(udpPoint.packet_loss).toBeNull();
	expect(udpPoint.transaction_rtt_ms).toBeCloseTo((slow.udp_quality.upload_exchange.mean_ms+fast.udp_quality.upload_exchange.mean_ms)/2,4);
	await expect(page.getByRole("heading",{name:"Observed UDP transaction history",exact:true})).toBeVisible();
	await page.getByText("UDP observed samples",{exact:true}).click();
	const udpTable=page.getByRole("table",{name:"UDP observed samples",exact:true});
	await expect(udpTable.getByRole("cell",{name:udpPoint.transaction_rtt_ms.toFixed(1),exact:true})).toBeVisible();
	const [diagnosticResponse] = await Promise.all([
		page.waitForResponse(res => new URL(res.url()).searchParams.get("diagnose") === "true"),
		page.getByRole("button", { name: "Run network diagnostics" }).click(),
	]);
	expect(diagnosticResponse.status()).toBe(200);
	const diagnostics = await diagnosticResponse.json();
	const slowResult = diagnostics.results.find(result => result.destination === slow.destination && result.interface === slow.interface && result.protocol === "udp");
	expect(slowResult.user_id).toBe(42);
	expect(slowResult.findings.map(f => f.code)).toEqual(["high_udp_transaction_rtt", "variable_udp_transaction_rtt"]);
	for (const result of diagnostics.results.filter(result => result !== slowResult)) {
		expect(result.findings).toEqual([]);
	}
	for (const finding of slowResult.findings) {
		expect(finding.confidence).toBe("observed");
		const alert=page.getByRole("region",{name:"Diagnostic results",exact:true}).getByRole("alert").filter({hasText:finding.evidence});
		await expect(alert.getByText(finding.evidence, { exact: true })).toBeVisible();
		await expect(alert.getByText(finding.recommendation, { exact: true })).toBeVisible();
	}
	await expect(page.getByText(`${slowResult.interface} · ${slowResult.source} · udp`, { exact: true })).toHaveCount(2);
	expect(JSON.stringify(diagnostics)).not.toMatch(/packet_loss|game_server_instability|mtu_mismatch/);
	const rateSource = process.env.ANTIMAGE_NI_RATE_SOURCE;
	if (!rateSource) throw new Error("Actual local traffic source required for rate validation");
	const rateCell = page.getByRole("row").filter({has:page.getByRole("cell",{name:rateSource,exact:true})}).getByLabel("Observed upload / download rate",{exact:true});
	await expect.poll(async()=>{
		if (!(await rateCell.count())) return false;
		const text = await rateCell.innerText();
		return !text.includes("N/A") && text.split(" / ").every(part=>Number.parseFloat(part)>0);
	},{timeout:15000}).toBe(true);
	const measured = rateSnapshots.filter(s=>s.flows?.some(f=>f.source===rateSource)).slice(-2);
	expect(measured).toHaveLength(2);
	const beforeRate = measured[0].flows.find(f=>f.source===rateSource);
	const afterRate = measured[1].flows.find(f=>f.source===rateSource);
	expect(afterRate.flow_id).toMatch(/^[a-f0-9]{64}$/);
	expect(beforeRate.flow_id).toBe(afterRate.flow_id);
	const seconds=(measured[1].sample_uptime_ms-measured[0].sample_uptime_ms)/1000;
	const displayed=(await rateCell.innerText()).split(" / ").map(Number.parseFloat);
	expect(displayed[0]).toBeCloseTo((afterRate.upload_bytes-beforeRate.upload_bytes)/seconds,2);
	expect(displayed[1]).toBeCloseTo((afterRate.download_bytes-beforeRate.download_bytes)/seconds,2);
	const accountCell=page.getByRole("table",{name:"Live users",exact:true}).getByRole("row").filter({hasText:"local-multi-session"}).getByLabel("Observed account rate on node",{exact:true});
	await expect(accountCell).not.toContainText("N/A");
	expect(Number.parseFloat(await accountCell.innerText())).toBeGreaterThan(0);
	const accountSelection=page.getByLabel("Flow account ID (optional)",{exact:true});
	for (const user of [42,43,99]) {
		const [selectedResponse]=await Promise.all([
			page.waitForResponse(res=>new URL(res.url()).pathname.endsWith("/network-intelligence/node") && new URL(res.url()).searchParams.get("user_id")===String(user) && !new URL(res.url()).searchParams.has("diagnose")),
			user===42 ? page.getByRole("button",{name:"Inspect account local-multi-session",exact:true}).click() : accountSelection.fill(String(user)),
		]);
		expect(selectedResponse.status()).toBe(200);
		const selected=await selectedResponse.json();
		expect(selected.flow_user_id_filter).toBe(user);
		expect(selected.flow_filter_applied_before_limit).toBe(true);
		expect(selected.flows.every(flow=>flow.user_id===user)).toBe(true);
		if(user===42) {
			expect(selected.flows.length).toBeGreaterThanOrEqual(3);
			await expect(page.getByRole("cell",{name:unknown.source,exact:true})).toHaveCount(0);
		} else if(user===43) {
			expect(selected.flows).toHaveLength(1);
			await expect(page.getByRole("cell",{name:unknown.source,exact:true})).toBeVisible();
		} else expect(selected.flows).toHaveLength(0);
	}
	await accountSelection.fill("");
	expect(errors).toEqual([]);
	const restrictedLogin=await page.request.post(`${origin}/api/auth/login`,{headers:{Origin:origin},data:{username:"local-restricted",password:"local-fixture-password"}});
	expect(restrictedLogin.status()).toBe(200);
	for (const suffix of ["node?node_id=7", "node?node_id=7&user_id=42", "node?node_id=7&diagnose=true", "presence"]) {
		const denied=await page.request.get(`${origin}/api/network-intelligence/${suffix}`);
		expect(denied.status()).toBe(403);
		expect(await denied.text()).not.toContain(slow.destination);
	}
	console.log(JSON.stringify({ result: "PASS", transport: "real local sockets → session adapter → Node Agent → mTLS gRPC → authenticated API → browser", flows: snapshot.flows.length, users: 2, sessions: 3, mean_udp_ms: slow.udp_quality.upload_exchange.mean_ms, udp_variation_ms: slow.udp_quality.upload_exchange.jitter_ms, diagnostics: slowResult.findings.map(f => f.code), raw_capture: false, wireguard: false }));
} finally {
	await browser.close();
}
