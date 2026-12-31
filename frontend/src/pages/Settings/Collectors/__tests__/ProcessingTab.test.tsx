import { fireEvent, render, screen, waitFor } from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';

import ProcessingTab from '../components/ProcessingTab';

jest.mock('api/collectors');

const mockApi = jest.mocked(collectorsApi);

describe('ProcessingTab', () => {
	beforeEach(() => {
		jest.resetAllMocks();
	});

	it('previews metric rules and renders cardinality reduction summary and diff', async () => {
		mockApi.previewMetricsRules.mockResolvedValue({
			sampleSource: 'live',
			beforeCount: 4,
			afterCount: 4,
			droppedCount: 0,
			uniqueSeriesBefore: 4,
			uniqueSeriesAfter: 1,
			reductionPercent: 75,
			diffs: [
				{
					before: {
						name: 'http_requests_total',
						labels: { pod: 'p1', env: 'prod' },
						value: 10,
					},
					after: {
						name: 'http_requests_total',
						labels: { env: 'prod' },
						value: 10,
					},
					dropped: false,
					changes: ['removed label pod'],
				},
			],
			generatedYaml: 'receivers:\n  prometheus:\n    config: {}\n',
		});

		render(<ProcessingTab />);
		expect(
			screen.getByRole('link', { name: 'Open Logs Pipelines' }),
		).toHaveAttribute('href', '/logs/pipelines');

		fireEvent.change(screen.getByLabelText('Metric name'), {
			target: { value: 'http_requests_total' },
		});
		fireEvent.click(screen.getByRole('button', { name: 'Run preview' }));

		await waitFor(() => {
			expect(mockApi.previewMetricsRules).toHaveBeenCalledWith(
				expect.objectContaining({
					window: '15m',
					metricName: 'http_requests_total',
					rules: [{ type: 'drop_label', label: 'pod' }],
				}),
			);
		});

		expect(
			await screen.findByText(/4 → 1 unique series · 0 dropped · 75% reduction/),
		).toBeInTheDocument();
		expect(screen.getByText('removed label pod')).toBeInTheDocument();
		expect(screen.getByText(/receivers:/)).toBeInTheDocument();
	});

	it('previews trace rules and displays notes and dropped reasons', async () => {
		mockApi.previewTracesRules.mockResolvedValue({
			sampleSource: 'provided',
			beforeCount: 2,
			afterCount: 1,
			droppedCount: 1,
			reductionPercent: 50,
			notes: [
				'tail_sampling requires all spans of a trace to reach a single collector.',
			],
			diffs: [
				{
					before: {
						traceId: 't1',
						spanId: 's1',
						serviceName: 'payments',
						name: 'GET /health',
						durationMs: 5,
						statusCode: 'OK',
					},
					dropped: true,
					reason: 'matched drop_span rule',
				},
				{
					before: {
						traceId: 't2',
						spanId: 's2',
						serviceName: 'payments',
						name: 'POST /charge',
						durationMs: 120,
						statusCode: 'ERROR',
					},
					after: {
						traceId: 't2',
						spanId: 's2',
						serviceName: 'payments',
						name: 'POST /charge',
						durationMs: 120,
						statusCode: 'ERROR',
					},
					dropped: false,
					reason: 'kept: error span',
				},
			],
		});

		render(<ProcessingTab />);
		fireEvent.click(screen.getByRole('tab', { name: 'Traces' }));
		fireEvent.click(screen.getByLabelText('Paste JSON samples'));
		fireEvent.change(screen.getByLabelText('Trace spans JSON array'), {
			target: { value: '[{"traceId":"t1","spanId":"s1","serviceName":"payments","name":"GET /health","durationMs":5,"statusCode":"OK"}]' },
		});
		fireEvent.click(screen.getByRole('button', { name: 'Run preview' }));

		expect(
			await screen.findByText(/2 → 1 spans · 1 dropped · 50% reduction/),
		).toBeInTheDocument();
		expect(
			screen.getByText(/tail_sampling requires all spans/),
		).toBeInTheDocument();
		expect(screen.getByText('matched drop_span rule')).toBeInTheDocument();
		expect(screen.getByText('kept: error span')).toBeInTheDocument();
	});
});
