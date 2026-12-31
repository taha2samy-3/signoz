import { FormEvent, Fragment, useCallback, useEffect, useState } from 'react';
import {
	Check,
	ChevronDown,
	ChevronRight,
	CircleAlert,
	Copy,
	Plus,
	RefreshCw,
	Trash2,
} from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import {
	CollectorCluster,
	CollectorSecret,
	CollectorSource,
	createSource,
	deleteSource,
	getSourceStatus,
	previewSource,
	PrometheusAuthKind,
	SourceStatusResponse,
	SourceStatusWindow,
} from 'api/collectors';
import cx from 'classnames';

import {
	formatDurationMs,
	formatMetricValue,
	formatRelativeTime,
	formatSampleCount,
	parseTargetsInput,
	summarizeSourceScrape,
} from '../format';

import styles from '../Collectors.module.scss';

interface SourcesTabProps {
	sources: CollectorSource[];
	clusters: CollectorCluster[];
	secrets: CollectorSecret[];
	onChanged: () => Promise<void>;
}

const WINDOWS: SourceStatusWindow[] = ['15m', '1h', '6h'];

const AUTH_OPTIONS: Array<{ value: PrometheusAuthKind; label: string }> = [
	{ value: 'none', label: 'None' },
	{ value: 'bearer', label: 'Bearer token' },
	{ value: 'basic', label: 'Username and password' },
	{ value: 'oauth2', label: 'OAuth2 client secret' },
	{ value: 'mtls', label: 'Client certificate (mTLS)' },
];

function SourcesTab({
	sources,
	clusters,
	secrets,
	onChanged,
}: SourcesTabProps): JSX.Element {
	const [statusById, setStatusById] = useState<
		Record<string, SourceStatusResponse>
	>({});
	const [statusLoadingId, setStatusLoadingId] = useState<string | null>(null);
	const [expandedId, setExpandedId] = useState<string | null>(null);
	const [yamlOpenId, setYamlOpenId] = useState<string | null>(null);
	const [windowById, setWindowById] = useState<
		Record<string, SourceStatusWindow>
	>({});
	const [clusterFilterById, setClusterFilterById] = useState<
		Record<string, string>
	>({});
	const [copiedId, setCopiedId] = useState<string | null>(null);

	const [showForm, setShowForm] = useState(false);
	const [name, setName] = useState('');
	const [targetsRaw, setTargetsRaw] = useState('');
	const [metricsPath, setMetricsPath] = useState('/metrics');
	const [scheme, setScheme] = useState<'http' | 'https'>('http');
	const [scrapeInterval, setScrapeInterval] = useState('30s');
	const [authKind, setAuthKind] = useState<PrometheusAuthKind>('none');
	const [secretName, setSecretName] = useState('');
	const [username, setUsername] = useState('');
	const [clientId, setClientId] = useState('');
	const [tokenUrl, setTokenUrl] = useState('');
	const [caFile, setCaFile] = useState('');
	const [certFile, setCertFile] = useState('');
	const [keyFile, setKeyFile] = useState('');
	const [selectedClusterIds, setSelectedClusterIds] = useState<string[]>([]);
	const [previewYaml, setPreviewYaml] = useState('');
	const [formError, setFormError] = useState<string | null>(null);
	const [saving, setSaving] = useState(false);

	const checkStatus = useCallback(
		async (
			sourceId: string,
			win: SourceStatusWindow,
			cluster?: string,
		): Promise<void> => {
			setStatusLoadingId(sourceId);
			try {
				const res = await getSourceStatus(
					sourceId,
					win,
					cluster?.trim() || undefined,
				);
				setStatusById((prev) => ({ ...prev, [sourceId]: res }));
			} finally {
				setStatusLoadingId((prev) => (prev === sourceId ? null : prev));
			}
		},
		[],
	);

	useEffect(() => {
		sources.forEach((src) => {
			if (!statusById[src.id]) {
				void checkStatus(src.id, windowById[src.id] ?? '15m');
			}
		});
		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, [sources]);

	const handleToggleExpand = (sourceId: string): void => {
		if (expandedId === sourceId) {
			setExpandedId(null);
			return;
		}
		setExpandedId(sourceId);
		void checkStatus(sourceId, windowById[sourceId] ?? '15m');
	};

	const handleWindowChange = (
		sourceId: string,
		nextWindow: SourceStatusWindow,
	): void => {
		setWindowById((prev) => ({ ...prev, [sourceId]: nextWindow }));
		void checkStatus(sourceId, nextWindow, clusterFilterById[sourceId]);
	};

	const buildSpec = () => ({
		targets: parseTargetsInput(targetsRaw),
		metricsPath,
		scheme,
		scrapeInterval,
		authKind,
		secretName:
			authKind === 'bearer' || authKind === 'basic' || authKind === 'oauth2'
				? secretName
				: undefined,
		username: authKind === 'basic' ? username : undefined,
		clientId: authKind === 'oauth2' ? clientId : undefined,
		tokenUrl: authKind === 'oauth2' ? tokenUrl : undefined,
		caFile: authKind === 'mtls' && caFile ? caFile : undefined,
		certFile: authKind === 'mtls' && certFile ? certFile : undefined,
		keyFile: authKind === 'mtls' && keyFile ? keyFile : undefined,
	});

	const handlePreview = async (): Promise<void> => {
		setFormError(null);
		setPreviewYaml('');
		try {
			const res = await previewSource({
				kind: 'prometheus',
				name,
				spec: buildSpec(),
			});
			if (!res.valid) {
				setFormError(res.errors?.join('; ') ?? 'Source configuration is invalid.');
				return;
			}
			setPreviewYaml(res.yaml);
		} catch (err) {
			setFormError(err instanceof Error ? err.message : 'Preview failed.');
		}
	};

	const handleSubmit = async (e: FormEvent): Promise<void> => {
		e.preventDefault();
		setFormError(null);
		setSaving(true);
		try {
			await createSource({
				kind: 'prometheus',
				name,
				spec: buildSpec(),
				clusterIds: selectedClusterIds,
			});
			setName('');
			setTargetsRaw('');
			setPreviewYaml('');
			setSelectedClusterIds([]);
			setShowForm(false);
			await onChanged();
		} catch (err) {
			setFormError(err instanceof Error ? err.message : 'Failed to save source.');
		} finally {
			setSaving(false);
		}
	};

	const handleDelete = async (id: string): Promise<void> => {
		await deleteSource(id);
		await onChanged();
	};

	const handleCopy = (id: string, text: string): void => {
		void navigator.clipboard?.writeText(text);
		setCopiedId(id);
		window.setTimeout(() => {
			setCopiedId((prev) => (prev === id ? null : prev));
		}, 1500);
	};

	const toggleCluster = (id: string): void => {
		setSelectedClusterIds((prev) =>
			prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id],
		);
	};

	return (
		<section className={styles.detailPanel}>
			<div className={styles.toolbar}>
				<span className={styles.sectionText}>
					{sources.length} Prometheus{' '}
					{sources.length === 1 ? 'source' : 'sources'}
				</span>
				<div className={styles.toolbarActions}>
					<Button
						variant="ghost"
						color="secondary"
						size="sm"
						onClick={(): void => {
							sources.forEach((src) => {
								void checkStatus(src.id, windowById[src.id] ?? '15m');
							});
						}}
					>
						<RefreshCw size={14} />
						Refresh status
					</Button>
					<Button
						variant="solid"
						color="primary"
						size="sm"
						testId="add-prometheus-source-btn"
						onClick={(): void => setShowForm((prev) => !prev)}
					>
						<Plus size={14} />
						Add Prometheus source
					</Button>
				</div>
			</div>

			{showForm && (
				<form className={styles.formCard} onSubmit={handleSubmit}>
					<div className={styles.formGrid}>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="source-name">
								Job name
							</label>
							<input
								id="source-name"
								className={styles.input}
								value={name}
								onChange={(e): void => setName(e.target.value)}
								placeholder="payments"
								required
							/>
						</div>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="source-interval">
								Scrape interval
							</label>
							<input
								id="source-interval"
								className={styles.input}
								value={scrapeInterval}
								onChange={(e): void => setScrapeInterval(e.target.value)}
								placeholder="30s"
							/>
						</div>
						<div className={cx(styles.field, styles.fieldFull)}>
							<label className={styles.label} htmlFor="source-targets">
								Targets (host:port, one per line or comma-separated)
							</label>
							<textarea
								id="source-targets"
								className={styles.textarea}
								value={targetsRaw}
								onChange={(e): void => setTargetsRaw(e.target.value)}
								placeholder="payments.prod.svc:9090"
								required
							/>
						</div>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="source-path">
								Metrics path
							</label>
							<input
								id="source-path"
								className={styles.input}
								value={metricsPath}
								onChange={(e): void => setMetricsPath(e.target.value)}
							/>
						</div>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="source-scheme">
								Scheme
							</label>
							<select
								id="source-scheme"
								className={styles.select}
								value={scheme}
								onChange={(e): void => setScheme(e.target.value as 'http' | 'https')}
							>
								<option value="http">http</option>
								<option value="https">https</option>
							</select>
						</div>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="source-auth">
								Authentication
							</label>
							<select
								id="source-auth"
								className={styles.select}
								value={authKind}
								onChange={(e): void =>
									setAuthKind(e.target.value as PrometheusAuthKind)
								}
							>
								{AUTH_OPTIONS.map((opt) => (
									<option key={opt.value} value={opt.value}>
										{opt.label}
									</option>
								))}
							</select>
						</div>

						{(authKind === 'bearer' ||
							authKind === 'basic' ||
							authKind === 'oauth2') && (
							<div className={styles.field}>
								<label className={styles.label} htmlFor="source-secret">
									Secret
								</label>
								<select
									id="source-secret"
									className={styles.select}
									value={secretName}
									onChange={(e): void => setSecretName(e.target.value)}
									required
								>
									<option value="">Select a secret</option>
									{secrets.map((sec) => (
										<option key={sec.id} value={sec.name}>
											{sec.name} ({sec.filePath})
										</option>
									))}
								</select>
							</div>
						)}

						{authKind === 'basic' && (
							<div className={styles.field}>
								<label className={styles.label} htmlFor="source-username">
									Username
								</label>
								<input
									id="source-username"
									className={styles.input}
									value={username}
									onChange={(e): void => setUsername(e.target.value)}
									required
								/>
							</div>
						)}

						{authKind === 'oauth2' && (
							<>
								<div className={styles.field}>
									<label className={styles.label} htmlFor="source-client-id">
										Client ID
									</label>
									<input
										id="source-client-id"
										className={styles.input}
										value={clientId}
										onChange={(e): void => setClientId(e.target.value)}
										required
									/>
								</div>
								<div className={styles.field}>
									<label className={styles.label} htmlFor="source-token-url">
										Token URL
									</label>
									<input
										id="source-token-url"
										className={styles.input}
										value={tokenUrl}
										onChange={(e): void => setTokenUrl(e.target.value)}
										placeholder="https://auth.example.com/oauth/token"
										required
									/>
								</div>
							</>
						)}

						{authKind === 'mtls' && (
							<>
								<div className={styles.field}>
									<label className={styles.label} htmlFor="source-ca-file">
										CA file (/etc/signoz-secrets/...)
									</label>
									<input
										id="source-ca-file"
										className={styles.input}
										value={caFile}
										onChange={(e): void => setCaFile(e.target.value)}
										placeholder="/etc/signoz-secrets/ca.pem"
									/>
								</div>
								<div className={styles.field}>
									<label className={styles.label} htmlFor="source-cert-file">
										Client cert file
									</label>
									<input
										id="source-cert-file"
										className={styles.input}
										value={certFile}
										onChange={(e): void => setCertFile(e.target.value)}
										placeholder="/etc/signoz-secrets/client.pem"
									/>
								</div>
								<div className={styles.field}>
									<label className={styles.label} htmlFor="source-key-file">
										Client key file
									</label>
									<input
										id="source-key-file"
										className={styles.input}
										value={keyFile}
										onChange={(e): void => setKeyFile(e.target.value)}
										placeholder="/etc/signoz-secrets/client.key"
									/>
								</div>
							</>
						)}

						{clusters.length > 0 && (
							<div className={cx(styles.field, styles.fieldFull)}>
								<span className={styles.label}>Clusters</span>
								<div className={styles.checkboxList}>
									{clusters.map((cluster) => (
										<label key={cluster.id} className={styles.checkboxItem}>
											<input
												type="checkbox"
												checked={selectedClusterIds.includes(cluster.id)}
												onChange={(): void => toggleCluster(cluster.id)}
											/>
											{cluster.name}
										</label>
									))}
								</div>
							</div>
						)}
					</div>

					{formError && (
						<div className={styles.errorBox} role="alert">
							<CircleAlert size={14} />
							<span>{formError}</span>
						</div>
					)}

					{previewYaml && <pre className={styles.codeBox}>{previewYaml}</pre>}

					<div className={styles.formFooter}>
						<Button
							type="button"
							variant="ghost"
							color="secondary"
							size="sm"
							onClick={(): void => setShowForm(false)}
						>
							Cancel
						</Button>
						<Button
							type="button"
							variant="ghost"
							color="secondary"
							size="sm"
							onClick={(): void => {
								void handlePreview();
							}}
						>
							Preview YAML
						</Button>
						<Button
							type="submit"
							variant="solid"
							color="primary"
							size="sm"
							disabled={saving}
						>
							{saving ? 'Saving...' : 'Save source'}
						</Button>
					</div>
				</form>
			)}

			{sources.length === 0 ? (
				<div className={styles.emptyState}>
					No Prometheus sources configured yet. Add a source to inspect scrape health
					and live metric values.
				</div>
			) : (
				<div className={styles.tableWrap}>
					<table className={styles.table}>
						<thead>
							<tr>
								<th>Source</th>
								<th>Targets</th>
								<th>Interval</th>
								<th>Status</th>
								<th>Samples</th>
								<th>Scrape time</th>
								<th>Last data</th>
								<th>Actions</th>
							</tr>
						</thead>
						<tbody>
							{sources.map((src) => {
								const status = statusById[src.id];
								const summary = summarizeSourceScrape(status);
								const isExpanded = expandedId === src.id;
								const activeWindow = windowById[src.id] ?? '15m';
								return (
									<Fragment key={src.id}>
										<tr>
											<td>
												<button
													type="button"
													className={styles.tab}
													aria-expanded={isExpanded}
													onClick={(): void => handleToggleExpand(src.id)}
												>
													{isExpanded ? (
														<ChevronDown size={14} />
													) : (
														<ChevronRight size={14} />
													)}{' '}
													{src.name}
												</button>
											</td>
											<td className={styles.mono}>{src.spec.targets.join(', ')}</td>
											<td className={styles.mono}>{src.spec.scrapeInterval}</td>
											<td>
												<span
													className={cx(
														styles.statusBadge,
														summary.tone === 'up' && styles.statusUp,
														summary.tone === 'down' && styles.statusDown,
														summary.tone === 'idle' && styles.statusIdle,
													)}
												>
													{summary.tone === 'up' && <Check size={12} />}
													{summary.tone === 'down' && <CircleAlert size={12} />}
													{summary.label}
												</span>
											</td>
											<td className={styles.mono}>{summary.samples}</td>
											<td className={styles.mono}>{summary.duration}</td>
											<td className={styles.tabular}>{summary.lastScrape}</td>
											<td>
												<div className={styles.rowActions}>
													<Button
														variant="ghost"
														color="secondary"
														size="sm"
														testId={`check-values-${src.name}`}
														onClick={(): void => handleToggleExpand(src.id)}
													>
														{isExpanded ? 'Hide values' : 'Check values'}
													</Button>
													<Button
														variant="ghost"
														color="secondary"
														size="sm"
														onClick={(): void =>
															setYamlOpenId((prev) => (prev === src.id ? null : src.id))
														}
													>
														YAML
													</Button>
													<Button
														variant="ghost"
														color="secondary"
														size="sm"
														aria-label={`Delete ${src.name}`}
														onClick={(): void => {
															void handleDelete(src.id);
														}}
													>
														<Trash2 size={14} />
													</Button>
												</div>
											</td>
										</tr>
										{yamlOpenId === src.id && (
											<tr>
												<td colSpan={8} className={styles.detailCell}>
													<div className={styles.yamlToggleHeader}>
														<span className={styles.subHeading}>Generated YAML</span>
														<Button
															variant="ghost"
															color="secondary"
															size="sm"
															onClick={(): void => handleCopy(src.id, src.yaml)}
														>
															{copiedId === src.id ? <Check size={12} /> : <Copy size={12} />}
															{copiedId === src.id ? 'Copied' : 'Copy'}
														</Button>
													</div>
													<pre className={styles.codeBox}>{src.yaml}</pre>
												</td>
											</tr>
										)}
										{isExpanded && (
											<tr>
												<td colSpan={8} className={styles.detailCell}>
													<div
														className={styles.detailPanel}
														data-testid={`source-values-${src.name}`}
													>
														<div className={styles.detailHeader}>
															<span className={styles.sectionText}>
																{status?.receivingData
																	? `Receiving data for job "${src.name}" (${activeWindow})`
																	: `Scrape check for job "${src.name}" (${activeWindow})`}
															</span>
															<div className={styles.toolbarActions}>
																<input
																	type="text"
																	className={styles.filterInput}
																	aria-label={`Cluster filter for ${src.name}`}
																	placeholder="Filter cluster"
																	value={clusterFilterById[src.id] ?? ''}
																	onChange={(e): void =>
																		setClusterFilterById((prev) => ({
																			...prev,
																			[src.id]: e.target.value,
																		}))
																	}
																/>
																<div className={styles.windowGroup} role="group">
																	{WINDOWS.map((win) => (
																		<button
																			key={win}
																			type="button"
																			className={cx(
																				styles.windowButton,
																				activeWindow === win && styles.windowButtonActive,
																			)}
																			onClick={(): void => handleWindowChange(src.id, win)}
																		>
																			{win}
																		</button>
																	))}
																</div>
																<Button
																	variant="ghost"
																	color="secondary"
																	size="sm"
																	disabled={statusLoadingId === src.id}
																	onClick={(): void => {
																		void checkStatus(
																			src.id,
																			activeWindow,
																			clusterFilterById[src.id],
																		);
																	}}
																>
																	<RefreshCw size={12} />
																	Refresh
																</Button>
															</div>
														</div>

														{status?.error && (
															<div className={styles.errorBox} role="alert">
																<CircleAlert size={14} />
																<span>{status.error}</span>
															</div>
														)}

														{statusLoadingId === src.id && !status ? (
															<span className={styles.muted}>Checking live metrics...</span>
														) : !status ||
														  (status.targets.length === 0 &&
																status.sampleMetrics.length === 0) ? (
															<span className={styles.muted}>
																No metrics received for job &quot;{src.name}&quot; in the last{' '}
																{activeWindow}. Confirm the collector is connected and the
																target exposes {src.spec.metricsPath}.
															</span>
														) : (
															<>
																{status.targets.length > 0 && (
																	<div>
																		<h4 className={styles.subHeading}>Targets</h4>
																		<div className={styles.tableWrap}>
																			<table className={styles.table}>
																				<thead>
																					<tr>
																						{status.targets.some((t) => Boolean(t.cluster)) && (
																							<th>Cluster</th>
																						)}
																						<th>Instance</th>
																						<th>State</th>
																						<th>Samples</th>
																						<th>Duration</th>
																						<th>Last scrape</th>
																					</tr>
																				</thead>
																				<tbody>
																					{status.targets.map((target) => (
																						<tr
																							key={`${target.cluster ?? ''}:${target.instance}`}
																						>
																							{status.targets.some((t) => Boolean(t.cluster)) && (
																								<td className={styles.mono}>
																									{target.cluster || '-'}
																								</td>
																							)}
																							<td className={styles.mono}>{target.instance}</td>
																							<td>
																								<span
																									className={cx(
																										styles.statusBadge,
																										target.state === 'up' && styles.statusUp,
																										target.state === 'down' && styles.statusDown,
																										target.state === 'no_data' && styles.statusIdle,
																									)}
																								>
																									{target.state === 'up'
																										? 'Up'
																										: target.state === 'down'
																										? 'Down'
																										: 'No data'}
																								</span>
																							</td>
																							<td className={styles.mono}>
																								{formatSampleCount(target.samplesScraped)}
																							</td>
																							<td className={styles.mono}>
																								{formatDurationMs(target.scrapeDurationSeconds)}
																							</td>
																							<td className={styles.tabular}>
																								{formatRelativeTime(target.lastScrapeAt)}
																							</td>
																						</tr>
																					))}
																				</tbody>
																			</table>
																		</div>
																	</div>
																)}

																<div>
																	<h4 className={styles.subHeading}>
																		Sample metric values ({status.sampleMetrics.length})
																	</h4>
																	{status.sampleMetrics.length === 0 ? (
																		<span className={styles.muted}>
																			Scrape metadata arrived, but no non-internal metric series
																			were found in this window.
																		</span>
																	) : (
																		<div className={styles.tableWrap}>
																			<table className={styles.table}>
																				<thead>
																					<tr>
																						<th>Metric</th>
																						<th>Labels</th>
																						<th>Value</th>
																						<th>Timestamp</th>
																					</tr>
																				</thead>
																				<tbody>
																					{status.sampleMetrics.map((metric, idx) => (
																						<tr
																							key={`${metric.name}-${metric.timestamp}-${idx}`}
																						>
																							<td className={styles.mono}>{metric.name}</td>
																							<td className={styles.mono}>
																								{metric.labels
																									? Object.entries(metric.labels)
																											.map(([k, v]) => `${k}="${v}"`)
																											.join(', ')
																									: '-'}
																							</td>
																							<td className={styles.mono}>
																								{formatMetricValue(metric.value)}
																							</td>
																							<td className={styles.tabular}>
																								{formatRelativeTime(metric.timestamp)}
																							</td>
																						</tr>
																					))}
																				</tbody>
																			</table>
																		</div>
																	)}
																</div>
															</>
														)}
													</div>
												</td>
											</tr>
										)}
									</Fragment>
								);
							})}
						</tbody>
					</table>
				</div>
			)}
		</section>
	);
}

export default SourcesTab;
