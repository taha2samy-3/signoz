import { FormEvent, Fragment, useState } from 'react';
import {
	Check,
	CircleAlert,
	Copy,
	KeyRound,
	Plus,
	Trash2,
} from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import {
	applyClusterConfig,
	CollectorCluster,
	CollectorClusterWithToken,
	CollectorConfigVersion,
	createCluster,
	deleteCluster,
	listClusterVersions,
	restoreClusterVersion,
	rotateClusterToken,
} from 'api/collectors';
import cx from 'classnames';

import { buildInstallCommands, formatRelativeTime } from '../format';

import styles from '../Collectors.module.scss';

interface ClustersTabProps {
	clusters: CollectorCluster[];
	onChanged: () => Promise<void>;
}

function ClustersTab({ clusters, onChanged }: ClustersTabProps): JSX.Element {
	const [showForm, setShowForm] = useState(false);
	const [name, setName] = useState('');
	const [dataEndpoint, setDataEndpoint] = useState('');
	const [formError, setFormError] = useState<string | null>(null);
	const [actionError, setActionError] = useState<string | null>(null);
	const [saving, setSaving] = useState(false);
	const [issued, setIssued] = useState<CollectorClusterWithToken | null>(null);
	const [installMode, setInstallMode] = useState<'docker' | 'helm'>('docker');
	const [copied, setCopied] = useState(false);

	const [expandedId, setExpandedId] = useState<string | null>(null);
	const [versionsById, setVersionsById] = useState<
		Record<string, CollectorConfigVersion[]>
	>({});
	const [versionsLoadingId, setVersionsLoadingId] = useState<string | null>(
		null,
	);
	const [applyingId, setApplyingId] = useState<string | null>(null);
	const [restoringKey, setRestoringKey] = useState<string | null>(null);
	const [openYamlId, setOpenYamlId] = useState<string | null>(null);

	const loadVersions = async (clusterId: string): Promise<void> => {
		setVersionsLoadingId(clusterId);
		try {
			const list = await listClusterVersions(clusterId);
			setVersionsById((prev) => ({ ...prev, [clusterId]: list ?? [] }));
		} catch (err) {
			setActionError(
				err instanceof Error ? err.message : 'Failed to load config versions.',
			);
		} finally {
			setVersionsLoadingId((prev) => (prev === clusterId ? null : prev));
		}
	};

	const handleToggleVersions = (clusterId: string): void => {
		if (expandedId === clusterId) {
			setExpandedId(null);
			return;
		}
		setExpandedId(clusterId);
		void loadVersions(clusterId);
	};

	const handleApply = async (clusterId: string): Promise<void> => {
		setActionError(null);
		setApplyingId(clusterId);
		try {
			await applyClusterConfig(clusterId);
			setExpandedId(clusterId);
			await loadVersions(clusterId);
			await onChanged();
		} catch (err) {
			setActionError(
				err instanceof Error ? err.message : 'Failed to apply configuration.',
			);
		} finally {
			setApplyingId((prev) => (prev === clusterId ? null : prev));
		}
	};

	const handleRestore = async (
		clusterId: string,
		version: number,
	): Promise<void> => {
		setActionError(null);
		const key = `${clusterId}:${version}`;
		setRestoringKey(key);
		try {
			await restoreClusterVersion(clusterId, version);
			await loadVersions(clusterId);
			await onChanged();
		} catch (err) {
			setActionError(
				err instanceof Error ? err.message : 'Failed to restore version.',
			);
		} finally {
			setRestoringKey((prev) => (prev === key ? null : prev));
		}
	};

	const handleCreate = async (e: FormEvent): Promise<void> => {
		e.preventDefault();
		setFormError(null);
		setSaving(true);
		try {
			const created = await createCluster({ name, dataEndpoint });
			setIssued(created);
			setName('');
			setDataEndpoint('');
			setShowForm(false);
			await onChanged();
		} catch (err) {
			setFormError(
				err instanceof Error ? err.message : 'Failed to create cluster.',
			);
		} finally {
			setSaving(false);
		}
	};

	const handleRotate = async (id: string): Promise<void> => {
		const rotated = await rotateClusterToken(id);
		setIssued(rotated);
		await onChanged();
	};

	const handleDelete = async (id: string): Promise<void> => {
		await deleteCluster(id);
		if (issued?.id === id) {
			setIssued(null);
		}
		if (expandedId === id) {
			setExpandedId(null);
		}
		await onChanged();
	};

	const copyText = (text: string): void => {
		void navigator.clipboard?.writeText(text);
		setCopied(true);
		window.setTimeout(() => setCopied(false), 1500);
	};

	const commands =
		issued && typeof window !== 'undefined'
			? buildInstallCommands(
					window.location.origin,
					issued.token,
					issued.dataEndpoint,
			  )
			: null;

	return (
		<section className={styles.detailPanel}>
			<div className={styles.toolbar}>
				<span className={styles.sectionText}>
					{clusters.length} {clusters.length === 1 ? 'cluster' : 'clusters'}
				</span>
				<Button
					variant="solid"
					color="primary"
					size="sm"
					onClick={(): void => setShowForm((prev) => !prev)}
				>
					<Plus size={14} />
					Add cluster
				</Button>
			</div>

			{actionError && (
				<div className={styles.errorBox} role="alert">
					<CircleAlert size={14} />
					<span>{actionError}</span>
				</div>
			)}

			{issued && commands && (
				<div className={styles.tokenNotice} data-testid="cluster-token-notice">
					<div className={styles.detailHeader}>
						<strong className={styles.label}>
							Token for &quot;{issued.name}&quot; (shown once)
						</strong>
						<Button
							variant="ghost"
							color="secondary"
							size="sm"
							onClick={(): void => setIssued(null)}
						>
							Dismiss
						</Button>
					</div>
					<pre className={styles.codeBox}>{issued.token}</pre>
					<div className={styles.tabs}>
						<button
							type="button"
							className={cx(
								styles.tab,
								installMode === 'docker' && styles.tabActive,
							)}
							onClick={(): void => setInstallMode('docker')}
						>
							Docker
						</button>
						<button
							type="button"
							className={cx(styles.tab, installMode === 'helm' && styles.tabActive)}
							onClick={(): void => setInstallMode('helm')}
						>
							Helm
						</button>
					</div>
					<pre className={styles.codeBox}>
						{installMode === 'docker' ? commands.docker : commands.helm}
					</pre>
					<div className={styles.formFooter}>
						<Button
							variant="ghost"
							color="secondary"
							size="sm"
							onClick={(): void =>
								copyText(installMode === 'docker' ? commands.docker : commands.helm)
							}
						>
							{copied ? <Check size={12} /> : <Copy size={12} />}
							{copied ? 'Copied command' : 'Copy command'}
						</Button>
					</div>
				</div>
			)}

			{showForm && (
				<form className={styles.formCard} onSubmit={handleCreate}>
					<div className={styles.formGrid}>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="cluster-name">
								Cluster name
							</label>
							<input
								id="cluster-name"
								className={styles.input}
								value={name}
								onChange={(e): void => setName(e.target.value)}
								placeholder="production"
								required
							/>
						</div>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="cluster-endpoint">
								OTLP data endpoint
							</label>
							<input
								id="cluster-endpoint"
								className={styles.input}
								value={dataEndpoint}
								onChange={(e): void => setDataEndpoint(e.target.value)}
								placeholder="https://ingest.example.com:4318"
							/>
						</div>
					</div>
					{formError && (
						<div className={styles.errorBox} role="alert">
							<CircleAlert size={14} />
							<span>{formError}</span>
						</div>
					)}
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
							type="submit"
							variant="solid"
							color="primary"
							size="sm"
							disabled={saving}
						>
							{saving ? 'Creating...' : 'Create cluster'}
						</Button>
					</div>
				</form>
			)}

			{clusters.length === 0 ? (
				<div className={styles.emptyState}>
					No clusters registered yet. Add a cluster to generate its OpAMP token and
					install command.
				</div>
			) : (
				<div className={styles.tableWrap}>
					<table className={styles.table}>
						<thead>
							<tr>
								<th>Cluster</th>
								<th>Collectors</th>
								<th>State</th>
								<th>Data endpoint</th>
								<th>Last contact</th>
								<th>Actions</th>
							</tr>
						</thead>
						<tbody>
							{clusters.map((cluster) => {
								const isExpanded = expandedId === cluster.id;
								const versions = versionsById[cluster.id] ?? [];
								return (
									<Fragment key={cluster.id}>
										<tr>
											<td>{cluster.name}</td>
											<td className={styles.mono}>
												{cluster.connectedCount}/{cluster.collectorCount}
											</td>
											<td>
												<span
													className={cx(
														styles.statusBadge,
														cluster.state === 'connected' && styles.statusUp,
														cluster.state === 'error' && styles.statusDown,
														cluster.state === 'disconnected' && styles.statusIdle,
													)}
												>
													{cluster.state === 'connected'
														? 'Connected'
														: cluster.state === 'error'
														? 'Error'
														: 'Disconnected'}
												</span>
											</td>
											<td className={styles.mono}>{cluster.dataEndpoint || '-'}</td>
											<td className={styles.tabular}>
												{formatRelativeTime(cluster.lastSeenAt)}
											</td>
											<td>
												<div className={styles.rowActions}>
													<Button
														variant="solid"
														color="primary"
														size="sm"
														disabled={applyingId === cluster.id}
														onClick={(): void => {
															void handleApply(cluster.id);
														}}
													>
														{applyingId === cluster.id
															? 'Applying...'
															: 'Apply changes'}
													</Button>
													<Button
														variant="ghost"
														color="secondary"
														size="sm"
														onClick={(): void => handleToggleVersions(cluster.id)}
													>
														{isExpanded ? 'Hide versions' : 'Versions'}
													</Button>
													<Button
														variant="ghost"
														color="secondary"
														size="sm"
														onClick={(): void => {
															void handleRotate(cluster.id);
														}}
													>
														<KeyRound size={12} />
														Rotate token
													</Button>
													<Button
														variant="ghost"
														color="secondary"
														size="sm"
														aria-label={`Delete ${cluster.name}`}
														onClick={(): void => {
															void handleDelete(cluster.id);
														}}
													>
														<Trash2 size={14} />
													</Button>
												</div>
											</td>
										</tr>
										{isExpanded && (
											<tr>
												<td colSpan={6} className={styles.detailCell}>
													<div
														className={styles.detailPanel}
														data-testid={`cluster-versions-${cluster.name}`}
													>
														<h4 className={styles.subHeading}>
															Configuration versions for {cluster.name}
														</h4>
														{versionsLoadingId === cluster.id && versions.length === 0 ? (
															<span className={styles.muted}>Loading versions...</span>
														) : versions.length === 0 ? (
															<span className={styles.muted}>
																No versions applied yet. Click &quot;Apply changes&quot; to
																build and send the current enabled sources.
															</span>
														) : (
															<div className={styles.tableWrap}>
																<table className={styles.table}>
																	<thead>
																		<tr>
																			<th>Version</th>
																			<th>State</th>
																			<th>Created by</th>
																			<th>Created</th>
																			<th>Actions</th>
																		</tr>
																	</thead>
																	<tbody>
																		{versions.map((ver) => {
																			const rKey = `${cluster.id}:${ver.version}`;
																			return (
																				<Fragment key={ver.id}>
																					<tr>
																						<td className={styles.mono}>v{ver.version}</td>
																						<td>
																							<span
																								className={cx(
																									styles.statusBadge,
																									ver.state === 'applied' && styles.statusUp,
																									ver.state === 'failed' && styles.statusDown,
																									(ver.state === 'pending' ||
																										ver.state === 'sent') &&
																										styles.statusIdle,
																								)}
																							>
																								{ver.state}
																							</span>
																						</td>
																						<td className={styles.mono}>
																							{ver.createdBy || '-'}
																						</td>
																						<td className={styles.tabular}>
																							{formatRelativeTime(ver.createdAt)}
																						</td>
																						<td>
																							<div className={styles.rowActions}>
																								{ver.yaml && (
																									<Button
																										variant="ghost"
																										color="secondary"
																										size="sm"
																										onClick={(): void =>
																											setOpenYamlId((prev) =>
																												prev === ver.id ? null : ver.id,
																											)
																										}
																									>
																										YAML
																									</Button>
																								)}
																								<Button
																									variant="ghost"
																									color="secondary"
																									size="sm"
																									disabled={restoringKey === rKey}
																									onClick={(): void => {
																										void handleRestore(cluster.id, ver.version);
																									}}
																								>
																									{restoringKey === rKey
																										? 'Restoring...'
																										: `Restore v${ver.version}`}
																								</Button>
																							</div>
																						</td>
																					</tr>
																					{openYamlId === ver.id && ver.yaml && (
																						<tr>
																							<td colSpan={5} className={styles.detailCell}>
																								<pre className={styles.codeBox}>{ver.yaml}</pre>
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

export default ClustersTab;
