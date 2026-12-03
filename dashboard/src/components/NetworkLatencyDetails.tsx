import { Box, Table, TableContainer, Tbody, Td, Text, Th, Thead, Tr } from "@chakra-ui/react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { NetworkFlow } from "service/networkIntelligence";
import { measuredNetworkTiming as measured } from "utils/networkTiming";

const milliseconds = (value: unknown) => typeof value === "number" && Number.isFinite(value) && value >= 0 ? `${value.toFixed(1)} ms` : "N/A";

export default function NetworkLatencyDetails({ flow, observedAt }: { flow: NetworkFlow; observedAt?: string }) {
	const [open, setOpen] = useState(false);
	const { t } = useTranslation();
	const label = (key: string, fallback: string) => t(`networkIntelligence.${key}`,{defaultValue:fallback});
	const up=flow.protocol === "tcp" ? flow.tcp_quality?.upload_ack : flow.udp_quality?.upload_exchange;
	const down=flow.protocol === "tcp" ? flow.tcp_quality?.download_ack : flow.udp_quality?.download_exchange;
	if (!measured(up,observedAt) && !measured(down,observedAt)) return <Text>N/A</Text>;
	return <details open={open} onToggle={event=>setOpen(event.currentTarget.open)}>
		<summary>{label("rttDistribution", "Observed RTT distribution")}</summary>
		{open && <Box>
			<Text fontSize="xs">{flow.protocol === "tcp" ? "TCP ACK observation" : "UDP transaction observation"}{" · "}{label("notGamePing", "Not in-game ping")}</Text>
			{([ [label("exchangeDestination","Node → destination RTT"),up], [label("exchangeClient","Node → client RTT"),down] ] as const).map(([title,quality])=><Box as="section" key={title} aria-label={title}>
				<Text fontSize="sm">{title}</Text>
				{!measured(quality,observedAt) ? <Text>N/A</Text> : <>
					<Text fontSize="xs">{label("timingSamples","Samples")}: {quality.samples}</Text>
					<Text fontSize="xs" dir="ltr">{label("lastTimingSample","Last timing sample")}: {quality.measurement_at}</Text>
					<TableContainer><Table size="sm"><Thead><Tr><Th>{label("timingStatistic","Statistic")}</Th><Th>{label("observedTiming","Observed timing")}</Th></Tr></Thead>
						<Tbody>{([ ["Min",quality.min_ms], ["Mean",quality.mean_ms], ["P50",quality.p50_ms], ["P95",quality.p95_ms], ["P99",quality.p99_ms], ["Max",quality.max_ms] ] as const).map(([name,value])=><Tr key={name}><Td>{name}</Td><Td>{milliseconds(value)}</Td></Tr>)}</Tbody>
					</Table></TableContainer>
				</>}
			</Box>)}
		</Box>}
	</details>;
}
