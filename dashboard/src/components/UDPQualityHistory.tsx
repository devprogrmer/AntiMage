import { Alert, AlertIcon, Box, Heading, Spinner, Table, TableContainer, Tbody, Td, Text, Th, Thead, Tr, useColorMode } from "@chakra-ui/react";
import { lazy, Suspense } from "react";
import { useTranslation } from "react-i18next";
import type { UDPHistoryPoint } from "service/networkIntelligence";

const Chart = lazy(() => import("react-apexcharts"));
const metric = (value: number | null) => value !== null && Number.isFinite(value) && value >= 0 && value <= 10000 ? value : null;
const display = (value: number | null) => metric(value) === null ? "N/A" : value?.toFixed(1);

export default function UDPQualityHistory({ points, nodeID, userID }: { points: UDPHistoryPoint[]; nodeID: number; userID: number }) {
	const { t } = useTranslation(); const { colorMode } = useColorMode();
	const label = (key: string, fallback: string) => t(`networkIntelligence.${key}`, { defaultValue: fallback });
	const samples = points.filter(point => point.node_id === nodeID && point.user_id === userID && point.method === "udp_transaction_observation" && ["upload", "download"].includes(point.leg) && Number.isFinite(Date.parse(point.at)) && Number.isInteger(point.samples) && point.samples > 0 && point.samples <= 131072).sort((a, b) => Date.parse(a.at) - Date.parse(b.at));
	if (!samples.length) return null;
	const series = [
		{ name: label("udpHistoryUpload", "UDP upload transaction RTT"), data: samples.filter(point => point.leg === "upload").map(point => ({ x: Date.parse(point.at), y: metric(point.transaction_rtt_ms) })) },
		{ name: label("udpHistoryDownload", "UDP download transaction RTT"), data: samples.filter(point => point.leg === "download").map(point => ({ x: Date.parse(point.at), y: metric(point.transaction_rtt_ms) })) },
		{ name: label("udpHistoryUploadVariation", "UDP upload RTT variation"), data: samples.filter(point => point.leg === "upload").map(point => ({ x: Date.parse(point.at), y: metric(point.jitter_ms) })) },
		{ name: label("udpHistoryDownloadVariation", "UDP download RTT variation"), data: samples.filter(point => point.leg === "download").map(point => ({ x: Date.parse(point.at), y: metric(point.jitter_ms) })) },
	];
	return <Box>
		<Heading size="sm">{label("udpHistoryTitle", "Observed UDP transaction history")}</Heading>
		<Text fontSize="sm" color="panel.textMuted">{label("udpHistoryLimit", "Weighted matched transaction timing; not in-game ping. Sample counts refer to rolling measurement windows. Packet loss: N/A.")}</Text>
		<Box minH="240px" dir="ltr" aria-label={label("udpHistoryTitle", "Observed UDP transaction history")}>
			<Suspense fallback={<Spinner size="sm" />}><Chart type="scatter" height={240} series={series} options={{ chart: { animations: { enabled: false }, toolbar: { show: false }, zoom: { enabled: false } }, theme: { mode: colorMode }, xaxis: { type: "datetime" }, yaxis: { min: 0, title: { text: "ms" } }, markers: { size: 3 }, tooltip: { x: { format: "yyyy-MM-dd HH:mm:ss" } } }} /></Suspense>
		</Box>
		<Box as="details"><Box as="summary" cursor="pointer">{label("udpHistorySamples", "UDP observed samples")}</Box>
			<TableContainer><Table size="sm" aria-label={label("udpHistorySamples", "UDP observed samples")}><Thead><Tr>
				<Th>{label("lastSeen", "Last observed")}</Th><Th>{label("udpHistoryLeg", "Request direction")}</Th><Th>UDP RTT (ms)</Th><Th>{label("exchangeVariation", "RTT variation")} (ms)</Th><Th>{label("timingSamples", "Samples")}</Th><Th>{label("loss", "Packet loss")}</Th>
			</Tr></Thead><Tbody>{samples.map(point => <Tr key={`${point.at}-${point.leg}`}>
				<Td>{new Date(point.at).toLocaleString()}</Td><Td>{point.leg === "upload" ? label("udpHistoryUpload", "UDP upload transaction RTT") : label("udpHistoryDownload", "UDP download transaction RTT")}</Td><Td>{display(point.transaction_rtt_ms)}</Td><Td>{display(point.jitter_ms)}</Td><Td>{point.samples}</Td><Td>N/A</Td>
			</Tr>)}</Tbody></Table></TableContainer>
		</Box>
		{samples.flatMap(point => (point.findings || []).map((finding, index) => <Alert key={`${point.at}-${point.leg}-${finding.code}-${index}`} status="warning"><AlertIcon /><Box><Text fontSize="sm">{new Date(point.at).toLocaleString()} · {finding.evidence}</Text><Text fontSize="sm">{finding.recommendation}</Text></Box></Alert>))}
	</Box>;
}
