import axios from 'api';

export type CollectorState = 'connected' | 'disconnected' | 'error';
export type TargetState = 'up' | 'down' | 'no_data';
export type SourceStatusWindow = '15m' | '1h' | '6h';
export type PrometheusAuthKind =
	| 'none'
	| 'bearer'
	| 'basic'
	| 'oauth2'
	| 'mtls';
export type SecretKind = 'ui' | 'k8s';

export interface CollectorInstance {
	id: string;
	clusterId: string;
	instanceUid: string;
	version: string;
	state: CollectorState;
	lastSeenAt: string;
	lastError: string;
}

export interface CollectorCluster {
	id: string;
	orgId: string;
	name: string;
	dataEndpoint: string;
	collectorCount: number;
	connectedCount: number;
	state: CollectorState;
	lastSeenAt?: string;
	collectors?: CollectorInstance[];
	createdAt: string;
	updatedAt: string;
}

export interface CollectorClusterWithToken extends CollectorCluster {
	token: string;
}

export interface PrometheusSourceSpec {
	targets: string[];
	metricsPath: string;
	scheme: 'http' | 'https';
	scrapeInterval: string;
	scrapeTimeout?: string;
	authKind: PrometheusAuthKind;
	secretName?: string;
	username?: string;
	clientId?: string;
	tokenUrl?: string;
	caFile?: string;
	certFile?: string;
	keyFile?: string;
	labels?: Record<string, string>;
}

export interface CollectorSource {
	id: string;
	orgId: string;
	kind: 'prometheus';
	name: string;
	enabled: boolean;
	spec: PrometheusSourceSpec;
	clusterIds: string[];
	yaml: string;
	createdAt: string;
	updatedAt: string;
}

export interface PreviewSourceResponse {
	valid: boolean;
	yaml: string;
	errors?: string[];
}

export interface TargetScrapeStatus {
	instance: string;
	state: TargetState;
	up?: boolean;
	scrapeDurationSeconds?: number;
	samplesScraped?: number;
	lastScrapeAt?: string;
}

export interface SampleMetricPoint {
	name: string;
	value: number;
	labels?: Record<string, string>;
	timestamp: string;
}

export interface SourceStatusResponse {
	sourceId: string;
	jobName: string;
	window: SourceStatusWindow;
	checkedAt: string;
	receivingData: boolean;
	targetsUp: number;
	targetsTotal: number;
	targets: TargetScrapeStatus[];
	sampleMetrics: SampleMetricPoint[];
	error?: string;
}

export interface CollectorSecret {
	id: string;
	orgId: string;
	name: string;
	kind: SecretKind;
	fileName: string;
	filePath: string;
	hasValue: boolean;
	usedBy: string[];
	createdAt: string;
	updatedAt: string;
}

export interface CreateClusterInput {
	name: string;
	dataEndpoint: string;
}

export interface CreateSourceInput {
	kind: 'prometheus';
	name: string;
	enabled?: boolean;
	spec: PrometheusSourceSpec;
	clusterIds: string[];
}

export interface CreateSecretInput {
	name: string;
	kind: SecretKind;
	fileName?: string;
	value?: string;
}

const unwrap = <T>(res: { data: { data: T } }): T => res.data.data;

export const listClusters = async (): Promise<CollectorCluster[]> =>
	unwrap(await axios.get('/collectors/clusters'));

export const createCluster = async (
	input: CreateClusterInput,
): Promise<CollectorClusterWithToken> =>
	unwrap(await axios.post('/collectors/clusters', input));

export const rotateClusterToken = async (
	id: string,
): Promise<CollectorClusterWithToken> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/token`));

export const deleteCluster = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/clusters/${id}`);
};

export const listSources = async (): Promise<CollectorSource[]> =>
	unwrap(await axios.get('/collectors/sources'));

export const createSource = async (
	input: CreateSourceInput,
): Promise<CollectorSource> =>
	unwrap(await axios.post('/collectors/sources', input));

export const deleteSource = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/sources/${id}`);
};

export const previewSource = async (input: {
	kind: 'prometheus';
	name: string;
	spec: PrometheusSourceSpec;
}): Promise<PreviewSourceResponse> =>
	unwrap(await axios.post('/collectors/sources/preview', input));

export const getSourceStatus = async (
	id: string,
	window: SourceStatusWindow = '15m',
): Promise<SourceStatusResponse> =>
	unwrap(
		await axios.get(`/collectors/sources/${id}/status`, { params: { window } }),
	);

export const listSecrets = async (): Promise<CollectorSecret[]> =>
	unwrap(await axios.get('/collectors/secrets'));

export const createSecret = async (
	input: CreateSecretInput,
): Promise<CollectorSecret> =>
	unwrap(await axios.post('/collectors/secrets', input));

export const replaceSecret = async (
	id: string,
	value: string,
): Promise<CollectorSecret> =>
	unwrap(await axios.put(`/collectors/secrets/${id}`, { value }));

export const deleteSecret = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/secrets/${id}`);
};
