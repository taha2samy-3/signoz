import { fireEvent, render, screen, waitFor } from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';
import { USER_ROLES } from 'types/roles';

import CollectorsPage from '../index';

jest.mock('api/collectors');

const mockApi = jest.mocked(collectorsApi);

const sampleCluster: collectorsApi.CollectorCluster = {
	id: 'c1',
	orgId: 'org1',
	name: 'prod-eu',
	dataEndpoint: 'https://ingest.example.com:4318',
	collectorCount: 2,
	connectedCount: 2,
	state: 'connected',
	lastSeenAt: new Date().toISOString(),
	createdAt: '2027-01-01T00:00:00Z',
	updatedAt: '2027-01-01T00:00:00Z',
};

const sampleSource: collectorsApi.CollectorSource = {
	id: 's1',
	orgId: 'org1',
	kind: 'prometheus',
	name: 'payments',
	enabled: true,
	spec: {
		targets: ['payments:9090'],
		metricsPath: '/metrics',
		scheme: 'https',
		scrapeInterval: '30s',
		authKind: 'bearer',
		secretName: 'payments-token',
	},
	clusterIds: ['c1'],
	yaml: 'receivers:\n  prometheus:\n    config:\n      scrape_configs: []\n',
	createdAt: '2027-01-01T00:00:00Z',
	updatedAt: '2027-01-01T00:00:00Z',
};

const sampleSecret: collectorsApi.CollectorSecret = {
	id: 'sec1',
	orgId: 'org1',
	name: 'payments-token',
	kind: 'ui',
	fileName: 'payments-token',
	filePath: '/etc/signoz-secrets/payments-token',
	hasValue: true,
	usedBy: ['payments'],
	createdAt: '2027-01-01T00:00:00Z',
	updatedAt: '2027-01-01T00:00:00Z',
};

const sampleStatus: collectorsApi.SourceStatusResponse = {
	sourceId: 's1',
	jobName: 'payments',
	window: '15m',
	checkedAt: new Date().toISOString(),
	receivingData: true,
	targetsUp: 1,
	targetsTotal: 1,
	targets: [
		{
			instance: 'payments:9090',
			state: 'up',
			up: true,
			scrapeDurationSeconds: 0.042,
			samplesScraped: 420,
			lastScrapeAt: new Date().toISOString(),
		},
	],
	sampleMetrics: [
		{
			name: 'http_requests_total',
			value: 152,
			labels: { instance: 'payments:9090', method: 'GET' },
			timestamp: new Date().toISOString(),
		},
	],
};

describe('CollectorsPage', () => {
	beforeEach(() => {
		jest.resetAllMocks();
		mockApi.listClusters.mockResolvedValue([sampleCluster]);
		mockApi.listSources.mockResolvedValue([sampleSource]);
		mockApi.listSecrets.mockResolvedValue([sampleSecret]);
		mockApi.getSourceStatus.mockResolvedValue(sampleStatus);
	});

	it('displays live Prometheus scrape status, samples, and metric values', async () => {
		render(<CollectorsPage />);

		expect(await screen.findByText('payments')).toBeInTheDocument();
		expect(await screen.findByText('1/1 up')).toBeInTheDocument();
		expect(screen.getByText('420')).toBeInTheDocument();
		expect(screen.getByText('42 ms')).toBeInTheDocument();

		fireEvent.click(screen.getByTestId('check-values-payments'));
		expect(await screen.findByText('http_requests_total')).toBeInTheDocument();
		expect(screen.getByText('152')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('button', { name: '6h' }));
		await waitFor(() => {
			expect(mockApi.getSourceStatus).toHaveBeenCalledWith('s1', '6h', undefined);
		});
	});

	it('previews Prometheus YAML without saving', async () => {
		mockApi.previewSource.mockResolvedValue({
			valid: true,
			yaml: 'receivers:\n  prometheus:\n    job_name: api\n',
		});

		render(<CollectorsPage />);
		fireEvent.click(await screen.findByTestId('add-prometheus-source-btn'));

		fireEvent.change(screen.getByLabelText('Job name'), {
			target: { value: 'api' },
		});
		fireEvent.change(
			screen.getByLabelText(/Targets/),
			{ target: { value: 'api:9090' } },
		);
		fireEvent.click(screen.getByRole('button', { name: 'Preview YAML' }));

		expect(await screen.findByText(/job_name: api/)).toBeInTheDocument();
		expect(mockApi.createSource).not.toHaveBeenCalled();
	});

	it('manages UI-encrypted secrets without exposing values and disables delete when in use', async () => {
		mockApi.replaceSecret.mockResolvedValue(sampleSecret);
		render(<CollectorsPage />, undefined, { role: USER_ROLES.ADMIN });

		fireEvent.click(await screen.findByRole('tab', { name: 'Secrets' }));
		expect(await screen.findByText('Encrypted')).toBeInTheDocument();
		expect(
			screen.getByRole('button', { name: 'Delete payments-token' }),
		).toBeDisabled();

		fireEvent.click(screen.getByRole('button', { name: 'Replace' }));
		fireEvent.change(screen.getByLabelText('New value for payments-token'), {
			target: { value: 'new-token-value' },
		});
		fireEvent.click(screen.getByRole('button', { name: 'Save' }));

		await waitFor(() => {
			expect(mockApi.replaceSecret).toHaveBeenCalledWith('sec1', 'new-token-value');
		});
		expect(screen.queryByText('new-token-value')).not.toBeInTheDocument();
	});

	it('shows newly issued cluster token once and clears it on dismiss', async () => {
		mockApi.createCluster.mockResolvedValue({
			...sampleCluster,
			id: 'c2',
			name: 'staging',
			token: 'sgz_col_once',
		});

		render(<CollectorsPage />);
		fireEvent.click(await screen.findByRole('tab', { name: 'Clusters' }));
		fireEvent.click(await screen.findByRole('button', { name: 'Add cluster' }));
		fireEvent.change(screen.getByLabelText('Cluster name'), {
			target: { value: 'staging' },
		});
		fireEvent.click(screen.getByRole('button', { name: 'Create cluster' }));

		expect(await screen.findByTestId('cluster-token-notice')).toBeInTheDocument();
		expect(screen.getByText('sgz_col_once')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('button', { name: 'Dismiss' }));
		expect(screen.queryByTestId('cluster-token-notice')).not.toBeInTheDocument();
	});

	it('applies cluster config, shows versions, and restores an earlier version', async () => {
		const v1: collectorsApi.CollectorConfigVersion = {
			id: 'v1',
			clusterId: 'c1',
			version: 1,
			yaml: 'receivers:\n  prometheus: {}\n',
			hash: 'abc123',
			state: 'applied',
			createdBy: 'admin',
			createdAt: new Date().toISOString(),
			updatedAt: new Date().toISOString(),
		};
		mockApi.applyClusterConfig.mockResolvedValue(v1);
		mockApi.listClusterVersions.mockResolvedValue([v1]);
		mockApi.restoreClusterVersion.mockResolvedValue({
			...v1,
			id: 'v2',
			version: 2,
			state: 'sent',
		});

		render(<CollectorsPage />);
		fireEvent.click(await screen.findByRole('tab', { name: 'Clusters' }));
		fireEvent.click(await screen.findByRole('button', { name: 'Apply changes' }));

		await waitFor(() => {
			expect(mockApi.applyClusterConfig).toHaveBeenCalledWith('c1');
		});
		expect(await screen.findByText('v1')).toBeInTheDocument();
		expect(screen.getByText('applied')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('button', { name: 'Restore v1' }));
		await waitFor(() => {
			expect(mockApi.restoreClusterVersion).toHaveBeenCalledWith('c1', 1);
		});
	});

	it('hides Secrets tab and skips listSecrets for non-admin viewers', async () => {
		render(<CollectorsPage />, undefined, { role: USER_ROLES.VIEWER });

		expect(await screen.findByText('payments')).toBeInTheDocument();
		expect(screen.queryByRole('tab', { name: 'Secrets' })).not.toBeInTheDocument();
		expect(mockApi.listSecrets).not.toHaveBeenCalled();
	});
});
