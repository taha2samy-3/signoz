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

export type ConfigVersionState = 'pending' | 'sent' | 'applied' | 'failed';

export interface CollectorConfigVersion {
	id: string;
	clusterId: string;
	version: number;
	yaml?: string;
	hash: string;
	state: ConfigVersionState;
	createdBy: string;
	createdAt: string;
	updatedAt: string;
}

export interface TargetScrapeStatus {
	cluster?: string;
	instance: string;
	state: TargetState;
	up?: boolean;
	scrapeDurationSeconds?: number;
	samplesScraped?: number;
	lastScrapeAt?: string;
}

export interface SampleMetricPoint {
	cluster?: string;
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

export type MetricRuleType =
	| 'drop_metric'
	| 'keep_metric'
	| 'drop_label'
	| 'keep_label'
	| 'rename_label'
	| 'set_label';

export interface MetricSample {
	name: string;
	labels?: Record<string, string>;
	value: number;
	timestamp?: string;
}

export interface MetricProcessingRule {
	type: MetricRuleType;
	match?: string;
	label?: string;
	target?: string;
	value?: string;
}

export interface MetricPreviewRequest {
	window?: SourceStatusWindow;
	limit?: number;
	metricName?: string;
	jobName?: string;
	clusterName?: string;
	samples?: MetricSample[];
	rules: MetricProcessingRule[];
}

export interface MetricSampleDiff {
	before: MetricSample;
	after?: MetricSample;
	dropped: boolean;
	changes?: string[];
}

export interface MetricPreviewResponse {
	sampleSource: 'live' | 'provided';
	beforeCount: number;
	afterCount: number;
	droppedCount: number;
	uniqueSeriesBefore: number;
	uniqueSeriesAfter: number;
	reductionPercent: number;
	diffs: MetricSampleDiff[];
	generatedYaml?: string;
	error?: string;
}

export type TraceRuleType =
	| 'drop_span'
	| 'keep_span'
	| 'set_attribute'
	| 'remove_attribute'
	| 'rename_attribute'
	| 'redact_attribute'
	| 'tail_sample';

export interface TraceSampleSpan {
	traceId: string;
	spanId: string;
	serviceName: string;
	name: string;
	kind?: string;
	durationMs: number;
	statusCode: string;
	attributes?: Record<string, unknown>;
	timestamp?: string;
}

export interface TraceProcessingRule {
	type: TraceRuleType;
	service?: string;
	nameMatch?: string;
	key?: string;
	target?: string;
	value?: string;
	keepErrors?: boolean;
	minDurationMs?: number;
	samplePercent?: number;
}

export interface TracePreviewRequest {
	window?: SourceStatusWindow;
	limit?: number;
	service?: string;
	filter?: string;
	spans?: TraceSampleSpan[];
	rules: TraceProcessingRule[];
}

export interface TraceSpanDiff {
	before: TraceSampleSpan;
	after?: TraceSampleSpan;
	dropped: boolean;
	reason?: string;
	changes?: string[];
}

export interface TracePreviewResponse {
	sampleSource: 'live' | 'provided';
	beforeCount: number;
	afterCount: number;
	droppedCount: number;
	reductionPercent: number;
	diffs: TraceSpanDiff[];
	generatedYaml?: string;
	notes?: string[];
	error?: string;
}

export const applyClusterConfig = async (
	id: string,
): Promise<CollectorConfigVersion> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/apply`));

export const listClusterVersions = async (
	id: string,
): Promise<CollectorConfigVersion[]> =>
	unwrap(await axios.get(`/collectors/clusters/${id}/versions`));

export const restoreClusterVersion = async (
	id: string,
	version: number,
): Promise<CollectorConfigVersion> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/versions`, { version }));

export const previewMetricsRules = async (
	input: MetricPreviewRequest,
): Promise<MetricPreviewResponse> =>
	unwrap(await axios.post('/collectors/preview/metrics', input));

export const previewTracesRules = async (
	input: TracePreviewRequest,
): Promise<TracePreviewResponse> =>
	unwrap(await axios.post('/collectors/preview/traces', input));

export const getSourceStatus = async (
	id: string,
	window: SourceStatusWindow = '15m',
	cluster?: string,
): Promise<SourceStatusResponse> =>
	unwrap(
		await axios.get(`/collectors/sources/${id}/status`, {
			params: cluster ? { window, cluster } : { window },
		}),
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
