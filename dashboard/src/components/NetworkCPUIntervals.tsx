import { Badge, Box, Table, TableContainer, Tbody, Td, Text, Th, Thead, Tr } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import type { NetworkSnapshot } from "service/networkIntelligence";

const percent = (value: unknown) => typeof value === "number" && Number.isFinite(value) && value >= 0 && value <= 100 ? `${value.toFixed(2)}%` : "N/A";

export default function NetworkCPUIntervals({ infrastructure }: { infrastructure: NonNullable<NetworkSnapshot["infrastructure"]> }) {
	const { t } = useTranslation();
	const label = (key: string, fallback: string) => t(`networkIntelligence.${key}`, {defaultValue:fallback});
	const validWindow = Number.isFinite(infrastructure.interval_seconds) && infrastructure.interval_seconds > 0 && infrastructure.interval_seconds <= 60 && Number.isFinite(Date.parse(infrastructure.sampled_at));
	const seen = new Set<number>();
	const cores = validWindow && Array.isArray(infrastructure.cpu_cores) ? infrastructure.cpu_cores.slice(0,128).filter(core => {
		if (!core || !Number.isSafeInteger(core.core) || core.core < 0 || core.core > 65535 || seen.has(core.core)) return false;
		seen.add(core.core); return true;
	}) : [];
	return <Box as="section" aria-label={label("cpuIntervals", "Logical CPU interval measurements")}>
		<Text fontSize="sm">{label("cpuIntervals", "Logical CPU interval measurements")}{validWindow ? ` · ${infrastructure.interval_seconds.toFixed(2)} s` : " · N/A"}</Text>
		<Text fontSize="xs">{label("cpuIntervalHelp", "Execution excludes idle, I/O wait and steal. SoftIRQ is part of execution. I/O wait is approximate kernel accounting. Missing, first or reset intervals are N/A; these values do not prove a cause of lag.")}</Text>
		{infrastructure.cpu_cores_truncated && <Badge>{label("partialRate", "Partial sample")}</Badge>}
		{cores.length === 0 ? <Text>N/A</Text> : <TableContainer><Table size="sm" aria-label={label("cpuIntervals", "Logical CPU interval measurements")}>
			<Thead><Tr><Th>CPU</Th><Th>{label("cpuExecution", "Execution")}</Th><Th>Steal</Th><Th>SoftIRQ</Th><Th>I/O Wait</Th></Tr></Thead>
			<Tbody>{cores.map(core => <Tr key={core.core}><Td>{core.core}</Td><Td>{percent(core.execution_percent)}</Td><Td>{percent(core.steal_percent)}</Td><Td>{percent(core.softirq_percent)}</Td><Td>{percent(core.iowait_percent)}</Td></Tr>)}</Tbody>
		</Table></TableContainer>}
	</Box>;
}
