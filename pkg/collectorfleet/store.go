package collectorfleet

import (
	"context"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

type Store interface {
	CreateCluster(ctx context.Context, cluster *collectorfleettypes.CollectorCluster) error
	GetCluster(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorCluster, error)
	GetClusterByTokenHash(ctx context.Context, tokenHash string) (*collectorfleettypes.CollectorCluster, error)
	ListClusters(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorCluster, error)
	UpdateCluster(ctx context.Context, cluster *collectorfleettypes.CollectorCluster) error
	UpdateClusterTokenHash(ctx context.Context, orgID, id valuer.UUID, tokenHash string, updatedAt time.Time) error
	DeleteCluster(ctx context.Context, orgID, id valuer.UUID) error

	ListInstancesByCluster(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorInstance, error)
	ListInstancesByClusters(ctx context.Context, clusterIDs []valuer.UUID) ([]collectorfleettypes.CollectorInstance, error)
	UpsertInstance(ctx context.Context, update InstanceHeartbeat) error
	MarkInstanceDisconnected(ctx context.Context, clusterID valuer.UUID, instanceUID string, at time.Time) error

	CreateSource(ctx context.Context, source *collectorfleettypes.CollectorSource, clusterIDs []valuer.UUID) error
	GetSource(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorSource, []valuer.UUID, error)
	ListSources(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorSource, map[string][]string, error)
	UpdateSource(ctx context.Context, source *collectorfleettypes.CollectorSource, clusterIDs []valuer.UUID) error
	DeleteSource(ctx context.Context, orgID, id valuer.UUID) error
	ListEnabledSourcesForCluster(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorSource, error)

	CreateSecret(ctx context.Context, secret *collectorfleettypes.CollectorSecret) error
	GetSecret(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorSecret, error)
	GetSecretByName(ctx context.Context, orgID valuer.UUID, name string) (*collectorfleettypes.CollectorSecret, error)
	ListSecrets(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorSecret, error)
	UpdateSecretCiphertext(ctx context.Context, orgID, id valuer.UUID, ciphertext string, updatedAt time.Time) error
	DeleteSecret(ctx context.Context, orgID, id valuer.UUID) error

	CreateNextConfigVersion(ctx context.Context, clusterID valuer.UUID, yamlStr, hash, state, createdBy string, now time.Time) (*collectorfleettypes.CollectorConfigVersion, error)
	GetLatestConfigVersion(ctx context.Context, clusterID valuer.UUID) (*collectorfleettypes.CollectorConfigVersion, error)
	GetConfigVersion(ctx context.Context, clusterID valuer.UUID, version int) (*collectorfleettypes.CollectorConfigVersion, error)
	ListConfigVersions(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorConfigVersion, error)
	UpdateConfigVersionStateByHash(ctx context.Context, clusterID valuer.UUID, hash, state string, updatedAt time.Time) error
	UpdateConfigVersionStateByID(ctx context.Context, id valuer.UUID, state string, updatedAt time.Time) error
}

type InstanceHeartbeat struct {
	ClusterID   valuer.UUID
	InstanceUID string
	Version     string
	HasVersion  bool
	State       string
	LastError   string
	HasHealth   bool
	SeenAt      time.Time
}

type sqlStore struct {
	sqlstore sqlstore.SQLStore
}

func NewStore(store sqlstore.SQLStore) Store {
	return &sqlStore{sqlstore: store}
}

func (s *sqlStore) CreateCluster(ctx context.Context, cluster *collectorfleettypes.CollectorCluster) error {
	_, err := s.sqlstore.BunDB().NewInsert().Model(cluster).Exec(ctx)
	if err != nil {
		return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "collector cluster %q already exists", cluster.Name)
	}
	return nil
}

func (s *sqlStore) GetCluster(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorCluster, error) {
	cluster := new(collectorfleettypes.CollectorCluster)
	err := s.sqlstore.BunDB().NewSelect().
		Model(cluster).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector cluster %q not found", id.StringValue())
	}
	return cluster, nil
}

func (s *sqlStore) GetClusterByTokenHash(ctx context.Context, tokenHash string) (*collectorfleettypes.CollectorCluster, error) {
	cluster := new(collectorfleettypes.CollectorCluster)
	err := s.sqlstore.BunDB().NewSelect().
		Model(cluster).
		Where("token_hash = ?", tokenHash).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector cluster not found")
	}
	return cluster, nil
}

func (s *sqlStore) ListClusters(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorCluster, error) {
	var clusters []collectorfleettypes.CollectorCluster
	err := s.sqlstore.BunDB().NewSelect().
		Model(&clusters).
		Where("org_id = ?", orgID).
		OrderExpr("created_at ASC, name ASC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return clusters, nil
}

func (s *sqlStore) UpdateCluster(ctx context.Context, cluster *collectorfleettypes.CollectorCluster) error {
	res, err := s.sqlstore.BunDB().NewUpdate().
		Model(cluster).
		Column("name", "data_endpoint", "updated_at").
		Where("org_id = ?", cluster.OrgID).
		Where("id = ?", cluster.ID).
		Exec(ctx)
	if err != nil {
		return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "collector cluster %q already exists", cluster.Name)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector cluster %q not found", cluster.ID.StringValue())
	}
	return nil
}

func (s *sqlStore) UpdateClusterTokenHash(ctx context.Context, orgID, id valuer.UUID, tokenHash string, updatedAt time.Time) error {
	res, err := s.sqlstore.BunDB().NewUpdate().
		Model((*collectorfleettypes.CollectorCluster)(nil)).
		Set("token_hash = ?", tokenHash).
		Set("updated_at = ?", updatedAt).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector cluster %q not found", id.StringValue())
	}
	return nil
}

func (s *sqlStore) DeleteCluster(ctx context.Context, orgID, id valuer.UUID) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		existing := new(collectorfleettypes.CollectorCluster)
		if err := db.NewSelect().Model(existing).Where("org_id = ?", orgID).Where("id = ?", id).Scan(txCtx); err != nil {
			return s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector cluster %q not found", id.StringValue())
		}
		for _, model := range []any{
			(*collectorfleettypes.CollectorInstance)(nil),
			(*collectorfleettypes.CollectorSourceCluster)(nil),
			(*collectorfleettypes.CollectorConfigVersion)(nil),
		} {
			if _, err := db.NewDelete().Model(model).Where("cluster_id = ?", id).Exec(txCtx); err != nil {
				return err
			}
		}
		_, err := db.NewDelete().Model((*collectorfleettypes.CollectorCluster)(nil)).Where("org_id = ?", orgID).Where("id = ?", id).Exec(txCtx)
		return err
	})
}

func (s *sqlStore) ListInstancesByCluster(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorInstance, error) {
	return s.ListInstancesByClusters(ctx, []valuer.UUID{clusterID})
}

func (s *sqlStore) ListInstancesByClusters(ctx context.Context, clusterIDs []valuer.UUID) ([]collectorfleettypes.CollectorInstance, error) {
	if len(clusterIDs) == 0 {
		return nil, nil
	}
	ids := make([]string, len(clusterIDs))
	for i, id := range clusterIDs {
		ids[i] = id.StringValue()
	}
	var instances []collectorfleettypes.CollectorInstance
	err := s.sqlstore.BunDB().NewSelect().
		Model(&instances).
		Where("cluster_id IN (?)", sliceToExpr(ids)).
		OrderExpr("last_seen_at DESC, instance_uid ASC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return instances, nil
}

func (s *sqlStore) UpsertInstance(ctx context.Context, update InstanceHeartbeat) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		existing := new(collectorfleettypes.CollectorInstance)
		err := db.NewSelect().
			Model(existing).
			Where("cluster_id = ?", update.ClusterID).
			Where("instance_uid = ?", update.InstanceUID).
			Scan(txCtx)
		if err != nil {
			notFound := s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector instance not found")
			if !errors.Ast(notFound, errors.TypeNotFound) {
				return err
			}
			state := update.State
			if state == "" {
				state = collectorfleettypes.StateConnected
			}
			inst := &collectorfleettypes.CollectorInstance{
				Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
				TimeAuditable: types.TimeAuditable{CreatedAt: update.SeenAt, UpdatedAt: update.SeenAt},
				ClusterID:     update.ClusterID,
				InstanceUID:   update.InstanceUID,
				Version:       update.Version,
				State:         state,
				LastSeenAt:    update.SeenAt,
				LastError:     update.LastError,
			}
			_, insertErr := db.NewInsert().Model(inst).Exec(txCtx)
			return insertErr
		}

		if update.HasVersion {
			existing.Version = update.Version
		}
		if update.HasHealth {
			existing.LastError = update.LastError
			existing.State = update.State
		} else {
			if existing.LastError != "" && existing.State == collectorfleettypes.StateError {
				existing.State = collectorfleettypes.StateError
			} else {
				existing.State = collectorfleettypes.StateConnected
			}
		}
		existing.LastSeenAt = update.SeenAt
		existing.UpdatedAt = update.SeenAt
		_, err = db.NewUpdate().
			Model(existing).
			Column("version", "state", "last_seen_at", "last_error", "updated_at").
			Where("id = ?", existing.ID).
			Exec(txCtx)
		return err
	})
}

func (s *sqlStore) MarkInstanceDisconnected(ctx context.Context, clusterID valuer.UUID, instanceUID string, at time.Time) error {
	_, err := s.sqlstore.BunDB().NewUpdate().
		Model((*collectorfleettypes.CollectorInstance)(nil)).
		Set("state = ?", collectorfleettypes.StateDisconnected).
		Set("last_seen_at = ?", at).
		Set("updated_at = ?", at).
		Where("cluster_id = ?", clusterID).
		Where("instance_uid = ?", instanceUID).
		Exec(ctx)
	return err
}

func (s *sqlStore) CreateSource(ctx context.Context, source *collectorfleettypes.CollectorSource, clusterIDs []valuer.UUID) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		if _, err := db.NewInsert().Model(source).Exec(txCtx); err != nil {
			return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "collector source %q already exists", source.Name)
		}
		for _, cid := range clusterIDs {
			link := &collectorfleettypes.CollectorSourceCluster{SourceID: source.ID, ClusterID: cid}
			if _, err := db.NewInsert().Model(link).Exec(txCtx); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *sqlStore) GetSource(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorSource, []valuer.UUID, error) {
	src := new(collectorfleettypes.CollectorSource)
	if err := s.sqlstore.BunDB().NewSelect().Model(src).Where("org_id = ?", orgID).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector source %q not found", id.StringValue())
	}
	var links []collectorfleettypes.CollectorSourceCluster
	if err := s.sqlstore.BunDB().NewSelect().Model(&links).Where("source_id = ?", id).Scan(ctx); err != nil {
		return nil, nil, err
	}
	clusterIDs := make([]valuer.UUID, len(links))
	for i, l := range links {
		clusterIDs[i] = l.ClusterID
	}
	return src, clusterIDs, nil
}

func (s *sqlStore) ListSources(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorSource, map[string][]string, error) {
	var sources []collectorfleettypes.CollectorSource
	if err := s.sqlstore.BunDB().NewSelect().Model(&sources).Where("org_id = ?", orgID).OrderExpr("created_at ASC, name ASC").Scan(ctx); err != nil {
		return nil, nil, err
	}
	linksMap := make(map[string][]string, len(sources))
	if len(sources) == 0 {
		return sources, linksMap, nil
	}
	ids := make([]string, len(sources))
	for i, src := range sources {
		ids[i] = src.ID.StringValue()
	}
	var links []collectorfleettypes.CollectorSourceCluster
	if err := s.sqlstore.BunDB().NewSelect().Model(&links).Where("source_id IN (?)", sliceToExpr(ids)).Scan(ctx); err != nil {
		return nil, nil, err
	}
	for _, l := range links {
		k := l.SourceID.StringValue()
		linksMap[k] = append(linksMap[k], l.ClusterID.StringValue())
	}
	return sources, linksMap, nil
}

func (s *sqlStore) UpdateSource(ctx context.Context, source *collectorfleettypes.CollectorSource, clusterIDs []valuer.UUID) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		res, err := db.NewUpdate().
			Model(source).
			Column("name", "spec", "enabled", "updated_at").
			Where("org_id = ?", source.OrgID).
			Where("id = ?", source.ID).
			Exec(txCtx)
		if err != nil {
			return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "collector source %q already exists", source.Name)
		}
		if n, err := res.RowsAffected(); err == nil && n == 0 {
			return errors.NewNotFoundf(errors.CodeNotFound, "collector source %q not found", source.ID.StringValue())
		}
		if _, err := db.NewDelete().Model((*collectorfleettypes.CollectorSourceCluster)(nil)).Where("source_id = ?", source.ID).Exec(txCtx); err != nil {
			return err
		}
		for _, cid := range clusterIDs {
			link := &collectorfleettypes.CollectorSourceCluster{SourceID: source.ID, ClusterID: cid}
			if _, err := db.NewInsert().Model(link).Exec(txCtx); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *sqlStore) DeleteSource(ctx context.Context, orgID, id valuer.UUID) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		existing := new(collectorfleettypes.CollectorSource)
		if err := db.NewSelect().Model(existing).Where("org_id = ?", orgID).Where("id = ?", id).Scan(txCtx); err != nil {
			return s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector source %q not found", id.StringValue())
		}
		if _, err := db.NewDelete().Model((*collectorfleettypes.CollectorSourceCluster)(nil)).Where("source_id = ?", id).Exec(txCtx); err != nil {
			return err
		}
		_, err := db.NewDelete().Model((*collectorfleettypes.CollectorSource)(nil)).Where("org_id = ?", orgID).Where("id = ?", id).Exec(txCtx)
		return err
	})
}

func (s *sqlStore) ListEnabledSourcesForCluster(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorSource, error) {
	var links []collectorfleettypes.CollectorSourceCluster
	if err := s.sqlstore.BunDB().NewSelect().Model(&links).Where("cluster_id = ?", clusterID).Scan(ctx); err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return nil, nil
	}
	ids := make([]string, len(links))
	for i, l := range links {
		ids[i] = l.SourceID.StringValue()
	}
	var sources []collectorfleettypes.CollectorSource
	if err := s.sqlstore.BunDB().NewSelect().Model(&sources).Where("id IN (?)", sliceToExpr(ids)).Where("enabled = ?", true).Scan(ctx); err != nil {
		return nil, err
	}
	return sources, nil
}

func (s *sqlStore) CreateSecret(ctx context.Context, secret *collectorfleettypes.CollectorSecret) error {
	if _, err := s.sqlstore.BunDB().NewInsert().Model(secret).Exec(ctx); err != nil {
		return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "collector secret %q already exists", secret.Name)
	}
	return nil
}

func (s *sqlStore) GetSecret(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorSecret, error) {
	sec := new(collectorfleettypes.CollectorSecret)
	if err := s.sqlstore.BunDB().NewSelect().Model(sec).Where("org_id = ?", orgID).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector secret %q not found", id.StringValue())
	}
	return sec, nil
}

func (s *sqlStore) GetSecretByName(ctx context.Context, orgID valuer.UUID, name string) (*collectorfleettypes.CollectorSecret, error) {
	sec := new(collectorfleettypes.CollectorSecret)
	if err := s.sqlstore.BunDB().NewSelect().Model(sec).Where("org_id = ?", orgID).Where("name = ?", name).Scan(ctx); err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector secret %q not found", name)
	}
	return sec, nil
}

func (s *sqlStore) ListSecrets(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorSecret, error) {
	var secrets []collectorfleettypes.CollectorSecret
	if err := s.sqlstore.BunDB().NewSelect().Model(&secrets).Where("org_id = ?", orgID).OrderExpr("created_at ASC, name ASC").Scan(ctx); err != nil {
		return nil, err
	}
	return secrets, nil
}

func (s *sqlStore) UpdateSecretCiphertext(ctx context.Context, orgID, id valuer.UUID, ciphertext string, updatedAt time.Time) error {
	res, err := s.sqlstore.BunDB().NewUpdate().
		Model((*collectorfleettypes.CollectorSecret)(nil)).
		Set("ciphertext = ?", ciphertext).
		Set("updated_at = ?", updatedAt).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector secret %q not found", id.StringValue())
	}
	return nil
}

func (s *sqlStore) DeleteSecret(ctx context.Context, orgID, id valuer.UUID) error {
	res, err := s.sqlstore.BunDB().NewDelete().
		Model((*collectorfleettypes.CollectorSecret)(nil)).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector secret %q not found", id.StringValue())
	}
	return nil
}

func (s *sqlStore) CreateNextConfigVersion(ctx context.Context, clusterID valuer.UUID, yamlStr, hash, state, createdBy string, now time.Time) (*collectorfleettypes.CollectorConfigVersion, error) {
	var created *collectorfleettypes.CollectorConfigVersion
	err := s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		var maxVer int
		err := db.NewSelect().
			Model((*collectorfleettypes.CollectorConfigVersion)(nil)).
			ColumnExpr("COALESCE(MAX(version), 0)").
			Where("cluster_id = ?", clusterID).
			Scan(txCtx, &maxVer)
		if err != nil {
			return err
		}
		ver := &collectorfleettypes.CollectorConfigVersion{
			Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
			TimeAuditable: types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
			ClusterID:     clusterID,
			Version:       maxVer + 1,
			YAML:          yamlStr,
			Hash:          hash,
			State:         state,
			CreatedBy:     createdBy,
		}
		if _, err := db.NewInsert().Model(ver).Exec(txCtx); err != nil {
			return err
		}
		created = ver
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *sqlStore) GetLatestConfigVersion(ctx context.Context, clusterID valuer.UUID) (*collectorfleettypes.CollectorConfigVersion, error) {
	ver := new(collectorfleettypes.CollectorConfigVersion)
	err := s.sqlstore.BunDB().NewSelect().
		Model(ver).
		Where("cluster_id = ?", clusterID).
		OrderExpr("version DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "no config versions found for cluster %q", clusterID.StringValue())
	}
	return ver, nil
}

func (s *sqlStore) GetConfigVersion(ctx context.Context, clusterID valuer.UUID, version int) (*collectorfleettypes.CollectorConfigVersion, error) {
	ver := new(collectorfleettypes.CollectorConfigVersion)
	err := s.sqlstore.BunDB().NewSelect().
		Model(ver).
		Where("cluster_id = ?", clusterID).
		Where("version = ?", version).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "config version %d not found for cluster %q", version, clusterID.StringValue())
	}
	return ver, nil
}

func (s *sqlStore) ListConfigVersions(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorConfigVersion, error) {
	var versions []collectorfleettypes.CollectorConfigVersion
	err := s.sqlstore.BunDB().NewSelect().
		Model(&versions).
		Where("cluster_id = ?", clusterID).
		OrderExpr("version DESC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return versions, nil
}

// UpdateConfigVersionStateByHash updates only the newest version row matching hash so
// restoring an older config does not overwrite the earlier row's historical state.
func (s *sqlStore) UpdateConfigVersionStateByHash(ctx context.Context, clusterID valuer.UUID, hash, state string, updatedAt time.Time) error {
	ver := new(collectorfleettypes.CollectorConfigVersion)
	err := s.sqlstore.BunDB().NewSelect().
		Model(ver).
		Column("id").
		Where("cluster_id = ?", clusterID).
		Where("hash = ?", hash).
		OrderExpr("version DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		return s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "config version with hash %q not found", hash)
	}
	return s.UpdateConfigVersionStateByID(ctx, ver.ID, state, updatedAt)
}

func (s *sqlStore) UpdateConfigVersionStateByID(ctx context.Context, id valuer.UUID, state string, updatedAt time.Time) error {
	_, err := s.sqlstore.BunDB().NewUpdate().
		Model((*collectorfleettypes.CollectorConfigVersion)(nil)).
		Set("state = ?", state).
		Set("updated_at = ?", updatedAt).
		Where("id = ?", id).
		Exec(ctx)
	return err
}
