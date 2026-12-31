package collectorfleet

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/querier"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	opampCommon "github.com/open-telemetry/opamp-go/client/types"
	"github.com/open-telemetry/opamp-go/protobufs"
	"github.com/open-telemetry/opamp-go/server"
	opampTypes "github.com/open-telemetry/opamp-go/server/types"
	"github.com/uptrace/bun"
)

type Service interface {
	CreateCluster(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableCluster) (*collectorfleettypes.GettableClusterWithToken, error)
	ListClusters(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableCluster, error)
	GetCluster(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableCluster, error)
	UpdateCluster(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableCluster) (*collectorfleettypes.GettableCluster, error)
	DeleteCluster(ctx context.Context, orgID, id valuer.UUID) error
	RotateClusterToken(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableClusterWithToken, error)
	AuthenticateBearerToken(ctx context.Context, authHeader string) (*collectorfleettypes.CollectorCluster, error)
	OpAMPHandler() http.Handler
	OpAMPConnContext() server.ConnContext

	SetQuerier(q querier.Querier)
	SetSecretCipher(c *SecretCipher)

	ListSources(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableSource, error)
	GetSource(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableSource, error)
	CreateSource(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableSource) (*collectorfleettypes.GettableSource, error)
	UpdateSource(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableSource) (*collectorfleettypes.GettableSource, error)
	DeleteSource(ctx context.Context, orgID, id valuer.UUID) error
	PreviewSource(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PreviewSourceRequest) *collectorfleettypes.PreviewSourceResponse
	GetSourceStatus(ctx context.Context, orgID, id valuer.UUID, window, cluster string) (*collectorfleettypes.SourceStatusResponse, error)
	PreviewMetricsRules(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.MetricPreviewRequest) (*collectorfleettypes.MetricPreviewResponse, error)
	PreviewTracesRules(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.TracePreviewRequest) (*collectorfleettypes.TracePreviewResponse, error)

	ApplyClusterConfig(ctx context.Context, orgID valuer.UUID, userID string, clusterID valuer.UUID) (*collectorfleettypes.GettableConfigVersion, error)
	ListClusterVersions(ctx context.Context, orgID, clusterID valuer.UUID) ([]collectorfleettypes.GettableConfigVersion, error)
	RestoreClusterVersion(ctx context.Context, orgID valuer.UUID, userID string, clusterID valuer.UUID, version int) (*collectorfleettypes.GettableConfigVersion, error)

	ListSecrets(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableSecret, error)
	CreateSecret(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableSecret) (*collectorfleettypes.GettableSecret, error)
	ReplaceSecret(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableSecret) (*collectorfleettypes.GettableSecret, error)
	DeleteSecret(ctx context.Context, orgID, id valuer.UUID) error
	FetchClusterSecrets(ctx context.Context, authHeader string) (*collectorfleettypes.ClusterSecretBundle, error)
}

type liveOpAMPConn struct {
	conn           opampTypes.Connection
	instanceUID    string
	rawInstanceUID []byte
	sendMu         sync.Mutex
}

type service struct {
	store      Store
	querier    querier.Querier
	cipher     *SecretCipher
	now        func() time.Time
	staleAfter time.Duration

	mu          sync.RWMutex
	connections map[string]map[opampTypes.Connection]*liveOpAMPConn // clusterID -> conn -> entry

	opampOnce    sync.Once
	opampHandler http.Handler
	opampConnCtx server.ConnContext
	opampServer  server.OpAMPServer
	opampErr     error
	logger       opampCommon.Logger
}

func sliceToExpr(values []string) any {
	return bun.In(values)
}

func NewService(store Store, logger opampCommon.Logger) Service {
	cipher, _ := NewSecretCipherFromEnv()
	return &service{
		store:       store,
		cipher:      cipher,
		now:         func() time.Time { return time.Now().UTC() },
		staleAfter:  collectorfleettypes.DefaultStaleAfter,
		connections: make(map[string]map[opampTypes.Connection]*liveOpAMPConn),
		logger:      logger,
	}
}

func (s *service) SetQuerier(q querier.Querier) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.querier = q
}

func (s *service) SetSecretCipher(c *SecretCipher) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cipher = c
}

func (s *service) CreateCluster(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableCluster) (*collectorfleettypes.GettableClusterWithToken, error) {
	name, endpoint, err := collectorfleettypes.ValidateClusterInput(req.Name, req.DataEndpoint)
	if err != nil {
		return nil, err
	}
	token, err := collectorfleettypes.GenerateClusterToken()
	if err != nil {
		return nil, err
	}
	now := s.now()
	cluster := &collectorfleettypes.CollectorCluster{
		Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
		TimeAuditable: types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
		OrgID:         orgID,
		Name:          name,
		TokenHash:     collectorfleettypes.HashClusterToken(token),
		DataEndpoint:  endpoint,
	}
	if err := s.store.CreateCluster(ctx, cluster); err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableClusterWithToken{
		GettableCluster: s.buildClusterView(*cluster, nil, false),
		Token:           token,
	}, nil
}

func (s *service) ListClusters(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableCluster, error) {
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if len(clusters) == 0 {
		return []collectorfleettypes.GettableCluster{}, nil
	}
	ids := make([]valuer.UUID, len(clusters))
	for i, c := range clusters {
		ids[i] = c.ID
	}
	instances, err := s.store.ListInstancesByClusters(ctx, ids)
	if err != nil {
		return nil, err
	}
	byCluster := make(map[string][]collectorfleettypes.CollectorInstance, len(clusters))
	for _, inst := range instances {
		key := inst.ClusterID.StringValue()
		byCluster[key] = append(byCluster[key], inst)
	}
	out := make([]collectorfleettypes.GettableCluster, len(clusters))
	for i, c := range clusters {
		out[i] = s.buildClusterView(c, byCluster[c.ID.StringValue()], false)
	}
	return out, nil
}

func (s *service) GetCluster(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableCluster, error) {
	cluster, err := s.store.GetCluster(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	instances, err := s.store.ListInstancesByCluster(ctx, id)
	if err != nil {
		return nil, err
	}
	view := s.buildClusterView(*cluster, instances, true)
	return &view, nil
}

func (s *service) UpdateCluster(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableCluster) (*collectorfleettypes.GettableCluster, error) {
	name, endpoint, err := collectorfleettypes.ValidateClusterInput(req.Name, req.DataEndpoint)
	if err != nil {
		return nil, err
	}
	cluster, err := s.store.GetCluster(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	cluster.Name = name
	cluster.DataEndpoint = endpoint
	cluster.UpdatedAt = s.now()
	if err := s.store.UpdateCluster(ctx, cluster); err != nil {
		return nil, err
	}
	instances, err := s.store.ListInstancesByCluster(ctx, id)
	if err != nil {
		return nil, err
	}
	view := s.buildClusterView(*cluster, instances, true)
	return &view, nil
}

func (s *service) DeleteCluster(ctx context.Context, orgID, id valuer.UUID) error {
	if err := s.store.DeleteCluster(ctx, orgID, id); err != nil {
		return err
	}
	s.disconnectCluster(id, false)
	return nil
}

func (s *service) RotateClusterToken(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableClusterWithToken, error) {
	cluster, err := s.store.GetCluster(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	token, err := collectorfleettypes.GenerateClusterToken()
	if err != nil {
		return nil, err
	}
	updatedAt := s.now()
	if err := s.store.UpdateClusterTokenHash(ctx, orgID, id, collectorfleettypes.HashClusterToken(token), updatedAt); err != nil {
		return nil, err
	}
	cluster.UpdatedAt = updatedAt
	s.disconnectCluster(id, true)
	instances, err := s.store.ListInstancesByCluster(ctx, id)
	if err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableClusterWithToken{
		GettableCluster: s.buildClusterView(*cluster, instances, true),
		Token:           token,
	}, nil
}

func (s *service) AuthenticateBearerToken(ctx context.Context, authHeader string) (*collectorfleettypes.CollectorCluster, error) {
	token, ok := collectorfleettypes.ParseBearerToken(authHeader)
	if !ok {
		return nil, errors.NewUnauthenticatedf(errors.CodeUnauthenticated, "missing or invalid bearer token")
	}
	hash := collectorfleettypes.HashClusterToken(token)
	cluster, err := s.store.GetClusterByTokenHash(ctx, hash)
	if err != nil || !collectorfleettypes.VerifyClusterTokenHash(token, cluster.TokenHash) {
		return nil, errors.NewUnauthenticatedf(errors.CodeUnauthenticated, "invalid cluster token")
	}
	return cluster, nil
}

func (s *service) buildClusterView(cluster collectorfleettypes.CollectorCluster, instances []collectorfleettypes.CollectorInstance, includeCollectors bool) collectorfleettypes.GettableCluster {
	now := s.now()
	view := collectorfleettypes.GettableCluster{
		ID:             cluster.ID,
		OrgID:          cluster.OrgID,
		Name:           cluster.Name,
		DataEndpoint:   cluster.DataEndpoint,
		CollectorCount: len(instances),
		State:          collectorfleettypes.StateDisconnected,
		CreatedAt:      cluster.CreatedAt,
		UpdatedAt:      cluster.UpdatedAt,
	}
	if includeCollectors {
		view.Collectors = make([]collectorfleettypes.GettableCollectorInstance, 0, len(instances))
	}
	hasError := false
	for _, inst := range instances {
		eff := collectorfleettypes.EffectiveInstanceState(inst.State, inst.LastSeenAt, now, s.staleAfter)
		if eff == collectorfleettypes.StateConnected {
			view.ConnectedCount++
		} else if eff == collectorfleettypes.StateError {
			hasError = true
		}
		if view.LastSeenAt == nil || inst.LastSeenAt.After(*view.LastSeenAt) {
			ts := inst.LastSeenAt
			view.LastSeenAt = &ts
		}
		if includeCollectors {
			view.Collectors = append(view.Collectors, collectorfleettypes.GettableCollectorInstance{
				ID:          inst.ID,
				ClusterID:   inst.ClusterID,
				InstanceUID: inst.InstanceUID,
				Version:     inst.Version,
				State:       eff,
				LastSeenAt:  inst.LastSeenAt,
				LastError:   inst.LastError,
			})
		}
	}
	switch {
	case view.ConnectedCount > 0:
		view.State = collectorfleettypes.StateConnected
	case hasError:
		view.State = collectorfleettypes.StateError
	default:
		view.State = collectorfleettypes.StateDisconnected
	}
	return view
}

func (s *service) ApplyClusterConfig(ctx context.Context, orgID valuer.UUID, userID string, clusterID valuer.UUID) (*collectorfleettypes.GettableConfigVersion, error) {
	cluster, err := s.store.GetCluster(ctx, orgID, clusterID)
	if err != nil {
		return nil, err
	}
	sources, err := s.store.ListEnabledSourcesForCluster(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	secretFiles, err := s.secretFileMap(ctx, orgID)
	if err != nil {
		return nil, err
	}
	configSources := make([]collectorfleettypes.ClusterConfigSource, 0, len(sources))
	for _, src := range sources {
		var spec collectorfleettypes.PrometheusSourceSpec
		if err := json.Unmarshal([]byte(src.Spec), &spec); err != nil {
			return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to decode source spec for %q", src.Name)
		}
		configSources = append(configSources, collectorfleettypes.ClusterConfigSource{Name: src.Name, Spec: spec})
	}
	yamlStr, hashHex, err := collectorfleettypes.BuildClusterCollectorYAML(*cluster, configSources, secretFiles)
	if err != nil {
		return nil, err
	}
	return s.saveAndPushConfigVersion(ctx, clusterID, yamlStr, hashHex, userID)
}

func (s *service) ListClusterVersions(ctx context.Context, orgID, clusterID valuer.UUID) ([]collectorfleettypes.GettableConfigVersion, error) {
	if _, err := s.store.GetCluster(ctx, orgID, clusterID); err != nil {
		return nil, err
	}
	versions, err := s.store.ListConfigVersions(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	out := make([]collectorfleettypes.GettableConfigVersion, len(versions))
	for i, v := range versions {
		out[i] = toGettableConfigVersion(v)
	}
	return out, nil
}

func (s *service) RestoreClusterVersion(ctx context.Context, orgID valuer.UUID, userID string, clusterID valuer.UUID, version int) (*collectorfleettypes.GettableConfigVersion, error) {
	if version <= 0 {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "version must be greater than 0")
	}
	if _, err := s.store.GetCluster(ctx, orgID, clusterID); err != nil {
		return nil, err
	}
	target, err := s.store.GetConfigVersion(ctx, clusterID, version)
	if err != nil {
		return nil, err
	}
	return s.saveAndPushConfigVersion(ctx, clusterID, target.YAML, target.Hash, userID)
}

func (s *service) saveAndPushConfigVersion(ctx context.Context, clusterID valuer.UUID, yamlStr, hashHex, userID string) (*collectorfleettypes.GettableConfigVersion, error) {
	now := s.now()
	ver, err := s.store.CreateNextConfigVersion(ctx, clusterID, yamlStr, hashHex, collectorfleettypes.VersionStatePending, userID, now)
	if err != nil {
		return nil, err
	}
	if s.pushConfigToCluster(ctx, clusterID, ver) {
		sentAt := s.now()
		_ = s.store.UpdateConfigVersionStateByID(ctx, ver.ID, collectorfleettypes.VersionStateSent, sentAt)
		ver.State = collectorfleettypes.VersionStateSent
		ver.UpdatedAt = sentAt
	}
	out := toGettableConfigVersion(*ver)
	return &out, nil
}

func (s *service) pushConfigToCluster(ctx context.Context, clusterID valuer.UUID, ver *collectorfleettypes.CollectorConfigVersion) bool {
	rc, err := buildAgentRemoteConfig(ver)
	if err != nil {
		return false
	}
	s.mu.RLock()
	bucket := s.connections[clusterID.StringValue()]
	entries := make([]*liveOpAMPConn, 0, len(bucket))
	for _, entry := range bucket {
		entries = append(entries, entry)
	}
	s.mu.RUnlock()

	sent := false
	for _, entry := range entries {
		entry.sendMu.Lock()
		err := entry.conn.Send(ctx, &protobufs.ServerToAgent{
			InstanceUid:  entry.rawInstanceUID,
			Capabilities: uint64(opampCapabilities),
			RemoteConfig: rc,
		})
		entry.sendMu.Unlock()
		if err == nil {
			sent = true
		}
	}
	return sent
}

func toGettableConfigVersion(v collectorfleettypes.CollectorConfigVersion) collectorfleettypes.GettableConfigVersion {
	return collectorfleettypes.GettableConfigVersion{
		ID:        v.ID,
		ClusterID: v.ClusterID,
		Version:   v.Version,
		YAML:      v.YAML,
		Hash:      v.Hash,
		State:     v.State,
		CreatedBy: v.CreatedBy,
		CreatedAt: v.CreatedAt,
		UpdatedAt: v.UpdatedAt,
	}
}

func (s *service) trackConnection(clusterID string, conn opampTypes.Connection, instanceUID string, rawInstanceUID []byte) {
	rawCopy := make([]byte, len(rawInstanceUID))
	copy(rawCopy, rawInstanceUID)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.connections[clusterID] == nil {
		s.connections[clusterID] = make(map[opampTypes.Connection]*liveOpAMPConn)
	}
	if existing, ok := s.connections[clusterID][conn]; ok {
		existing.instanceUID = instanceUID
		existing.rawInstanceUID = rawCopy
		return
	}
	s.connections[clusterID][conn] = &liveOpAMPConn{
		conn:           conn,
		instanceUID:    instanceUID,
		rawInstanceUID: rawCopy,
	}
}

func (s *service) untrackConnection(clusterID string, conn opampTypes.Connection) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	bucket := s.connections[clusterID]
	if bucket == nil {
		return "", false
	}
	entry, ok := bucket[conn]
	delete(bucket, conn)
	if len(bucket) == 0 {
		delete(s.connections, clusterID)
	}
	if !ok {
		return "", false
	}
	return entry.instanceUID, true
}

func (s *service) disconnectCluster(clusterID valuer.UUID, markDisconnected bool) {
	key := clusterID.StringValue()
	s.mu.Lock()
	bucket := s.connections[key]
	delete(s.connections, key)
	s.mu.Unlock()
	now := s.now()
	for _, entry := range bucket {
		_ = entry.conn.Disconnect()
		if markDisconnected && entry.instanceUID != "" {
			_ = s.store.MarkInstanceDisconnected(context.Background(), clusterID, entry.instanceUID, now)
		}
	}
}
