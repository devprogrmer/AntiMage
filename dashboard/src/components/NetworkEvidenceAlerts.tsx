import { Alert, AlertIcon, Box, Heading, Stack, Text } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import type { NetworkSnapshot } from "service/networkIntelligence";

export default function NetworkEvidenceAlerts({ snapshot, nodeID }: { snapshot: NetworkSnapshot | null; nodeID: number }) {
	const { t } = useTranslation();
	const label = (key: string, fallback: string) => t(`networkIntelligence.${key}`, { defaultValue: fallback });
	const alerts = (snapshot?.alerts || []).filter(alert => alert.node_id === nodeID && Number.isFinite(Date.parse(alert.observed_at))).slice(0, 64);
	if (!alerts.length) return null;
	return <Stack as="section" aria-label={label("evidenceAlerts", "Observed network alerts")} spacing={3}>
		<Heading size="sm">{label("evidenceAlerts", "Observed network alerts")}</Heading>
		<Text fontSize="sm">{label("evidenceAlertsLimit", "Recent measured evidence, not a confirmed cause of lag. Alerts clear when observations are no longer available.")}</Text>
		{alerts.map(alert => <Alert key={`${alert.node_id}-${alert.user_id || 0}-${alert.finding.code}`} status="warning"><AlertIcon /><Box>
			<Text>{alert.user_id ? `${label("user", "User")} ${alert.user_id}` : label("node", "Node")} · {alert.finding.code} · {new Date(alert.observed_at).toLocaleString()}</Text>
			<Text>{alert.finding.evidence}</Text><Text>{alert.finding.recommendation}</Text><Text fontSize="sm">{alert.finding.confidence}</Text>
		</Box></Alert>)}
		{snapshot?.alerts_truncated && <Text>{label("evidenceAlertsTruncated", "Alert display limit reached; inspect individual users for more evidence.")}</Text>}
	</Stack>;
}
