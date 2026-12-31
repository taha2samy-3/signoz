import { SourceStatusResponse } from 'api/collectors';

export function formatRelativeTime(iso?: string): string {
	if (!iso) {
		return 'Never';
	}
	const ts = Date.parse(iso);
	if (Number.isNaN(ts)) {
		return 'Never';
	}
	const seconds = Math.max(0, Math.floor((Date.now() - ts) / 1000));
	if (seconds < 60) {
		return `${seconds}s ago`;
	}
	const minutes = Math.floor(seconds / 60);
	if (minutes < 60) {
		return `${minutes}m ago`;
	}
	const hours = Math.floor(minutes / 60);
	if (hours < 24) {
		return `${hours}h ago`;
	}
	return `${Math.floor(hours / 24)}d ago`;
}

export function formatDurationMs(seconds?: number): string {
	if (seconds === undefined || Number.isNaN(seconds)) {
		return '-';
	}
	if (seconds < 1) {
		return `${Math.round(seconds * 1000)} ms`;
	}
	return `${seconds.toFixed(2)} s`;
}

export function formatSampleCount(count?: number): string {
	if (count === undefined || Number.isNaN(count)) {
		return '-';
	}
	return Math.round(count).toLocaleString('en-US');
}

export function formatMetricValue(value: number): string {
	if (!Number.isFinite(value)) {
		return String(value);
	}
	if (Number.isInteger(value)) {
		return value.toLocaleString('en-US');
	}
	return value.toLocaleString('en-US', { maximumFractionDigits: 4 });
}

export function parseTargetsInput(raw: string): string[] {
	return raw
		.split(/[\n,]+/)
		.map((item) => item.trim())
		.filter(Boolean);
}

export function summarizeSourceScrape(status?: SourceStatusResponse): {
	label: string;
	samples: string;
	duration: string;
	lastScrape: string;
	tone: 'up' | 'down' | 'idle';
} {
	if (!status || status.targetsTotal === 0) {
		if (status && status.sampleMetrics.length > 0) {
			return {
				label: 'Receiving',
				samples: '-',
				duration: '-',
				lastScrape: formatRelativeTime(status.sampleMetrics[0].timestamp),
				tone: 'up',
			};
		}
		return {
			label: 'No data',
			samples: '-',
			duration: '-',
			lastScrape: '-',
			tone: 'idle',
		};
	}

	const totalSamples = status.targets.reduce(
		(acc, target) => acc + (target.samplesScraped ?? 0),
		0,
	);
	const hasSamples = status.targets.some(
		(target) => target.samplesScraped !== undefined,
	);
	const durations = status.targets
		.map((target) => target.scrapeDurationSeconds)
		.filter((v): v is number => v !== undefined);
	const maxDuration = durations.length > 0 ? Math.max(...durations) : undefined;
	const latestTs = status.targets
		.map((target) => target.lastScrapeAt)
		.filter((v): v is string => Boolean(v))
		.sort()
		.pop();

	return {
		label: `${status.targetsUp}/${status.targetsTotal} up`,
		samples: hasSamples ? formatSampleCount(totalSamples) : '-',
		duration: formatDurationMs(maxDuration),
		lastScrape: latestTs ? formatRelativeTime(latestTs) : '-',
		tone: status.targetsUp > 0 ? 'up' : 'down',
	};
}

export function buildInstallCommands(
	serverUrl: string,
	token: string,
	dataEndpoint: string,
): { docker: string; helm: string } {
	const opampUrl = `${serverUrl.replace(/\/$/, '')}/api/v1/collectors/opamp`;
	const docker = [
		'docker run -d --name signoz-collector \\',
		`  -e SIGNOZ_OPAMP_ENDPOINT="${opampUrl}" \\`,
		`  -e SIGNOZ_CLUSTER_TOKEN="${token}" \\`,
		dataEndpoint ? `  -e SIGNOZ_OTLP_ENDPOINT="${dataEndpoint}" \\` : null,
		'  -v signoz-secrets:/etc/signoz-secrets:ro \\',
		'  otel/opentelemetry-collector-contrib:latest',
	]
		.filter(Boolean)
		.join('\n');

	const helm = [
		'helm install signoz-collector open-telemetry/opentelemetry-collector \\',
		`  --set config.exporters.otlp.endpoint="${dataEndpoint || 'YOUR_INGEST_ENDPOINT'}" \\`,
		`  --set extraEnvs[0].name=SIGNOZ_OPAMP_ENDPOINT \\`,
		`  --set extraEnvs[0].value="${opampUrl}" \\`,
		`  --set extraEnvs[1].name=SIGNOZ_CLUSTER_TOKEN \\`,
		`  --set extraEnvs[1].value="${token}"`,
	].join('\n');

	return { docker, helm };
}
