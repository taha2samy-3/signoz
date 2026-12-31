package sqlmigration

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlschema/sqlitesqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/sqlstore/sqlitesqlstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddCollectorFleet(t *testing.T) {
	ctx := t.Context()
	settings := factorytest.NewSettings()
	store, err := sqlitesqlstore.New(ctx, settings, sqlstore.Config{
		Provider:   "sqlite",
		Connection: sqlstore.ConnectionConfig{MaxOpenConns: 1},
		Sqlite: sqlstore.SqliteConfig{
			Path:            filepath.Join(t.TempDir(), "test.db"),
			Mode:            "wal",
			BusyTimeout:     5 * time.Second,
			TransactionMode: "deferred",
		},
	})
	require.NoError(t, err)

	db := store.BunDB()
	_, err = db.ExecContext(ctx, `CREATE TABLE organizations (id TEXT PRIMARY KEY)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO organizations (id) VALUES ('org-1')`)
	require.NoError(t, err)

	schema, err := sqlitesqlschema.New(ctx, settings, sqlschema.Config{}, store)
	require.NoError(t, err)
	migration, err := NewAddCollectorFleetFactory(store, schema).New(ctx, settings, Config{})
	require.NoError(t, err)

	require.NoError(t, migration.Up(ctx, db))
	require.NoError(t, migration.Up(ctx, db), "the migration must be idempotent")

	testCases := []struct {
		name  string
		query string
		pass  bool
	}{
		{"Cluster", `INSERT INTO collector_cluster (id, org_id, name, token_hash, data_endpoint, created_at, updated_at) VALUES ('c1', 'org-1', 'prod', 'hash-1', 'https://ingest:4318', '2027-01-01', '2027-01-01')`, true},
		{"DuplicateClusterNameInOrg", `INSERT INTO collector_cluster (id, org_id, name, token_hash, data_endpoint, created_at, updated_at) VALUES ('c2', 'org-1', 'prod', 'hash-2', '', '2027-01-01', '2027-01-01')`, false},
		{"DuplicateClusterTokenHash", `INSERT INTO collector_cluster (id, org_id, name, token_hash, data_endpoint, created_at, updated_at) VALUES ('c3', 'org-1', 'staging', 'hash-1', '', '2027-01-01', '2027-01-01')`, false},
		{"ClusterUnknownOrg", `INSERT INTO collector_cluster (id, org_id, name, token_hash, data_endpoint, created_at, updated_at) VALUES ('c4', 'org-x', 'dev', 'hash-4', '', '2027-01-01', '2027-01-01')`, false},
		{"Instance", `INSERT INTO collector_instance (id, cluster_id, instance_uid, version, state, last_seen_at, last_error, created_at, updated_at) VALUES ('i1', 'c1', 'uid-1', '0.120.0', 'connected', '2027-01-01', '', '2027-01-01', '2027-01-01')`, true},
		{"DuplicateInstanceInCluster", `INSERT INTO collector_instance (id, cluster_id, instance_uid, version, state, last_seen_at, last_error, created_at, updated_at) VALUES ('i2', 'c1', 'uid-1', '0.120.0', 'connected', '2027-01-01', '', '2027-01-01', '2027-01-01')`, false},
		{"InstanceUnknownCluster", `INSERT INTO collector_instance (id, cluster_id, instance_uid, version, state, last_seen_at, last_error, created_at, updated_at) VALUES ('i3', 'c-x', 'uid-2', '0.120.0', 'connected', '2027-01-01', '', '2027-01-01', '2027-01-01')`, false},
		{"Source", `INSERT INTO collector_source (id, org_id, kind, name, spec, enabled, created_at, updated_at) VALUES ('s1', 'org-1', 'prometheus', 'payments', '{}', TRUE, '2027-01-01', '2027-01-01')`, true},
		{"SourceClusterLink", `INSERT INTO collector_source_cluster (source_id, cluster_id) VALUES ('s1', 'c1')`, true},
		{"DuplicateSourceClusterLink", `INSERT INTO collector_source_cluster (source_id, cluster_id) VALUES ('s1', 'c1')`, false},
		{"Secret", `INSERT INTO collector_secret (id, org_id, name, kind, file_name, ciphertext, created_at, updated_at) VALUES ('sec1', 'org-1', 'payments-token', 'k8s', 'payments-token', '', '2027-01-01', '2027-01-01')`, true},
		{"DuplicateSecretNameInOrg", `INSERT INTO collector_secret (id, org_id, name, kind, file_name, ciphertext, created_at, updated_at) VALUES ('sec2', 'org-1', 'payments-token', 'k8s', 'payments-token', '', '2027-01-01', '2027-01-01')`, false},
		{"ConfigVersion", `INSERT INTO collector_config_version (id, cluster_id, version, yaml, hash, state, created_by, created_at, updated_at) VALUES ('v1', 'c1', 1, '', 'abc', 'pending', 'user-1', '2027-01-01', '2027-01-01')`, true},
		{"DuplicateConfigVersion", `INSERT INTO collector_config_version (id, cluster_id, version, yaml, hash, state, created_by, created_at, updated_at) VALUES ('v2', 'c1', 1, '', 'def', 'pending', 'user-1', '2027-01-01', '2027-01-01')`, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.ExecContext(ctx, tc.query)
			assert.Equal(t, tc.pass, err == nil, "error: %v", err)
		})
	}
}
