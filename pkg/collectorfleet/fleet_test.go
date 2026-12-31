package collectorfleet

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/sqlmigration"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlschema/sqlitesqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/sqlstore/sqlitesqlstore"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/open-telemetry/opamp-go/protobufs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func newTestFleet(t *testing.T) (Service, Handler, valuer.UUID, valuer.UUID) {
	t.Helper()
	ctx := t.Context()
	settings := factorytest.NewSettings()
	store, err := sqlitesqlstore.New(ctx, settings, sqlstore.Config{
		Provider:   "sqlite",
		Connection: sqlstore.ConnectionConfig{MaxOpenConns: 1},
		Sqlite: sqlstore.SqliteConfig{
			Path:            filepath.Join(t.TempDir(), "fleet.db"),
			Mode:            "wal",
			BusyTimeout:     5 * time.Second,
			TransactionMode: "deferred",
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.SQLDB().Close() })

	orgA := valuer.GenerateUUID()
	orgB := valuer.GenerateUUID()
	db := store.BunDB()
	_, err = db.ExecContext(ctx, `CREATE TABLE organizations (id TEXT PRIMARY KEY)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO organizations (id) VALUES (?), (?)`, orgA.StringValue(), orgB.StringValue())
	require.NoError(t, err)

	schema, err := sqlitesqlschema.New(ctx, settings, sqlschema.Config{}, store)
	require.NoError(t, err)
	mig, err := sqlmigration.NewAddCollectorFleetFactory(store, schema).New(ctx, settings, sqlmigration.Config{})
	require.NoError(t, err)
	require.NoError(t, mig.Up(ctx, db))

	svc := NewService(NewStore(store), nil)
	return svc, NewHandler(svc), orgA, orgB
}

func startWSAgent(t *testing.T, wsURL, token, version string, uid valuer.UUID, healthy bool, lastErr string) *websocket.Conn {
	t.Helper()
	headers := http.Header{}
	if token != "" {
		headers.Set("Authorization", "Bearer "+token)
	}
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL, headers)
	if resp != nil {
		_ = resp.Body.Close()
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	uidBytes, err := uid.MarshalBinary()
	require.NoError(t, err)
	payload, err := proto.Marshal(&protobufs.AgentToServer{
		InstanceUid: uidBytes,
		AgentDescription: &protobufs.AgentDescription{
			IdentifyingAttributes: []*protobufs.KeyValue{{
				Key:   "service.version",
				Value: &protobufs.AnyValue{Value: &protobufs.AnyValue_StringValue{StringValue: version}},
			}},
		},
		Health: &protobufs.ComponentHealth{
			Healthy:   healthy,
			LastError: lastErr,
		},
	})
	require.NoError(t, err)
	frame := append([]byte{0x00}, payload...)
	require.NoError(t, conn.WriteMessage(websocket.BinaryMessage, frame))

	// Wait for ServerToAgent response so DB state is guaranteed written.
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
	_, reply, err := conn.ReadMessage()
	require.NoError(t, err)
	require.NotEmpty(t, reply)
	if reply[0] == 0x00 {
		reply = reply[1:]
	}
	var s2a protobufs.ServerToAgent
	require.NoError(t, proto.Unmarshal(reply, &s2a))
	assert.Equal(t, uidBytes, s2a.GetInstanceUid())
	assert.Nil(t, s2a.GetErrorResponse())
	_ = conn.SetReadDeadline(time.Time{})
	return conn
}

func TestOpAMP_AuthIsolationStateAndTokenRotation(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)

	clusterA, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "prod", DataEndpoint: "https://ingest:4318"})
	require.NoError(t, err)
	clusterB, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "staging", DataEndpoint: "https://ingest:4318"})
	require.NoError(t, err)

	srv := httptest.NewUnstartedServer(svc.OpAMPHandler())
	srv.Config.ConnContext = svc.OpAMPConnContext()
	srv.Start()
	t.Cleanup(srv.Close)
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")

	// Missing and wrong tokens are rejected with 401 over WebSocket and HTTP.
	_, respMissingWS, err := websocket.DefaultDialer.Dial(wsURL, nil)
	assert.Error(t, err)
	require.NotNil(t, respMissingWS)
	_ = respMissingWS.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, respMissingWS.StatusCode)

	wrongHeaders := http.Header{}
	wrongHeaders.Set("Authorization", "Bearer sgz_col_wrong")
	_, respWrongWS, err := websocket.DefaultDialer.Dial(wsURL, wrongHeaders)
	assert.Error(t, err)
	require.NotNil(t, respWrongWS)
	_ = respWrongWS.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, respWrongWS.StatusCode)

	// Two clusters connect with separate tokens and report distinct states.
	uidA := valuer.GenerateUUID()
	uidB := valuer.GenerateUUID()
	agentA := startWSAgent(t, wsURL, clusterA.Token, "0.120.0", uidA, true, "")
	agentB := startWSAgent(t, wsURL, clusterB.Token, "0.121.0", uidB, false, "scrape timeout")

	gotA, err := svc.GetCluster(ctx, orgA, clusterA.ID)
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.StateConnected, gotA.State)
	require.Len(t, gotA.Collectors, 1)
	assert.Equal(t, uidA.StringValue(), gotA.Collectors[0].InstanceUID)
	assert.Equal(t, "0.120.0", gotA.Collectors[0].Version)
	assert.Equal(t, collectorfleettypes.StateConnected, gotA.Collectors[0].State)
	assert.Equal(t, 1, gotA.ConnectedCount)

	gotB, err := svc.GetCluster(ctx, orgA, clusterB.ID)
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.StateError, gotB.State)
	require.Len(t, gotB.Collectors, 1)
	assert.Equal(t, uidB.StringValue(), gotB.Collectors[0].InstanceUID)
	assert.Equal(t, "0.121.0", gotB.Collectors[0].Version)
	assert.Equal(t, collectorfleettypes.StateError, gotB.Collectors[0].State)
	assert.Equal(t, "scrape timeout", gotB.Collectors[0].LastError)

	// Disconnecting Cluster A marks only Cluster A disconnected; Cluster B keeps its error state.
	require.NoError(t, agentA.Close())
	require.Eventually(t, func() bool {
		c, err := svc.GetCluster(ctx, orgA, clusterA.ID)
		return err == nil && c.State == collectorfleettypes.StateDisconnected
	}, 5*time.Second, 25*time.Millisecond)

	gotB, err = svc.GetCluster(ctx, orgA, clusterB.ID)
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.StateError, gotB.State)

	// Rotating Cluster B's token drops its live socket and rejects the old token.
	rotated, err := svc.RotateClusterToken(ctx, orgA, clusterB.ID)
	require.NoError(t, err)
	assert.NotEqual(t, clusterB.Token, rotated.Token)
	require.Eventually(t, func() bool {
		c, err := svc.GetCluster(ctx, orgA, clusterB.ID)
		return err == nil && c.State == collectorfleettypes.StateDisconnected
	}, 5*time.Second, 25*time.Millisecond)

	oldHeaders := http.Header{}
	oldHeaders.Set("Authorization", "Bearer "+clusterB.Token)
	_, respOldWS, err := websocket.DefaultDialer.Dial(wsURL, oldHeaders)
	assert.Error(t, err)
	require.NotNil(t, respOldWS)
	_ = respOldWS.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, respOldWS.StatusCode)

	_ = agentB.Close()

	// New token works over plain HTTP protobuf without flickering to disconnected.
	uidHTTP := valuer.GenerateUUID()
	uidBytes, err := uidHTTP.MarshalBinary()
	require.NoError(t, err)
	msgBytes, err := proto.Marshal(&protobufs.AgentToServer{
		InstanceUid: uidBytes,
		AgentDescription: &protobufs.AgentDescription{
			IdentifyingAttributes: []*protobufs.KeyValue{{
				Key:   "service.version",
				Value: &protobufs.AnyValue{Value: &protobufs.AnyValue_StringValue{StringValue: "0.122.0"}},
			}},
		},
	})
	require.NoError(t, err)
	reqNew, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL, bytes.NewReader(msgBytes))
	reqNew.Header.Set("Authorization", "Bearer "+rotated.Token)
	reqNew.Header.Set("Content-Type", opampProtobufContentType)
	respNew, err := http.DefaultClient.Do(reqNew)
	require.NoError(t, err)
	_ = respNew.Body.Close()
	assert.Equal(t, http.StatusOK, respNew.StatusCode)

	gotB, err = svc.GetCluster(ctx, orgA, clusterB.ID)
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.StateConnected, gotB.State)
	assert.Equal(t, 1, gotB.ConnectedCount)
}

func TestClusterCRUD_OrgIsolationAndHandlerTokenVisibility(t *testing.T) {
	ctx := t.Context()
	svc, h, orgA, orgB := newTestFleet(t)

	// Org B cannot read, update, rotate, or delete Org A's cluster.
	created, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "eu-prod", DataEndpoint: "https://ingest:4318"})
	require.NoError(t, err)
	_, err = svc.GetCluster(ctx, orgB, created.ID)
	assert.True(t, errors.Ast(err, errors.TypeNotFound))
	_, err = svc.UpdateCluster(ctx, orgB, created.ID, &collectorfleettypes.UpdatableCluster{Name: "hijack"})
	assert.True(t, errors.Ast(err, errors.TypeNotFound))
	_, err = svc.RotateClusterToken(ctx, orgB, created.ID)
	assert.True(t, errors.Ast(err, errors.TypeNotFound))
	err = svc.DeleteCluster(ctx, orgB, created.ID)
	assert.True(t, errors.Ast(err, errors.TypeNotFound))

	// HTTP handler returns token once with no-store, and omits token on GET.
	router := mux.NewRouter()
	router.HandleFunc("/clusters", h.CreateCluster).Methods(http.MethodPost)
	router.HandleFunc("/clusters", h.ListClusters).Methods(http.MethodGet)
	router.HandleFunc("/clusters/{id}", h.GetCluster).Methods(http.MethodGet)
	router.HandleFunc("/clusters/{id}", h.DeleteCluster).Methods(http.MethodDelete)

	withClaims := func(req *http.Request) *http.Request {
		claims := authtypes.Claims{OrgID: orgA.StringValue(), UserID: valuer.GenerateUUID().StringValue()}
		return req.WithContext(authtypes.NewContextWithClaims(req.Context(), claims))
	}

	rrCreate := httptest.NewRecorder()
	reqCreate := withClaims(httptest.NewRequest(http.MethodPost, "/clusters", strings.NewReader(`{"name":"us-prod","dataEndpoint":"https://ingest:4318"}`)))
	router.ServeHTTP(rrCreate, reqCreate)
	assert.Equal(t, http.StatusCreated, rrCreate.Code)
	assert.Equal(t, "no-store", rrCreate.Header().Get("Cache-Control"))
	assert.Contains(t, rrCreate.Body.String(), collectorfleettypes.TokenPrefix)

	var createEnv struct {
		Data collectorfleettypes.GettableClusterWithToken `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rrCreate.Body.Bytes(), &createEnv))

	rrGet := httptest.NewRecorder()
	router.ServeHTTP(rrGet, withClaims(httptest.NewRequest(http.MethodGet, "/clusters/"+createEnv.Data.ID.StringValue(), nil)))
	assert.Equal(t, http.StatusOK, rrGet.Code)
	assert.NotContains(t, rrGet.Body.String(), createEnv.Data.Token)
	assert.NotContains(t, rrGet.Body.String(), "tokenHash")

	rrDel := httptest.NewRecorder()
	router.ServeHTTP(rrDel, withClaims(httptest.NewRequest(http.MethodDelete, "/clusters/"+createEnv.Data.ID.StringValue(), nil)))
	assert.Equal(t, http.StatusNoContent, rrDel.Code)

	rrMissing := httptest.NewRecorder()
	router.ServeHTTP(rrMissing, withClaims(httptest.NewRequest(http.MethodGet, "/clusters/"+createEnv.Data.ID.StringValue(), nil)))
	assert.Equal(t, http.StatusNotFound, rrMissing.Code)
}
