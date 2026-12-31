import { FormEvent, useState } from 'react';
import { CircleAlert, Plus, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import {
	CollectorSecret,
	createSecret,
	deleteSecret,
	replaceSecret,
	SecretKind,
} from 'api/collectors';

import { formatRelativeTime } from '../format';

import styles from '../Collectors.module.scss';

interface SecretsTabProps {
	secrets: CollectorSecret[];
	onChanged: () => Promise<void>;
}

function SecretsTab({ secrets, onChanged }: SecretsTabProps): JSX.Element {
	const [showForm, setShowForm] = useState(false);
	const [name, setName] = useState('');
	const [kind, setKind] = useState<SecretKind>('ui');
	const [fileName, setFileName] = useState('');
	const [value, setValue] = useState('');
	const [formError, setFormError] = useState<string | null>(null);
	const [saving, setSaving] = useState(false);

	const [replacingId, setReplacingId] = useState<string | null>(null);
	const [replacementValue, setReplacementValue] = useState('');

	const handleCreate = async (e: FormEvent): Promise<void> => {
		e.preventDefault();
		setFormError(null);
		setSaving(true);
		try {
			await createSecret({
				name,
				kind,
				fileName: fileName.trim() || undefined,
				value: kind === 'ui' ? value : undefined,
			});
			setName('');
			setFileName('');
			setValue('');
			setShowForm(false);
			await onChanged();
		} catch (err) {
			setFormError(err instanceof Error ? err.message : 'Failed to save secret.');
		} finally {
			setSaving(false);
		}
	};

	const handleReplace = async (id: string): Promise<void> => {
		if (!replacementValue) {
			return;
		}
		await replaceSecret(id, replacementValue);
		setReplacementValue('');
		setReplacingId(null);
		await onChanged();
	};

	const handleDelete = async (id: string): Promise<void> => {
		await deleteSecret(id);
		await onChanged();
	};

	return (
		<section className={styles.detailPanel}>
			<div className={styles.toolbar}>
				<span className={styles.sectionText}>
					Stored secret values are encrypted with AES-GCM and are never returned
					after saving.
				</span>
				<Button
					variant="solid"
					color="primary"
					size="sm"
					testId="add-collector-secret-btn"
					onClick={(): void => setShowForm((prev) => !prev)}
				>
					<Plus size={14} />
					Add secret
				</Button>
			</div>

			{showForm && (
				<form className={styles.formCard} onSubmit={handleCreate}>
					<div className={styles.formGrid}>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="secret-name">
								Name
							</label>
							<input
								id="secret-name"
								className={styles.input}
								value={name}
								onChange={(e): void => setName(e.target.value)}
								placeholder="payments-token"
								required
							/>
						</div>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="secret-kind">
								Storage
							</label>
							<select
								id="secret-kind"
								className={styles.select}
								value={kind}
								onChange={(e): void => setKind(e.target.value as SecretKind)}
							>
								<option value="ui">Encrypted in SigNoz</option>
								<option value="k8s">Kubernetes Secret file reference</option>
							</select>
						</div>
						<div className={styles.field}>
							<label className={styles.label} htmlFor="secret-file">
								File name under /etc/signoz-secrets/
							</label>
							<input
								id="secret-file"
								className={styles.input}
								value={fileName}
								onChange={(e): void => setFileName(e.target.value)}
								placeholder={name || 'payments-token'}
							/>
						</div>
						{kind === 'ui' && (
							<div className={styles.field}>
								<label className={styles.label} htmlFor="secret-value">
									Secret value
								</label>
								<input
									id="secret-value"
									type="password"
									autoComplete="new-password"
									className={styles.input}
									value={value}
									onChange={(e): void => setValue(e.target.value)}
									required
								/>
							</div>
						)}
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
							{saving ? 'Saving...' : 'Save secret'}
						</Button>
					</div>
				</form>
			)}

			{secrets.length === 0 ? (
				<div className={styles.emptyState}>
					No secrets configured yet. Add an encrypted secret or a Kubernetes Secret
					file reference to attach credentials to Prometheus sources.
				</div>
			) : (
				<div className={styles.tableWrap}>
					<table className={styles.table}>
						<thead>
							<tr>
								<th>Name</th>
								<th>Storage</th>
								<th>File path</th>
								<th>Used by</th>
								<th>Updated</th>
								<th>Actions</th>
							</tr>
						</thead>
						<tbody>
							{secrets.map((secret) => {
								const inUse = secret.usedBy.length > 0;
								return (
									<tr key={secret.id}>
										<td>{secret.name}</td>
										<td>{secret.kind === 'ui' ? 'Encrypted' : 'K8s ref'}</td>
										<td className={styles.mono}>{secret.filePath}</td>
										<td>{inUse ? secret.usedBy.join(', ') : '-'}</td>
										<td className={styles.tabular}>
											{formatRelativeTime(secret.updatedAt)}
										</td>
										<td>
											<div className={styles.rowActions}>
												{secret.kind === 'ui' &&
													(replacingId === secret.id ? (
														<div className={styles.inlineReplace}>
															<input
																type="password"
																aria-label={`New value for ${secret.name}`}
																className={styles.input}
																value={replacementValue}
																onChange={(e): void =>
																	setReplacementValue(e.target.value)
																}
																placeholder="New value"
															/>
															<Button
																variant="solid"
																color="primary"
																size="sm"
																onClick={(): void => {
																	void handleReplace(secret.id);
																}}
															>
																Save
															</Button>
															<Button
																variant="ghost"
																color="secondary"
																size="sm"
																onClick={(): void => {
																	setReplacingId(null);
																	setReplacementValue('');
																}}
															>
																Cancel
															</Button>
														</div>
													) : (
														<Button
															variant="ghost"
															color="secondary"
															size="sm"
															onClick={(): void => setReplacingId(secret.id)}
														>
															Replace
														</Button>
													))}
												<Button
													variant="ghost"
													color="secondary"
													size="sm"
													disabled={inUse}
													aria-label={`Delete ${secret.name}`}
													onClick={(): void => {
														void handleDelete(secret.id);
													}}
												>
													<Trash2 size={14} />
												</Button>
											</div>
										</td>
									</tr>
								);
							})}
						</tbody>
					</table>
				</div>
			)}
		</section>
	);
}

export default SecretsTab;
