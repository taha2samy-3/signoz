import { useCallback, useEffect, useState } from 'react';
import {
	CollectorCluster,
	CollectorSecret,
	CollectorSource,
	listClusters,
	listSecrets,
	listSources,
} from 'api/collectors';
import cx from 'classnames';
import { useAppContext } from 'providers/App/App';
import { USER_ROLES } from 'types/roles';

import ClustersTab from './components/ClustersTab';
import ProcessingTab from './components/ProcessingTab';
import SecretsTab from './components/SecretsTab';
import SourcesTab from './components/SourcesTab';

import styles from './Collectors.module.scss';

type CollectorsTabKey = 'sources' | 'processing' | 'clusters' | 'secrets';

const TABS: Array<{ key: CollectorsTabKey; label: string }> = [
	{ key: 'sources', label: 'Sources' },
	{ key: 'processing', label: 'Processing' },
	{ key: 'clusters', label: 'Clusters' },
	{ key: 'secrets', label: 'Secrets' },
];

function CollectorsPage(): JSX.Element {
	const { user } = useAppContext();
	const isAdmin = user.role === USER_ROLES.ADMIN;
	const [activeTab, setActiveTab] = useState<CollectorsTabKey>('sources');
	const [clusters, setClusters] = useState<CollectorCluster[]>([]);
	const [sources, setSources] = useState<CollectorSource[]>([]);
	const [secrets, setSecrets] = useState<CollectorSecret[]>([]);
	const [error, setError] = useState<string | null>(null);
	const [loading, setLoading] = useState(true);

	const visibleTabs = isAdmin
		? TABS
		: TABS.filter((tab) => tab.key !== 'secrets');

	const loadAll = useCallback(async (): Promise<void> => {
		setLoading(true);
		setError(null);
		try {
			const [clusterList, sourceList, secretList] = await Promise.all([
				listClusters(),
				listSources(),
				isAdmin ? listSecrets() : Promise.resolve([]),
			]);
			setClusters(clusterList ?? []);
			setSources(sourceList ?? []);
			setSecrets(secretList ?? []);
		} catch (err) {
			setError(
				err instanceof Error ? err.message : 'Failed to load collector settings.',
			);
		} finally {
			setLoading(false);
		}
	}, [isAdmin]);

	useEffect(() => {
		if (!isAdmin && activeTab === 'secrets') {
			setActiveTab('sources');
		}
	}, [isAdmin, activeTab]);

	useEffect(() => {
		void loadAll();
	}, [loadAll]);

	return (
		<div className={styles.page} data-testid="collectors-page">
			<header className={styles.header}>
				<h1 className={styles.title}>Collectors</h1>
				<p className={styles.subtitle}>
					Manage cluster collectors, Prometheus scrape sources, and secret values.
				</p>
			</header>

			<div className={styles.tabs} role="tablist" aria-label="Collector sections">
				{visibleTabs.map((tab) => (
					<button
						key={tab.key}
						type="button"
						role="tab"
						aria-selected={activeTab === tab.key}
						className={cx(styles.tab, activeTab === tab.key && styles.tabActive)}
						onClick={(): void => setActiveTab(tab.key)}
					>
						{tab.label}
					</button>
				))}
			</div>

			{error && (
				<div className={styles.errorBox} role="alert">
					{error}
				</div>
			)}

			{loading ? (
				<div className={styles.emptyState}>Loading collectors...</div>
			) : (
				<>
					{activeTab === 'sources' && (
						<SourcesTab
							sources={sources}
							clusters={clusters}
							secrets={secrets}
							onChanged={loadAll}
						/>
					)}
					{activeTab === 'processing' && <ProcessingTab />}
					{activeTab === 'clusters' && (
						<ClustersTab clusters={clusters} onChanged={loadAll} />
					)}
					{activeTab === 'secrets' && isAdmin && (
						<SecretsTab secrets={secrets} onChanged={loadAll} />
					)}
				</>
			)}
		</div>
	);
}

export default CollectorsPage;
