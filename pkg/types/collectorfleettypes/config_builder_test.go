package collectorfleettypes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestBuildClusterCollectorYAML_MergeAndDollarEscaping(t *testing.T) {
	cluster := CollectorCluster{
		Name:         "prod$eu",
		DataEndpoint: "https://ingest.example.com:4318/v1/metrics?k=$a",
	}
	sources := []ClusterConfigSource{
		{
			Name: "zeta",
			Spec: PrometheusSourceSpec{
				Targets:        []string{"zeta:9090"},
				MetricsPath:    "/metrics",
				Scheme:         "http",
				ScrapeInterval: "30s",
				AuthKind:       AuthKindBearer,
				SecretName:     "zeta-tok",
				Labels:         map[string]string{"team": "pay$1"},
			},
		},
		{
			Name: "alpha",
			Spec: PrometheusSourceSpec{
				Targets:        []string{"alpha:9090"},
				MetricsPath:    "/metrics",
				Scheme:         "https",
				ScrapeInterval: "15s",
				AuthKind:       AuthKindMTLS,
				CAFile:         "/etc/signoz-secrets/ca.pem",
				CertFile:       "/etc/signoz-secrets/client.pem",
				KeyFile:        "/etc/signoz-secrets/client.key",
			},
		},
	}
	secretFiles := map[string]string{
		"zeta-tok": "/etc/signoz-secrets/zeta-tok",
	}

	raw, hash, err := BuildClusterCollectorYAML(cluster, sources, secretFiles)
	require.NoError(t, err)
	assert.Len(t, hash, 64)

	// Deterministic across input order.
	rawReversed, hashReversed, err := BuildClusterCollectorYAML(cluster, []ClusterConfigSource{sources[1], sources[0]}, secretFiles)
	require.NoError(t, err)
	assert.Equal(t, raw, rawReversed)
	assert.Equal(t, hash, hashReversed)

	// Parse back to verify complete structure.
	var doc map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(raw), &doc))

	receivers := doc["receivers"].(map[string]any)
	promCfg := receivers["prometheus"].(map[string]any)["config"].(map[string]any)
	jobs := promCfg["scrape_configs"].([]any)
	require.Len(t, jobs, 2)
	assert.Equal(t, "alpha", jobs[0].(map[string]any)["job_name"])
	assert.Equal(t, "zeta", jobs[1].(map[string]any)["job_name"])

	// Dollar values are escaped as $$.
	assert.Contains(t, raw, "pay$$1")
	assert.Contains(t, raw, "prod$$eu")
	assert.Contains(t, raw, "k=$$a")

	// Processors and pipeline order: memory_limiter first, then resource/cluster, then batch.
	svc := doc["service"].(map[string]any)
	metricsPipeline := svc["pipelines"].(map[string]any)["metrics"].(map[string]any)
	assert.Equal(t, []any{"memory_limiter", "resource/cluster", "batch"}, metricsPipeline["processors"])
	assert.Equal(t, []any{"prometheus"}, metricsPipeline["receivers"])
	assert.Equal(t, []any{"otlphttp"}, metricsPipeline["exporters"])
}

func TestBuildClusterCollectorYAML_ZeroSourcesUsesNopPipeline(t *testing.T) {
	raw, hash, err := BuildClusterCollectorYAML(CollectorCluster{Name: "empty-cluster"}, nil, nil)
	require.NoError(t, err)
	assert.Len(t, hash, 64)

	var doc map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(raw), &doc))
	metricsPipeline := doc["service"].(map[string]any)["pipelines"].(map[string]any)["metrics"].(map[string]any)
	assert.Equal(t, []any{"nop"}, metricsPipeline["receivers"])
	assert.Equal(t, []any{"nop"}, metricsPipeline["exporters"])
}

func TestSourceSecretRefs_IncludesMTLSCerts(t *testing.T) {
	refs := SourceSecretRefs(PrometheusSourceSpec{
		SecretName: "pay-tok",
		CAFile:     "/etc/signoz-secrets/ca.pem",
		CertFile:   "/etc/signoz-secrets/client.pem",
		KeyFile:    "/etc/signoz-secrets/client.key",
	})
	assert.Equal(t, []string{"pay-tok", "ca.pem", "client.pem", "client.key"}, refs)

	// Duplicate basename and unsafe paths are excluded.
	refs2 := SourceSecretRefs(PrometheusSourceSpec{
		SecretName: "ca.pem",
		CAFile:     "/etc/signoz-secrets/ca.pem",
		CertFile:   "/etc/passwd",
	})
	assert.Equal(t, []string{"ca.pem"}, refs2)
}

func TestEscapeCollectorDollar(t *testing.T) {
	assert.Equal(t, "a$$b$$$$c", EscapeCollectorDollar("a$b$$c"))
	assert.Equal(t, "plain", EscapeCollectorDollar("plain"))
}
