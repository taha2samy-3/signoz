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
