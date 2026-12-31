import { SourceStatusResponse } from 'api/collectors';

import {
	buildInstallCommands,
	formatDurationMs,
	formatMetricValue,
	formatSampleCount,
	parseTargetsInput,
	summarizeSourceScrape,
} from '../format';

describe('Collectors formatting helpers', () => {
	it('formats scrape duration, samples, and metric values', () => {
		expect(formatDurationMs(undefined)).toBe('-');
		expect(formatDurationMs(0.042)).toBe('42 ms');
		expect(formatDurationMs(1.234)).toBe('1.23 s');
		expect(formatSampleCount(420)).toBe('420');
		expect(formatSampleCount(1240.4)).toBe('1,240');
		expect(formatMetricValue(152)).toBe('152');
		expect(formatMetricValue(0.123456)).toBe('0.1235');
	});

	it('parses comma- and newline-separated targets', () => {
		expect(parseTargetsInput('api:9090, worker:9091\n  db:9187  ')).toEqual([
			'api:9090',
			'worker:9091',
			'db:9187',
		]);
	});

	it('summarizes up, down, receiving-only, and no-data statuses', () => {
		const base: SourceStatusResponse = {
			sourceId: 's1',
			jobName: 'payments',
			window: '15m',
			checkedAt: '2027-01-01T00:00:00Z',
			receivingData: false,
			targetsUp: 0,
			targetsTotal: 0,
			targets: [],
			sampleMetrics: [],
		};

		expect(summarizeSourceScrape(undefined).label).toBe('No data');
		expect(summarizeSourceScrape(base).tone).toBe('idle');

		const upSummary = summarizeSourceScrape({
			...base,
			receivingData: true,
			targetsUp: 1,
			targetsTotal: 2,
			targets: [
				{
					instance: 'a:9090',
					state: 'up',
					samplesScraped: 300,
					scrapeDurationSeconds: 0.05,
					lastScrapeAt: new Date().toISOString(),
				},
				{
					instance: 'b:9090',
					state: 'down',
					samplesScraped: 0,
					scrapeDurationSeconds: 0.12,
				},
			],
		});
		expect(upSummary.label).toBe('1/2 up');
		expect(upSummary.samples).toBe('300');
		expect(upSummary.duration).toBe('120 ms');
		expect(upSummary.tone).toBe('up');

		const downSummary = summarizeSourceScrape({
			...base,
			targetsUp: 0,
			targetsTotal: 1,
			targets: [{ instance: 'a:9090', state: 'down' }],
		});
		expect(downSummary.label).toBe('0/1 up');
		expect(downSummary.tone).toBe('down');
	});

	it('builds Docker and Helm install commands targeting the cluster OpAMP path', () => {
		const cmds = buildInstallCommands(
			'https://signoz.example.com/',
			'sgz_col_tok',
			'https://ingest.example.com:4318',
		);
		expect(cmds.docker).toContain(
			'https://signoz.example.com/api/v1/collectors/opamp',
		);
		expect(cmds.docker).toContain('SIGNOZ_CLUSTER_TOKEN="sgz_col_tok"');
		expect(cmds.docker).toContain('/etc/signoz-secrets:ro');
		expect(cmds.helm).toContain('SIGNOZ_OPAMP_ENDPOINT');
		expect(cmds.helm).toContain('sgz_col_tok');
	});
});
