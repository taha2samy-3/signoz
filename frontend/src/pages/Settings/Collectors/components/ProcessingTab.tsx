import { FormEvent, useState } from 'react';
import {
	Check,
	CircleAlert,
	Copy,
	Plus,
	Trash2,
} from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import {
	MetricPreviewResponse,
	MetricProcessingRule,
	MetricRuleType,
	MetricSample,
	previewMetricsRules,
	previewTracesRules,
	SourceStatusWindow,
	TracePreviewResponse,
	TraceProcessingRule,
	TraceRuleType,
	TraceSampleSpan,
} from 'api/collectors';
import cx from 'classnames';

import styles from '../Collectors.module.scss';

type SignalMode = 'metrics' | 'traces';

const WINDOWS: SourceStatusWindow[] = ['15m', '1h', '6h'];

const METRIC_RULE_OPTIONS: Array<{ value: MetricRuleType; label: string }> = [
	{ value: 'drop_metric', label: 'Drop metric' },
	{ value: 'keep_metric', label: 'Keep metric' },
	{ value: 'drop_label', label: 'Drop label' },
	{ value: 'keep_label', label: 'Keep label' },
	{ value: 'rename_label', label: 'Rename label' },
	{ value: 'set_label', label: 'Set label' },
];

const TRACE_RULE_OPTIONS: Array<{ value: TraceRuleType; label: string }> = [
	{ value: 'drop_span', label: 'Drop span' },
	{ value: 'keep_span', label: 'Keep span' },
	{ value: 'set_attribute', label: 'Set attribute' },
	{ value: 'remove_attribute', label: 'Remove attribute' },
	{ value: 'rename_attribute', label: 'Rename attribute' },
	{ value: 'redact_attribute', label: 'Redact attribute' },
	{ value: 'tail_sample', label: 'Tail sample' },
];

function formatLabels(labels?: Record<string, unknown>): string {
	if (!labels) {
		return '-';
	}
	const entries = Object.entries(labels);
	if (entries.length === 0) {
		return '-';
	}
	return entries.map(([k, v]) => `${k}=${JSON.stringify(v)}`).join(', ');
}

function ProcessingTab(): JSX.Element {
	const [signal, setSignal] = useState<SignalMode>('metrics');
	const [windowValue, setWindowValue] = useState<SourceStatusWindow>('15m');
	const [useCustomSamples, setUseCustomSamples] = useState(false);
	const [customSamplesJSON, setCustomSamplesJSON] = useState('');
	const [running, setRunning] = useState(false);
	const [error, setError] = useState<string | null>(null);
	const [copiedYaml, setCopiedYaml] = useState(false);

	// Metrics state
	const [metricName, setMetricName] = useState('');
	const [jobName, setJobName] = useState('');
	const [clusterName, setClusterName] = useState('');
	const [metricRules, setMetricRules] = useState<MetricProcessingRule[]>([
		{ type: 'drop_label', label: 'pod' },
	]);
	const [metricResult, setMetricResult] =
		useState<MetricPreviewResponse | null>(null);

	// Traces state
	const [serviceFilter, setServiceFilter] = useState('');
	const [spanFilter, setSpanFilter] = useState('');
	const [traceRules, setTraceRules] = useState<TraceProcessingRule[]>([
		{ type: 'drop_span', nameMatch: '/health$' },
	]);
	const [traceResult, setTraceResult] = useState<TracePreviewResponse | null>(
		null,
	);

	const handleRunPreview = async (e: FormEvent): Promise<void> => {
		e.preventDefault();
		setError(null);
		setRunning(true);
		try {
			if (signal === 'metrics') {
				let samples: MetricSample[] | undefined;
				if (useCustomSamples && customSamplesJSON.trim() !== '') {
					const parsed = JSON.parse(customSamplesJSON) as MetricSample[];
					if (!Array.isArray(parsed)) {
						throw new Error('Custom metric samples must be a JSON array.');
					}
					samples = parsed;
				}
				const res = await previewMetricsRules({
					window: windowValue,
					metricName: metricName.trim() || undefined,
					jobName: jobName.trim() || undefined,
					clusterName: clusterName.trim() || undefined,
					samples,
					rules: metricRules,
				});
				setMetricResult(res);
				if (res.error) {
					setError(res.error);
				}
			} else {
				let spans: TraceSampleSpan[] | undefined;
				if (useCustomSamples && customSamplesJSON.trim() !== '') {
					const parsed = JSON.parse(customSamplesJSON) as TraceSampleSpan[];
					if (!Array.isArray(parsed)) {
						throw new Error('Custom trace spans must be a JSON array.');
					}
					spans = parsed;
				}
				const res = await previewTracesRules({
					window: windowValue,
					service: serviceFilter.trim() || undefined,
					filter: spanFilter.trim() || undefined,
					spans,
					rules: traceRules,
				});
				setTraceResult(res);
				if (res.error) {
					setError(res.error);
				}
			}
		} catch (err) {
			setError(err instanceof Error ? err.message : 'Preview request failed.');
		} finally {
			setRunning(false);
		}
	};

	const updateMetricRule = (
		index: number,
		patch: Partial<MetricProcessingRule>,
	): void => {
		setMetricRules((prev) =>
			prev.map((item, idx) => (idx === index ? { ...item, ...patch } : item)),
		);
	};

	const updateTraceRule = (
		index: number,
		patch: Partial<TraceProcessingRule>,
	): void => {
		setTraceRules((prev) =>
			prev.map((item, idx) => (idx === index ? { ...item, ...patch } : item)),
		);
	};

	const copyYaml = (yaml: string): void => {
		void navigator.clipboard?.writeText(yaml);
		setCopiedYaml(true);
		window.setTimeout(() => setCopiedYaml(false), 1500);
	};

	const activeYaml =
		signal === 'metrics'
			? metricResult?.generatedYaml
			: traceResult?.generatedYaml;

	return (
		<section className={styles.detailPanel} data-testid="processing-tab">
			<div className={styles.toolbar}>
				<div className={styles.tabs} role="tablist" aria-label="Signal preview">
					<button
						type="button"
						role="tab"
						aria-selected={signal === 'metrics'}
						className={cx(styles.tab, signal === 'metrics' && styles.tabActive)}
						onClick={(): void => {
							setSignal('metrics');
							setError(null);
						}}
					>
						Metrics
					</button>
					<button
						type="button"
						role="tab"
						aria-selected={signal === 'traces'}
						className={cx(styles.tab, signal === 'traces' && styles.tabActive)}
						onClick={(): void => {
							setSignal('traces');
							setError(null);
						}}
					>
						Traces
					</button>
				</div>
				<a className={styles.inlineLink} href="/logs/pipelines">
					Open Logs Pipelines
				</a>
			</div>

			<form className={styles.formCard} onSubmit={handleRunPreview}>
				<div className={styles.toolbar}>
					<div className={styles.toolbarActions}>
						<div className={styles.windowGroup} role="group" aria-label="Time window">
							{WINDOWS.map((win) => (
								<button
									key={win}
									type="button"
									className={cx(
										styles.windowButton,
										windowValue === win && styles.windowButtonActive,
									)}
									onClick={(): void => setWindowValue(win)}
								>
									{win}
								</button>
							))}
						</div>
						<label className={styles.checkboxItem}>
							<input
								type="checkbox"
								checked={useCustomSamples}
								onChange={(e): void => setUseCustomSamples(e.target.checked)}
							/>
							Paste JSON samples
						</label>
					</div>
					<Button
						type="submit"
						variant="solid"
						color="primary"
						size="sm"
						disabled={running}
					>
						{running ? 'Running...' : 'Run preview'}
					</Button>
				</div>

				{!useCustomSamples && signal === 'metrics' && (
					<div className={styles.formGrid}>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="preview-metric-name">
								Metric name
							</label>
							<input
								id="preview-metric-name"
								className={styles.input}
								value={metricName}
								onChange={(e): void => setMetricName(e.target.value)}
								placeholder="http_requests_total"
							/>
						</div>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="preview-job-name">
								Job name
							</label>
							<input
								id="preview-job-name"
								className={styles.input}
								value={jobName}
								onChange={(e): void => setJobName(e.target.value)}
								placeholder="payments"
							/>
						</div>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="preview-cluster-name">
								Cluster (k8s.cluster.name)
							</label>
							<input
								id="preview-cluster-name"
								className={styles.input}
								value={clusterName}
								onChange={(e): void => setClusterName(e.target.value)}
								placeholder="prod"
							/>
						</div>
					</div>
				)}

				{!useCustomSamples && signal === 'traces' && (
					<div className={styles.formGrid}>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="preview-service">
								Service name
							</label>
							<input
								id="preview-service"
								className={styles.input}
								value={serviceFilter}
								onChange={(e): void => setServiceFilter(e.target.value)}
								placeholder="payments"
							/>
						</div>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="preview-span-filter">
								Span filter
							</label>
							<input
								id="preview-span-filter"
								className={styles.input}
								value={spanFilter}
								onChange={(e): void => setSpanFilter(e.target.value)}
								placeholder="has_error = true"
							/>
						</div>
					</div>
				)}

				{useCustomSamples && (
					<div className={styles.field}>
						<label className={styles.label} htmlFor="preview-custom-json">
							{signal === 'metrics'
								? 'Metric samples JSON array'
								: 'Trace spans JSON array'}
						</label>
						<textarea
							id="preview-custom-json"
							className={styles.textarea}
							value={customSamplesJSON}
							onChange={(e): void => setCustomSamplesJSON(e.target.value)}
							placeholder={
								signal === 'metrics'
									? '[{"name":"http_requests_total","labels":{"pod":"p1"},"value":10}]'
									: '[{"traceId":"t1","spanId":"s1","serviceName":"payments","name":"GET /health","durationMs":5,"statusCode":"OK"}]'
							}
						/>
					</div>
				)}

				<div className={styles.detailHeader}>
					<span className={styles.subHeading}>
						{signal === 'metrics' ? 'Metric rules' : 'Trace rules'}
					</span>
					<Button
						type="button"
						variant="ghost"
						color="secondary"
						size="sm"
						onClick={(): void => {
							if (signal === 'metrics') {
								setMetricRules((prev) => [
									...prev,
									{ type: 'drop_metric', match: '^debug_' },
								]);
							} else {
								setTraceRules((prev) => [
									...prev,
									{ type: 'redact_attribute', key: 'user.email' },
								]);
							}
						}}
					>
						<Plus size={12} />
						Add rule
					</Button>
				</div>

				<div className={styles.ruleList}>
					{signal === 'metrics' &&
						metricRules.map((rule, idx) => (
							<div key={idx} className={styles.ruleRow}>
								<div className={styles.field}>
									<label className={styles.label} htmlFor={`m-type-${idx}`}>
										Action
									</label>
									<select
										id={`m-type-${idx}`}
										className={styles.select}
										value={rule.type}
										onChange={(e): void =>
											updateMetricRule(idx, {
												type: e.target.value as MetricRuleType,
											})
										}
									>
										{METRIC_RULE_OPTIONS.map((opt) => (
											<option key={opt.value} value={opt.value}>
												{opt.label}
											</option>
										))}
									</select>
								</div>

								{(rule.type === 'drop_metric' ||
									rule.type === 'keep_metric' ||
									rule.type === 'set_label') && (
									<div className={styles.field}>
										<label className={styles.label} htmlFor={`m-match-${idx}`}>
											Metric regex
										</label>
										<input
											id={`m-match-${idx}`}
											className={styles.input}
											value={rule.match ?? ''}
											onChange={(e): void =>
												updateMetricRule(idx, { match: e.target.value })
											}
											placeholder="^http_"
										/>
									</div>
								)}

								{rule.type !== 'drop_metric' && rule.type !== 'keep_metric' && (
									<div className={styles.field}>
										<label className={styles.label} htmlFor={`m-label-${idx}`}>
											{rule.type === 'keep_label' ? 'Label regex' : 'Label'}
										</label>
										<input
											id={`m-label-${idx}`}
											className={styles.input}
											value={rule.label ?? ''}
											onChange={(e): void =>
												updateMetricRule(idx, { label: e.target.value })
											}
											placeholder="pod"
										/>
									</div>
								)}

								{rule.type === 'rename_label' && (
									<div className={styles.field}>
										<label className={styles.label} htmlFor={`m-target-${idx}`}>
											New label
										</label>
										<input
											id={`m-target-${idx}`}
											className={styles.input}
											value={rule.target ?? ''}
											onChange={(e): void =>
												updateMetricRule(idx, { target: e.target.value })
											}
											placeholder="instance_group"
										/>
									</div>
								)}

								{rule.type === 'set_label' && (
									<div className={styles.field}>
										<label className={styles.label} htmlFor={`m-value-${idx}`}>
											Value
										</label>
										<input
											id={`m-value-${idx}`}
											className={styles.input}
											value={rule.value ?? ''}
											onChange={(e): void =>
												updateMetricRule(idx, { value: e.target.value })
											}
											placeholder="prod"
										/>
									</div>
								)}

								<Button
									type="button"
									variant="ghost"
									color="secondary"
									size="sm"
									aria-label={`Remove rule ${idx + 1}`}
									onClick={(): void =>
										setMetricRules((prev) => prev.filter((_, i) => i !== idx))
									}
								>
									<Trash2 size={14} />
								</Button>
							</div>
						))}

					{signal === 'traces' &&
						traceRules.map((rule, idx) => (
							<div key={idx} className={styles.ruleRow}>
								<div className={styles.field}>
									<label className={styles.label} htmlFor={`t-type-${idx}`}>
										Action
									</label>
									<select
										id={`t-type-${idx}`}
										className={styles.select}
										value={rule.type}
										onChange={(e): void =>
											updateTraceRule(idx, {
												type: e.target.value as TraceRuleType,
											})
										}
									>
										{TRACE_RULE_OPTIONS.map((opt) => (
											<option key={opt.value} value={opt.value}>
												{opt.label}
											</option>
										))}
									</select>
								</div>

								{rule.type === 'tail_sample' ? (
									<>
										<div className={styles.field}>
											<label className={styles.label} htmlFor={`t-dur-${idx}`}>
												Slow threshold (ms)
											</label>
											<input
												id={`t-dur-${idx}`}
												type="number"
												className={styles.input}
												value={rule.minDurationMs ?? 0}
												onChange={(e): void =>
													updateTraceRule(idx, {
														minDurationMs: Number(e.target.value),
													})
												}
											/>
										</div>
										<div className={styles.field}>
											<label className={styles.label} htmlFor={`t-pct-${idx}`}>
												Sample %
											</label>
											<input
												id={`t-pct-${idx}`}
												type="number"
												min={0}
												max={100}
												className={styles.input}
												value={rule.samplePercent ?? 0}
												onChange={(e): void =>
													updateTraceRule(idx, {
														samplePercent: Number(e.target.value),
													})
												}
											/>
										</div>
										<label className={styles.checkboxItem}>
											<input
												type="checkbox"
												checked={Boolean(rule.keepErrors)}
												onChange={(e): void =>
													updateTraceRule(idx, { keepErrors: e.target.checked })
												}
											/>
											Keep errors
										</label>
									</>
								) : rule.type === 'drop_span' || rule.type === 'keep_span' ? (
									<>
										<div className={styles.field}>
											<label className={styles.label} htmlFor={`t-svc-${idx}`}>
												Service
											</label>
											<input
												id={`t-svc-${idx}`}
												className={styles.input}
												value={rule.service ?? ''}
												onChange={(e): void =>
													updateTraceRule(idx, { service: e.target.value })
												}
												placeholder="payments"
											/>
										</div>
										<div className={styles.field}>
											<label className={styles.label} htmlFor={`t-match-${idx}`}>
												Span name regex
											</label>
											<input
												id={`t-match-${idx}`}
												className={styles.input}
												value={rule.nameMatch ?? ''}
												onChange={(e): void =>
													updateTraceRule(idx, { nameMatch: e.target.value })
												}
												placeholder="/health$"
											/>
										</div>
									</>
								) : (
									<>
										<div className={styles.field}>
											<label className={styles.label} htmlFor={`t-key-${idx}`}>
												Attribute key
											</label>
											<input
												id={`t-key-${idx}`}
												className={styles.input}
												value={rule.key ?? ''}
												onChange={(e): void =>
													updateTraceRule(idx, { key: e.target.value })
												}
												placeholder="user.email"
											/>
										</div>
										{rule.type === 'rename_attribute' && (
											<div className={styles.field}>
												<label className={styles.label} htmlFor={`t-target-${idx}`}>
													New key
												</label>
												<input
													id={`t-target-${idx}`}
													className={styles.input}
													value={rule.target ?? ''}
													onChange={(e): void =>
														updateTraceRule(idx, { target: e.target.value })
													}
													placeholder="enduser.email"
												/>
											</div>
										)}
										{rule.type === 'set_attribute' && (
											<div className={styles.field}>
												<label className={styles.label} htmlFor={`t-val-${idx}`}>
													Value
												</label>
												<input
													id={`t-val-${idx}`}
													className={styles.input}
													value={rule.value ?? ''}
													onChange={(e): void =>
														updateTraceRule(idx, { value: e.target.value })
													}
													placeholder="prod"
												/>
											</div>
										)}
									</>
								)}

								<Button
									type="button"
									variant="ghost"
									color="secondary"
									size="sm"
									aria-label={`Remove rule ${idx + 1}`}
									onClick={(): void =>
										setTraceRules((prev) => prev.filter((_, i) => i !== idx))
									}
								>
									<Trash2 size={14} />
								</Button>
							</div>
						))}
				</div>

				{error && (
					<div className={styles.errorBox} role="alert">
						<CircleAlert size={14} />
						<span>{error}</span>
					</div>
				)}
			</form>

			{signal === 'metrics' && metricResult && (
				<div className={styles.detailPanel} data-testid="metrics-preview-result">
					<div className={styles.summaryBar}>
						{metricResult.uniqueSeriesBefore} → {metricResult.uniqueSeriesAfter}{' '}
						unique series · {metricResult.droppedCount} dropped ·{' '}
						{metricResult.reductionPercent}% reduction ({metricResult.sampleSource}{' '}
						samples)
					</div>
					{metricResult.diffs.length === 0 ? (
						<div className={styles.emptyState}>
							No metric samples matched the query. Adjust the filters or paste JSON
							samples.
						</div>
					) : (
						<div className={styles.tableWrap}>
							<table className={styles.table}>
								<thead>
									<tr>
										<th>Result</th>
										<th>Before</th>
										<th>After</th>
										<th>Changes</th>
									</tr>
								</thead>
								<tbody>
									{metricResult.diffs.map((diff, idx) => (
										<tr key={idx}>
											<td
												className={
													diff.dropped ? styles.diffDropped : styles.diffKept
												}
											>
												{diff.dropped ? 'Dropped' : 'Kept'}
											</td>
											<td className={styles.mono}>
												{diff.before.name} {'{'}
												{formatLabels(diff.before.labels)}
												{'}'}
											</td>
											<td className={styles.mono}>
												{diff.after
													? `${diff.after.name} {${formatLabels(diff.after.labels)}}`
													: '-'}
											</td>
											<td className={styles.muted}>
												{diff.changes?.join('; ') || 'No change'}
											</td>
										</tr>
									))}
								</tbody>
							</table>
						</div>
					)}
				</div>
			)}

			{signal === 'traces' && traceResult && (
				<div className={styles.detailPanel} data-testid="traces-preview-result">
					<div className={styles.summaryBar}>
						{traceResult.beforeCount} → {traceResult.afterCount} spans ·{' '}
						{traceResult.droppedCount} dropped · {traceResult.reductionPercent}%
						reduction ({traceResult.sampleSource} samples)
					</div>
					{traceResult.notes?.map((note, idx) => (
						<div key={idx} className={styles.noteBox}>
							{note}
						</div>
					))}
					{traceResult.diffs.length === 0 ? (
						<div className={styles.emptyState}>
							No trace spans matched the query. Adjust the filters or paste JSON
							samples.
						</div>
					) : (
						<div className={styles.tableWrap}>
							<table className={styles.table}>
								<thead>
									<tr>
										<th>Result</th>
										<th>Span</th>
										<th>Before attrs</th>
										<th>After attrs</th>
										<th>Reason / Changes</th>
									</tr>
								</thead>
								<tbody>
									{traceResult.diffs.map((diff, idx) => (
										<tr key={idx}>
											<td
												className={
													diff.dropped ? styles.diffDropped : styles.diffKept
												}
											>
												{diff.dropped ? 'Dropped' : 'Kept'}
											</td>
											<td className={styles.mono}>
												{diff.before.serviceName} · {diff.before.name} (
												{Math.round(diff.before.durationMs)} ms,{' '}
												{diff.before.statusCode})
											</td>
											<td className={styles.mono}>
												{formatLabels(diff.before.attributes)}
											</td>
											<td className={styles.mono}>
												{diff.after ? formatLabels(diff.after.attributes) : '-'}
											</td>
											<td className={styles.muted}>
												{[diff.reason, ...(diff.changes ?? [])]
													.filter(Boolean)
													.join('; ') || 'No change'}
											</td>
										</tr>
									))}
								</tbody>
							</table>
						</div>
					)}
				</div>
			)}

			{activeYaml && (
				<div className={styles.detailPanel}>
					<div className={styles.yamlToggleHeader}>
						<span className={styles.subHeading}>Generated collector YAML</span>
						<Button
							variant="ghost"
							color="secondary"
							size="sm"
							onClick={(): void => copyYaml(activeYaml)}
						>
							{copiedYaml ? <Check size={12} /> : <Copy size={12} />}
							{copiedYaml ? 'Copied' : 'Copy'}
						</Button>
					</div>
					<pre className={styles.codeBox}>{activeYaml}</pre>
				</div>
			)}
		</section>
	);
}

export default ProcessingTab;
