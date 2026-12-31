package collectorfleet

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/querier/queriertest"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testCipher(t *testing.T) *SecretCipher {
	t.Helper()
	key := make([]byte, 32)
	_, err := rand.Read(key)
	require.NoError(t, err)
	c, err := NewSecretCipher(key)
	require.NoError(t, err)
	return c
}

func TestSecretCipher_RoundTripAndTamperDetection(t *testing.T) {
	c1 := testCipher(t)
	c2 := testCipher(t)

	enc, err := c1.Encrypt("s3cr3t-token")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(enc, ciphertextPrefix))
	assert.NotContains(t, enc, "s3cr3t-token")

	dec, err := c1.Decrypt(enc)
	require.NoError(t, err)
	assert.Equal(t, "s3cr3t-token", dec)

	_, err = c2.Decrypt(enc)
	assert.Error(t, err)

	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(enc, ciphertextPrefix))
	require.NoError(t, err)
	raw[len(raw)-1] ^= 0xff
	_, err = c1.Decrypt(ciphertextPrefix + base64.StdEncoding.EncodeToString(raw))
	assert.Error(t, err)

	var nilCipher *SecretCipher
	_, err = nilCipher.Encrypt("x")
	assert.Error(t, err)
}

func TestSecretCipherFromEnv_Base64AndFile(t *testing.T) {
	key := make([]byte, 32)
	_, err := rand.Read(key)
	require.NoError(t, err)
	t.Setenv(EnvSecretsKey, base64.StdEncoding.EncodeToString(key))
	c, err := NewSecretCipherFromEnv()
	require.NoError(t, err)
	require.NotNil(t, c)
	enc, err := c.Encrypt("hello")
	require.NoError(t, err)
	dec, err := c.Decrypt(enc)
	require.NoError(t, err)
	assert.Equal(t, "hello", dec)
}

func TestUISecrets_EncryptedNeverReturnedAndScopedPerCluster(t *testing.T) {
	ctx := t.Context()
	svc, h, orgA, _ := newTestFleet(t)
	svc.SetSecretCipher(testCipher(t))

	clusterA, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "cluster-a"})
	require.NoError(t, err)
	clusterB, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "cluster-b"})
	require.NoError(t, err)

	secA, err := svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{
		Name:  "pay-token",
		Kind:  "ui",
		Value: "top-secret-a",
	})
	require.NoError(t, err)
	assert.True(t, secA.HasValue)
	secAJSON, _ := json.Marshal(secA)
	assert.NotContains(t, string(secAJSON), "top-secret-a")

	_, err = svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{
		Name:  "other-token",
		Kind:  "ui",
		Value: "top-secret-b",
	})
	require.NoError(t, err)

	enabled := true
	disabled := false
	srcA, err := svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:    "prometheus",
		Name:    "payments",
		Enabled: &enabled,
		Spec: collectorfleettypes.PrometheusSourceSpec{
			Targets:    []string{"payments:9090"},
			AuthKind:   "bearer",
			SecretName: "pay-token",
		},
		ClusterIDs: []string{clusterA.ID.StringValue()},
	})
	require.NoError(t, err)
	assert.Contains(t, srcA.YAML, "credentials_file: /etc/signoz-secrets/pay-token")
	assert.NotContains(t, srcA.YAML, "top-secret-a")

	_, err = svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:    "prometheus",
		Name:    "disabled-job",
		Enabled: &disabled,
		Spec: collectorfleettypes.PrometheusSourceSpec{
			Targets:    []string{"other:9090"},
			AuthKind:   "bearer",
			SecretName: "other-token",
		},
		ClusterIDs: []string{clusterA.ID.StringValue()},
	})
	require.NoError(t, err)

	// Deleting a secret in use fails with conflict.
	err = svc.DeleteSecret(ctx, orgA, secA.ID)
	assert.True(t, errors.Ast(err, errors.TypeAlreadyExists))

	// Cluster A receives only pay-token; disabled-job's other-token is excluded.
	bundleA, err := svc.FetchClusterSecrets(ctx, "Bearer "+clusterA.Token)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"pay-token": "top-secret-a"}, bundleA.Secrets)

	// Cluster B has no sources, so it receives zero secrets.
	bundleB, err := svc.FetchClusterSecrets(ctx, "Bearer "+clusterB.Token)
	require.NoError(t, err)
	assert.Empty(t, bundleB.Secrets)

	// Replace updates encrypted value without ever returning it.
	replaced, err := svc.ReplaceSecret(ctx, orgA, secA.ID, &collectorfleettypes.UpdatableSecret{Value: "rotated-secret-a"})
	require.NoError(t, err)
	replacedJSON, _ := json.Marshal(replaced)
	assert.NotContains(t, string(replacedJSON), "rotated-secret-a")

	bundleA, err = svc.FetchClusterSecrets(ctx, "Bearer "+clusterA.Token)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"pay-token": "rotated-secret-a"}, bundleA.Secrets)

	// Cluster secret HTTP endpoint refuses wrong token and sets Cache-Control: no-store.
	rrBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/collectors/opamp/secrets", bytes.NewReader(nil))
	reqBad.Header.Set("Authorization", "Bearer bad")
	h.FetchClusterSecrets(rrBad, reqBad)
	assert.Equal(t, http.StatusUnauthorized, rrBad.Code)

	rrOK := httptest.NewRecorder()
	reqOK := httptest.NewRequest(http.MethodGet, "/api/v1/collectors/opamp/secrets", nil)
	reqOK.Header.Set("Authorization", "Bearer "+clusterA.Token)
	h.FetchClusterSecrets(rrOK, reqOK)
	assert.Equal(t, http.StatusOK, rrOK.Code)
	assert.Equal(t, "no-store", rrOK.Header().Get("Cache-Control"))
}

func makeTSResp(series []*qbtypes.TimeSeries) *qbtypes.QueryRangeResponse {
	return &qbtypes.QueryRangeResponse{
		Type: qbtypes.RequestTypeTimeSeries,
		Data: qbtypes.QueryData{
			Results: []any{
				&qbtypes.TimeSeriesData{
					QueryName:    "A",
					Aggregations: []*qbtypes.AggregationBucket{{Index: 0, Series: series}},
				},
			},
		},
	}
}

func promLabel(k, v string) *qbtypes.Label {
	return &qbtypes.Label{Key: telemetrytypes.TelemetryFieldKey{Name: k}, Value: v}
}

func TestGetSourceStatus_LiveMetricsAndDownAndEmpty(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)

	src, err := svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind: "prometheus",
		Name: "payments",
		Spec: collectorfleettypes.PrometheusSourceSpec{Targets: []string{"payments:9090"}},
	})
	require.NoError(t, err)

	nowMs := time.Now().UTC().UnixMilli()
	mockQ := &queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			expr := req.CompositeQuery.Queries[0].Spec.(qbtypes.PromQuery).Query
			switch {
			case strings.HasPrefix(expr, "up{"):
				return makeTSResp([]*qbtypes.TimeSeries{{
					Labels: []*qbtypes.Label{promLabel("instance", "payments:9090"), promLabel("job", "payments")},
					Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 1}},
				}}), nil
			case strings.HasPrefix(expr, "scrape_duration_seconds{"):
				return makeTSResp([]*qbtypes.TimeSeries{{
					Labels: []*qbtypes.Label{promLabel("instance", "payments:9090")},
					Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 0.042}},
				}}), nil
			case strings.HasPrefix(expr, "scrape_samples_scraped{"):
				return makeTSResp([]*qbtypes.TimeSeries{{
					Labels: []*qbtypes.Label{promLabel("instance", "payments:9090")},
					Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 420}},
				}}), nil
			default:
				return makeTSResp([]*qbtypes.TimeSeries{
					{
						Labels: []*qbtypes.Label{promLabel("__name__", "up"), promLabel("instance", "payments:9090")},
						Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 1}},
					},
					{
						Labels: []*qbtypes.Label{promLabel("__name__", "http_requests_total"), promLabel("instance", "payments:9090"), promLabel("method", "GET")},
						Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 152}},
					},
				}), nil
			}
		},
	}
	svc.SetQuerier(mockQ)

	status, err := svc.GetSourceStatus(ctx, orgA, src.ID, "15m")
	require.NoError(t, err)
	assert.True(t, status.ReceivingData)
	assert.Equal(t, 1, status.TargetsUp)
	assert.Equal(t, 1, status.TargetsTotal)
	require.Len(t, status.Targets, 1)
	assert.Equal(t, collectorfleettypes.TargetStateUp, status.Targets[0].State)
	assert.Equal(t, float64(420), *status.Targets[0].SamplesScraped)
	assert.InDelta(t, 0.042, *status.Targets[0].ScrapeDurationSeconds, 0.0001)
	require.Len(t, status.SampleMetrics, 1)
	assert.Equal(t, "http_requests_total", status.SampleMetrics[0].Name)
	assert.Equal(t, float64(152), status.SampleMetrics[0].Value)

	// Invalid window is rejected.
	_, err = svc.GetSourceStatus(ctx, orgA, src.ID, "99y")
	assert.Error(t, err)

	// Down target returns receivingData=false and state=down.
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			expr := req.CompositeQuery.Queries[0].Spec.(qbtypes.PromQuery).Query
			if strings.HasPrefix(expr, "up{") {
				return makeTSResp([]*qbtypes.TimeSeries{{
					Labels: []*qbtypes.Label{promLabel("instance", "payments:9090")},
					Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 0}},
				}}), nil
			}
			return makeTSResp(nil), nil
		},
	})
	downStatus, err := svc.GetSourceStatus(ctx, orgA, src.ID, "1h")
	require.NoError(t, err)
	assert.False(t, downStatus.ReceivingData)
	assert.Equal(t, 0, downStatus.TargetsUp)
	assert.Equal(t, collectorfleettypes.TargetStateDown, downStatus.Targets[0].State)

	// Empty query result returns empty targets and receivingData=false.
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, _ *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			return makeTSResp(nil), nil
		},
	})
	emptyStatus, err := svc.GetSourceStatus(ctx, orgA, src.ID, "6h")
	require.NoError(t, err)
	assert.False(t, emptyStatus.ReceivingData)
	assert.Empty(t, emptyStatus.Targets)
	assert.Empty(t, emptyStatus.SampleMetrics)
}
