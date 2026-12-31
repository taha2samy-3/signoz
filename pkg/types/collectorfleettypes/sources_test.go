package collectorfleettypes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateAndBuildPrometheusYAML_AllAuthKinds(t *testing.T) {
	cases := []struct {
		name       string
		spec       PrometheusSourceSpec
		secretPath string
		want       []string
	}{
		{
			name: "none",
			spec: PrometheusSourceSpec{Targets: []string{"api:9090"}},
			want: []string{"job_name: payments", "scrape_interval: 30s", "metrics_path: /metrics", "scheme: http"},
		},
		{
			name:       "bearer",
			spec:       PrometheusSourceSpec{Targets: []string{"payments:9090"}, Scheme: "https", AuthKind: "bearer", SecretName: "pay-tok"},
			secretPath: "/etc/signoz-secrets/pay-tok",
			want:       []string{"type: Bearer", "credentials_file: /etc/signoz-secrets/pay-tok"},
		},
		{
			name:       "basic",
			spec:       PrometheusSourceSpec{Targets: []string{"db:9187"}, AuthKind: "basic", Username: "metrics", SecretName: "db-pass"},
			secretPath: "/etc/signoz-secrets/db-pass",
			want:       []string{"username: metrics", "password_file: /etc/signoz-secrets/db-pass"},
		},
		{
			name:       "oauth2",
			spec:       PrometheusSourceSpec{Targets: []string{"svc:9090"}, AuthKind: "oauth2", ClientID: "cid", SecretName: "oauth-sec", TokenURL: "https://auth.example.com/token"},
			secretPath: "/etc/signoz-secrets/oauth-sec",
			want:       []string{"client_id: cid", "client_secret_file: /etc/signoz-secrets/oauth-sec", "token_url: https://auth.example.com/token"},
		},
		{
			name: "mtls",
			spec: PrometheusSourceSpec{
				Targets:  []string{"secure:9090"},
				Scheme:   "https",
				AuthKind: "mtls",
				CAFile:   "/etc/signoz-secrets/ca.pem",
				CertFile: "/etc/signoz-secrets/client.pem",
				KeyFile:  "/etc/signoz-secrets/client.key",
			},
			want: []string{"ca_file: /etc/signoz-secrets/ca.pem", "cert_file: /etc/signoz-secrets/client.pem", "key_file: /etc/signoz-secrets/client.key"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			name, norm, err := ValidateAndNormalizeSource("prometheus", "payments", tc.spec)
			require.NoError(t, err)
			out, err := BuildPrometheusYAML(name, norm, tc.secretPath)
			require.NoError(t, err)
			for _, substr := range tc.want {
				assert.Contains(t, out, substr)
			}
		})
	}
}

func TestValidateSource_RejectsUnsafeInputs(t *testing.T) {
	cases := []struct {
		name string
		job  string
		spec PrometheusSourceSpec
	}{
		{"env expansion in target", "ok", PrometheusSourceSpec{Targets: []string{"${env:HOST}:9090"}}},
		{"scheme in target", "ok", PrometheusSourceSpec{Targets: []string{"http://api:9090"}}},
		{"bad metricsPath", "ok", PrometheusSourceSpec{Targets: []string{"api:9090"}, MetricsPath: "metrics"}},
		{"bad scheme", "ok", PrometheusSourceSpec{Targets: []string{"api:9090"}, Scheme: "ftp"}},
		{"too short interval", "ok", PrometheusSourceSpec{Targets: []string{"api:9090"}, ScrapeInterval: "1s"}},
		{"timeout exceeds interval", "ok", PrometheusSourceSpec{Targets: []string{"api:9090"}, ScrapeInterval: "10s", ScrapeTimeout: "20s"}},
		{"outside secret path", "ok", PrometheusSourceSpec{Targets: []string{"api:9090"}, AuthKind: "mtls", CAFile: "/etc/passwd"}},
		{"traversal secret path", "ok", PrometheusSourceSpec{Targets: []string{"api:9090"}, AuthKind: "mtls", CAFile: "/etc/signoz-secrets/../passwd"}},
		{"bad label key", "ok", PrometheusSourceSpec{Targets: []string{"api:9090"}, Labels: map[string]string{"bad-key": "v"}}},
		{"unsupported kind", "ok", PrometheusSourceSpec{Targets: []string{"api:9090"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kind := "prometheus"
			if tc.name == "unsupported kind" {
				kind = "postgres"
			}
			_, _, err := ValidateAndNormalizeSource(kind, tc.job, tc.spec)
			assert.Error(t, err)
		})
	}
}

func TestValidateSecretFileName(t *testing.T) {
	name, err := ValidateSecretFileName("payments-token")
	require.NoError(t, err)
	assert.Equal(t, "payments-token", name)

	for _, bad := range []string{"", "../secret", "a/b", "${env:TOK}", "bad name"} {
		_, err := ValidateSecretFileName(bad)
		assert.Error(t, err, "expected %q to fail", bad)
	}
}

func TestValidateSecretInput_UIAndK8s(t *testing.T) {
	name, kind, fileName, err := ValidateSecretInput(PostableSecret{Name: "payments-token", Kind: "ui", Value: "super-secret"})
	require.NoError(t, err)
	assert.Equal(t, "payments-token", name)
	assert.Equal(t, SecretKindUI, kind)
	assert.Equal(t, "payments-token", fileName)

	_, _, _, err = ValidateSecretInput(PostableSecret{Name: "payments-token", Kind: "ui"})
	assert.Error(t, err)

	_, _, _, err = ValidateSecretInput(PostableSecret{Name: "payments-token", Kind: "k8s", Value: "nope"})
	assert.Error(t, err)

	_, kind, _, err = ValidateSecretInput(PostableSecret{Name: "k8s-tok", Kind: "k8s", FileName: "k8s-tok"})
	require.NoError(t, err)
	assert.Equal(t, SecretKindK8s, kind)
}
