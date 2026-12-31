package collectorfleet

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/querier/queriertest"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/open-telemetry/opamp-go/protobufs"
	"github.com/prometheus/prometheus/promql/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func randomKey(t *testing.T) []byte {
	t.Helper()
	k := make([]byte, 32)
	_, err := rand.Read(k)
	require.NoError(t, err)
	return k
}

func TestSecretCipher_KeyRingRotationAndLegacyV1(t *testing.T) {
	k1 := randomKey(t)
	k2 := randomKey(t)

	c1, err := NewSecretCipherWithKeyRing("1", k1, nil)
	require.NoError(t, err)
	encK1, err := c1.Encrypt("old-secret")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(encK1, "k1:"))

	// Rotate to key 2 while keeping key 1 in previous keys.
	t.Setenv(EnvSecretsKey, base64.StdEncoding.EncodeToString(k2))
	t.Setenv(EnvSecretsKeyID, "2")
	t.Setenv(EnvSecretsPreviousKeys, "1:"+base64.StdEncoding.EncodeToString(k1))

	c2, err := NewSecretCipherFromEnv()
	require.NoError(t, err)
	require.NotNil(t, c2)
	assert.Equal(t, "2", c2.ActiveKeyID())

	// Reads k1 ciphertext and encrypts new secrets with k2.
	decOld, err := c2.Decrypt(encK1)
	require.NoError(t, err)
	assert.Equal(t, "old-secret", decOld)

	encK2, err := c2.Encrypt("new-secret")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(encK2, "k2:"))
	decNew, err := c2.Decrypt(encK2)
	require.NoError(t, err)
	assert.Equal(t, "new-secret", decNew)

	// Legacy v1: prefix decrypts with active key.
	legacy := legacyCiphertextPrefix + strings.TrimPrefix(encK2, "k2:")
	decLegacy, err := c2.Decrypt(legacy)
	require.NoError(t, err)
	assert.Equal(t, "new-secret", decLegacy)

	// Unknown key id fails cleanly.
	_, err = c1.Decrypt(encK2)
	assert.Error(t, err)
}

func TestMTLSCertSecrets_TrackedFetchedAndProtectedFromDelete(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)
	svc.SetSecretCipher(testCipher(t))

	clusterA, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "prod"})
	require.NoError(t, err)
	clusterB, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "staging"})
	require.NoError(t, err)

	ca, err := svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{Name: "mtls-ca", Kind: "ui", FileName: "ca.pem", Value: "CA-DATA"})
	require.NoError(t, err)
	cert, err := svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{Name: "mtls-cert", Kind: "ui", FileName: "client.pem", Value: "CERT-DATA"})
	require.NoError(t, err)
	key, err := svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{Name: "mtls-key", Kind: "ui", FileName: "client.key", Value: "KEY-DATA"})
	require.NoError(t, err)

	enabled := true
	_, err = svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:    "prometheus",
		Name:    "vault-metrics",
		Enabled: &enabled,
		Spec: collectorfleettypes.PrometheusSourceSpec{
			Targets:  []string{"vault:8200"},
			Scheme:   "https",
			AuthKind: "mtls",
			CAFile:   "/etc/signoz-secrets/ca.pem",
			CertFile: "/etc/signoz-secrets/client.pem",
			KeyFile:  "/etc/signoz-secrets/client.key",
		},
		ClusterIDs: []string{clusterA.ID.StringValue()},
	})
	require.NoError(t, err)

	// ListSecrets shows usedBy for all three cert secrets.
	secrets, err := svc.ListSecrets(ctx, orgA)
	require.NoError(t, err)
	for _, s := range secrets {
		assert.Equal(t, []string{"vault-metrics"}, s.UsedBy, "secret %s should be marked used", s.Name)
	}

	// None of the three cert secrets may be deleted while referenced.
	for _, secID := range []valuer.UUID{ca.ID, cert.ID, key.ID} {
		err = svc.DeleteSecret(ctx, orgA, secID)
		assert.True(t, errors.Ast(err, errors.TypeAlreadyExists))
	}

	// Cluster A receives all three mTLS files; Cluster B receives none.
	bundleA, err := svc.FetchClusterSecrets(ctx, "Bearer "+clusterA.Token)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"ca.pem":     "CA-DATA",
		"client.pem": "CERT-DATA",
		"client.key": "KEY-DATA",
	}, bundleA.Secrets)

	bundleB, err := svc.FetchClusterSecrets(ctx, "Bearer "+clusterB.Token)
	require.NoError(t, err)
	assert.Empty(t, bundleB.Secrets)
}

func readOpAMPFrame(t *testing.T, conn *websocket.Conn) *protobufs.ServerToAgent {
	t.Helper()
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
	_, reply, err := conn.ReadMessage()
	require.NoError(t, err)
	if len(reply) > 0 && reply[0] == 0x00 {
		reply = reply[1:]
	}
	var s2a protobufs.ServerToAgent
	require.NoError(t, proto.Unmarshal(reply, &s2a))
	return &s2a
}

func sendOpAMPFrame(t *testing.T, conn *websocket.Conn, msg *protobufs.AgentToServer) {
	t.Helper()
	payload, err := proto.Marshal(msg)
	require.NoError(t, err)
	require.NoError(t, conn.WriteMessage(websocket.BinaryMessage, append([]byte{0x00}, payload...)))
}

func TestOpAMP_RemoteConfigApplyAckFailAndRestore(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)

	cluster, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{
		Name:         "prod",
		DataEndpoint: "https://ingest.local:4318",
	})
	require.NoError(t, err)

	enabled := true
	src, err := svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:       "prometheus",
		Name:       "payments",
		Enabled:    &enabled,
		Spec:       collectorfleettypes.PrometheusSourceSpec{Targets: []string{"payments:9090"}},
		ClusterIDs: []string{cluster.ID.StringValue()},
	})
	require.NoError(t, err)

	srv := httptest.NewUnstartedServer(svc.OpAMPHandler())
	srv.Config.ConnContext = svc.OpAMPConnContext()
	srv.Start()
	t.Cleanup(srv.Close)
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")

	uid := valuer.GenerateUUID()
	uidBytes, err := uid.MarshalBinary()
	require.NoError(t, err)

	// Apply while offline stores v1 as pending.
	v1, err := svc.ApplyClusterConfig(ctx, orgA, "admin-1", cluster.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, v1.Version)
	assert.Equal(t, collectorfleettypes.VersionStatePending, v1.State)
	assert.Equal(t, "admin-1", v1.CreatedBy)
	assert.Contains(t, v1.YAML, "job_name: payments")
	assert.Contains(t, v1.YAML, "k8s.cluster.name")

	// Connecting agent receives OffersRemoteConfig and v1 immediately.
	headers := http.Header{"Authorization": []string{"Bearer " + cluster.Token}}
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL, headers)
	if resp != nil {
		_ = resp.Body.Close()
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	sendOpAMPFrame(t, conn, &protobufs.AgentToServer{InstanceUid: uidBytes})
	s2a := readOpAMPFrame(t, conn)
	assert.NotZero(t, s2a.GetCapabilities()&uint64(protobufs.ServerCapabilities_ServerCapabilities_OffersRemoteConfig))
	require.NotNil(t, s2a.GetRemoteConfig())
	assert.Equal(t, v1.YAML, string(s2a.GetRemoteConfig().GetConfig().GetConfigMap()[opampConfigFileName].GetBody()))
	assert.Equal(t, v1.Hash, hex.EncodeToString(s2a.GetRemoteConfig().GetConfigHash()))

	// Agent replies APPLIED -> v1 transitions to applied.
	sendOpAMPFrame(t, conn, &protobufs.AgentToServer{
		InstanceUid: uidBytes,
		RemoteConfigStatus: &protobufs.RemoteConfigStatus{
			LastRemoteConfigHash: s2a.GetRemoteConfig().GetConfigHash(),
			Status:               protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLIED,
		},
	})
	replyAck := readOpAMPFrame(t, conn)
	assert.Nil(t, replyAck.GetRemoteConfig(), "already-applied config should not be resent")

	versions, err := svc.ListClusterVersions(ctx, orgA, cluster.ID)
	require.NoError(t, err)
	require.Len(t, versions, 1)
	assert.Equal(t, collectorfleettypes.VersionStateApplied, versions[0].State)

	// Update source and Apply v2 while connected -> pushed immediately over WS.
	_, err = svc.UpdateSource(ctx, orgA, src.ID, &collectorfleettypes.UpdatableSource{
		Name:       "payments",
		Enabled:    &enabled,
		Spec:       collectorfleettypes.PrometheusSourceSpec{Targets: []string{"payments-v2:9090"}},
		ClusterIDs: []string{cluster.ID.StringValue()},
	})
	require.NoError(t, err)

	v2, err := svc.ApplyClusterConfig(ctx, orgA, "admin-2", cluster.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, v2.Version)
	assert.Equal(t, collectorfleettypes.VersionStateSent, v2.State)
	assert.Contains(t, v2.YAML, "payments-v2:9090")

	pushedV2 := readOpAMPFrame(t, conn)
	require.NotNil(t, pushedV2.GetRemoteConfig())
	assert.Equal(t, v2.Hash, hex.EncodeToString(pushedV2.GetRemoteConfig().GetConfigHash()))

	// Agent replies FAILED -> v2 becomes failed.
	sendOpAMPFrame(t, conn, &protobufs.AgentToServer{
		InstanceUid: uidBytes,
		RemoteConfigStatus: &protobufs.RemoteConfigStatus{
			LastRemoteConfigHash: pushedV2.GetRemoteConfig().GetConfigHash(),
			Status:               protobufs.RemoteConfigStatuses_RemoteConfigStatuses_FAILED,
		},
	})
	_ = readOpAMPFrame(t, conn)

	// Restore v1 creates a new v3 with v1's YAML and pushes it; v1/v2 keep their historical states.
	v3, err := svc.RestoreClusterVersion(ctx, orgA, "admin-3", cluster.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, 3, v3.Version)
	assert.Equal(t, v1.Hash, v3.Hash)
	assert.Equal(t, collectorfleettypes.VersionStateSent, v3.State)

	pushedV3 := readOpAMPFrame(t, conn)
	require.NotNil(t, pushedV3.GetRemoteConfig())
	assert.Equal(t, v1.YAML, string(pushedV3.GetRemoteConfig().GetConfig().GetConfigMap()[opampConfigFileName].GetBody()))

	sendOpAMPFrame(t, conn, &protobufs.AgentToServer{
		InstanceUid: uidBytes,
		RemoteConfigStatus: &protobufs.RemoteConfigStatus{
			LastRemoteConfigHash: pushedV3.GetRemoteConfig().GetConfigHash(),
			Status:               protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLIED,
		},
	})
	_ = readOpAMPFrame(t, conn)

	versions, err = svc.ListClusterVersions(ctx, orgA, cluster.ID)
	require.NoError(t, err)
	require.Len(t, versions, 3)
	assert.Equal(t, collectorfleettypes.VersionStateApplied, versions[0].State) // v3
	assert.Equal(t, collectorfleettypes.VersionStateFailed, versions[1].State)  // v2
	assert.Equal(t, collectorfleettypes.VersionStateApplied, versions[2].State) // v1
}

func TestGetSourceStatus_SeparatesClustersAndParsesPromQLSelector(t *testing.T) {
	// Verify Prometheus v3 PromQL parser accepts the dotted UTF-8 matcher we build.
	_, err := parser.NewParser(parser.Options{}).ParseExpr(`up{job="payments","k8s.cluster.name"="prod"}`)
	require.NoError(t, err)

	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)
	src, err := svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind: "prometheus",
		Name: "payments",
		Spec: collectorfleettypes.PrometheusSourceSpec{Targets: []string{"payments:9090"}},
	})
	require.NoError(t, err)

	nowMs := time.Now().UTC().UnixMilli()
	var seenExprs []string
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			expr := req.CompositeQuery.Queries[0].Spec.(qbtypes.PromQuery).Query
			seenExprs = append(seenExprs, expr)
			if strings.HasPrefix(expr, "up{") {
				if strings.Contains(expr, `"k8s.cluster.name"="prod"`) {
					return makeTSResp([]*qbtypes.TimeSeries{{
						Labels: []*qbtypes.Label{
							promLabel("instance", "payments:9090"),
							promLabel("k8s.cluster.name", "prod"),
						},
						Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 1}},
					}}), nil
				}
				return makeTSResp([]*qbtypes.TimeSeries{
					{
						Labels: []*qbtypes.Label{
							promLabel("instance", "payments:9090"),
							promLabel("k8s.cluster.name", "prod"),
						},
						Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 1}},
					},
					{
						Labels: []*qbtypes.Label{
							promLabel("instance", "payments:9090"),
							promLabel("k8s.cluster.name", "staging"),
						},
						Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 0}},
					},
				}), nil
			}
			return makeTSResp(nil), nil
		},
	})

	all, err := svc.GetSourceStatus(ctx, orgA, src.ID, "15m", "")
	require.NoError(t, err)
	assert.Equal(t, 2, all.TargetsTotal)
	assert.Equal(t, 1, all.TargetsUp)
	assert.Equal(t, "prod", all.Targets[0].Cluster)
	assert.Equal(t, collectorfleettypes.TargetStateUp, all.Targets[0].State)
	assert.Equal(t, "staging", all.Targets[1].Cluster)
	assert.Equal(t, collectorfleettypes.TargetStateDown, all.Targets[1].State)

	onlyProd, err := svc.GetSourceStatus(ctx, orgA, src.ID, "15m", "prod")
	require.NoError(t, err)
	assert.Equal(t, 1, onlyProd.TargetsTotal)
	assert.Equal(t, 1, onlyProd.TargetsUp)
	assert.Equal(t, "prod", onlyProd.Targets[0].Cluster)
	assert.Contains(t, seenExprs, `up{job="payments","k8s.cluster.name"="prod"}`)
}

func TestHandler_YAMLVisibilityByRole(t *testing.T) {
	ctx := t.Context()
	svc, h, orgA, _ := newTestFleet(t)

	cluster, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "prod"})
	require.NoError(t, err)
	src, err := svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:       "prometheus",
		Name:       "payments",
		Spec:       collectorfleettypes.PrometheusSourceSpec{Targets: []string{"payments:9090"}},
		ClusterIDs: []string{cluster.ID.StringValue()},
	})
	require.NoError(t, err)
	_, err = svc.ApplyClusterConfig(ctx, orgA, "admin", cluster.ID)
	require.NoError(t, err)

	router := mux.NewRouter()
	router.HandleFunc("/sources", h.ListSources).Methods(http.MethodGet)
	router.HandleFunc("/sources/{id}", h.GetSource).Methods(http.MethodGet)
	router.HandleFunc("/clusters/{id}/versions", h.ListClusterVersions).Methods(http.MethodGet)

	call := func(path string, allowYAML bool) string {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rctx := authtypes.NewContextWithClaims(req.Context(), authtypes.Claims{OrgID: orgA.StringValue(), UserID: "u1"})
		rctx = ContextWithCanViewYAML(rctx, allowYAML)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req.WithContext(rctx))
		require.Equal(t, http.StatusOK, rr.Code)
		return rr.Body.String()
	}

	// Viewer cannot see YAML on any read endpoint.
	assert.NotContains(t, call("/sources", false), "scrape_configs")
	assert.NotContains(t, call("/sources/"+src.ID.StringValue(), false), "scrape_configs")
	assert.NotContains(t, call("/clusters/"+cluster.ID.StringValue()+"/versions", false), "scrape_configs")

	// Editor/Admin can see YAML.
	var listEnv struct {
		Data []collectorfleettypes.GettableSource `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(call("/sources", true)), &listEnv))
	require.Len(t, listEnv.Data, 1)
	assert.Contains(t, listEnv.Data[0].YAML, "scrape_configs")
	assert.Contains(t, call("/sources/"+src.ID.StringValue(), true), "scrape_configs")
	assert.Contains(t, call("/clusters/"+cluster.ID.StringValue()+"/versions", true), "scrape_configs")
}
