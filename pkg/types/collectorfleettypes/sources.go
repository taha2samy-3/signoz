package collectorfleettypes

import (
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/valuer"
	"gopkg.in/yaml.v3"
)

const (
	SourceKindPrometheus = "prometheus"

	SecretKindK8s = "k8s"
	SecretKindUI  = "ui"

	AuthKindNone   = "none"
	AuthKindBearer = "bearer"
	AuthKindBasic  = "basic"
	AuthKindOAuth2 = "oauth2"
	AuthKindMTLS   = "mtls"

	SecretBaseDir = "/etc/signoz-secrets/"

	TargetStateUp     = "up"
	TargetStateDown   = "down"
	TargetStateNoData = "no_data"
)

var (
	jobNamePattern  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
	labelKeyPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	fileNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
)

type PrometheusSourceSpec struct {
	Targets        []string          `json:"targets"`
	MetricsPath    string            `json:"metricsPath"`
	Scheme         string            `json:"scheme"`
	ScrapeInterval string            `json:"scrapeInterval"`
	ScrapeTimeout  string            `json:"scrapeTimeout,omitempty"`
	AuthKind       string            `json:"authKind"`
	SecretName     string            `json:"secretName,omitempty"`
	Username       string            `json:"username,omitempty"`
	ClientID       string            `json:"clientId,omitempty"`
	TokenURL       string            `json:"tokenUrl,omitempty"`
	CAFile         string            `json:"caFile,omitempty"`
	CertFile       string            `json:"certFile,omitempty"`
	KeyFile        string            `json:"keyFile,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
}

type PostableSource struct {
	Kind       string               `json:"kind"`
	Name       string               `json:"name"`
	Enabled    *bool                `json:"enabled,omitempty"`
	Spec       PrometheusSourceSpec `json:"spec"`
	ClusterIDs []string             `json:"clusterIds"`
}

type UpdatableSource struct {
	Name       string               `json:"name"`
	Enabled    *bool                `json:"enabled,omitempty"`
	Spec       PrometheusSourceSpec `json:"spec"`
	ClusterIDs []string             `json:"clusterIds"`
}

type GettableSource struct {
	ID         valuer.UUID          `json:"id"`
	OrgID      valuer.UUID          `json:"orgId"`
	Kind       string               `json:"kind"`
	Name       string               `json:"name"`
	Enabled    bool                 `json:"enabled"`
	Spec       PrometheusSourceSpec `json:"spec"`
	ClusterIDs []string             `json:"clusterIds"`
	YAML       string               `json:"yaml"`
	CreatedAt  time.Time            `json:"createdAt"`
	UpdatedAt  time.Time            `json:"updatedAt"`
}

type PreviewSourceRequest struct {
	Kind string               `json:"kind"`
	Name string               `json:"name"`
	Spec PrometheusSourceSpec `json:"spec"`
}

type PreviewSourceResponse struct {
	Valid  bool     `json:"valid"`
	YAML   string   `json:"yaml"`
	Errors []string `json:"errors,omitempty"`
}

type PostableSecret struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	FileName string `json:"fileName"`
	Value    string `json:"value,omitempty"`
}

type UpdatableSecret struct {
	Value string `json:"value"`
}

type GettableSecret struct {
	ID        valuer.UUID `json:"id"`
	OrgID     valuer.UUID `json:"orgId"`
	Name      string      `json:"name"`
	Kind      string      `json:"kind"`
	FileName  string      `json:"fileName"`
	FilePath  string      `json:"filePath"`
	HasValue  bool        `json:"hasValue"`
	UsedBy    []string    `json:"usedBy"`
	CreatedAt time.Time   `json:"createdAt"`
	UpdatedAt time.Time   `json:"updatedAt"`
}

type ClusterSecretBundle struct {
	Secrets map[string]string `json:"secrets"`
}

type TargetScrapeStatus struct {
	Instance              string     `json:"instance"`
	State                 string     `json:"state"`
	Up                    *bool      `json:"up,omitempty"`
	ScrapeDurationSeconds *float64   `json:"scrapeDurationSeconds,omitempty"`
	SamplesScraped        *float64   `json:"samplesScraped,omitempty"`
	LastScrapeAt          *time.Time `json:"lastScrapeAt,omitempty"`
}

type SampleMetricPoint struct {
	Name      string            `json:"name"`
	Value     float64           `json:"value"`
	Labels    map[string]string `json:"labels,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

type SourceStatusResponse struct {
	SourceID      valuer.UUID          `json:"sourceId"`
	JobName       string               `json:"jobName"`
	Window        string               `json:"window"`
	CheckedAt     time.Time            `json:"checkedAt"`
	ReceivingData bool                 `json:"receivingData"`
	TargetsUp     int                  `json:"targetsUp"`
	TargetsTotal  int                  `json:"targetsTotal"`
	Targets       []TargetScrapeStatus `json:"targets"`
	SampleMetrics []SampleMetricPoint  `json:"sampleMetrics"`
	Error         string               `json:"error,omitempty"`
}

func containsExpansion(s string) bool {
	return strings.Contains(s, "${")
}

func ValidateSecretFileName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret file name is required")
	}
	if containsExpansion(trimmed) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	if strings.ContainsAny(trimmed, `/\`) || strings.Contains(trimmed, "..") || !fileNamePattern.MatchString(trimmed) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret file name must be a plain file name under %s", SecretBaseDir)
	}
	return trimmed, nil
}

func ValidateSecretPath(path string) (string, error) {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret path is required")
	}
	if containsExpansion(trimmed) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	if !strings.HasPrefix(trimmed, SecretBaseDir) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret paths must live under %s", SecretBaseDir)
	}
	clean := filepath.Clean(trimmed)
	if !strings.HasPrefix(clean, SecretBaseDir) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret paths must live under %s", SecretBaseDir)
	}
	rel := strings.TrimPrefix(clean, SecretBaseDir)
	if rel == "" || strings.Contains(rel, "..") || strings.ContainsRune(rel, '/') {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret path must reference a file directly under %s", SecretBaseDir)
	}
	return clean, nil
}

func ValidateAndNormalizeSource(kind, name string, spec PrometheusSourceSpec) (string, PrometheusSourceSpec, error) {
	if kind == "" {
		kind = SourceKindPrometheus
	}
	if kind != SourceKindPrometheus {
		return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "unsupported source kind %q", kind)
	}
	name = strings.TrimSpace(name)
	if !jobNamePattern.MatchString(name) || containsExpansion(name) {
		return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "source name must match %s", jobNamePattern.String())
	}

	out := spec
	if len(spec.Targets) == 0 {
		return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "at least one target (host:port) is required")
	}
	targets := make([]string, 0, len(spec.Targets))
	for _, raw := range spec.Targets {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		if containsExpansion(t) || strings.Contains(t, "://") || strings.ContainsAny(t, " \t\n\r/") {
			return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "target %q must be host:port without scheme or path", t)
		}
		targets = append(targets, t)
	}
	if len(targets) == 0 {
		return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "at least one target (host:port) is required")
	}
	out.Targets = targets

	out.MetricsPath = strings.TrimSpace(out.MetricsPath)
	if out.MetricsPath == "" {
		out.MetricsPath = "/metrics"
	}
	if containsExpansion(out.MetricsPath) || !strings.HasPrefix(out.MetricsPath, "/") {
		return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "metricsPath must start with /")
	}

	out.Scheme = strings.ToLower(strings.TrimSpace(out.Scheme))
	if out.Scheme == "" {
		out.Scheme = "http"
	}
	if out.Scheme != "http" && out.Scheme != "https" {
		return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "scheme must be http or https")
	}

	out.ScrapeInterval = strings.TrimSpace(out.ScrapeInterval)
	if out.ScrapeInterval == "" {
		out.ScrapeInterval = "30s"
	}
	interval, err := time.ParseDuration(out.ScrapeInterval)
	if err != nil || interval < 5*time.Second || interval > 24*time.Hour {
		return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "scrapeInterval must be a duration between 5s and 24h")
	}

	out.ScrapeTimeout = strings.TrimSpace(out.ScrapeTimeout)
	if out.ScrapeTimeout != "" {
		timeout, err := time.ParseDuration(out.ScrapeTimeout)
		if err != nil || timeout <= 0 || timeout > interval {
			return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "scrapeTimeout must be > 0 and <= scrapeInterval")
		}
	}

	out.AuthKind = strings.ToLower(strings.TrimSpace(out.AuthKind))
	if out.AuthKind == "" {
		out.AuthKind = AuthKindNone
	}
	out.SecretName = strings.TrimSpace(out.SecretName)
	out.Username = strings.TrimSpace(out.Username)
	out.ClientID = strings.TrimSpace(out.ClientID)
	out.TokenURL = strings.TrimSpace(out.TokenURL)
	out.CAFile = strings.TrimSpace(out.CAFile)
	out.CertFile = strings.TrimSpace(out.CertFile)
	out.KeyFile = strings.TrimSpace(out.KeyFile)

	for _, f := range []string{out.SecretName, out.Username, out.ClientID, out.TokenURL} {
		if containsExpansion(f) {
			return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
		}
	}

	switch out.AuthKind {
	case AuthKindNone:
	case AuthKindBearer:
		if out.SecretName == "" {
			return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "secretName is required for bearer authentication")
		}
	case AuthKindBasic:
		if out.Username == "" || out.SecretName == "" {
			return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "username and secretName are required for basic authentication")
		}
	case AuthKindOAuth2:
		if out.ClientID == "" || out.SecretName == "" || out.TokenURL == "" {
			return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "clientId, secretName, and tokenUrl are required for oauth2 authentication")
		}
		parsed, err := url.Parse(out.TokenURL)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "tokenUrl must be a valid http:// or https:// URL")
		}
	case AuthKindMTLS:
		if out.CAFile == "" && (out.CertFile == "" || out.KeyFile == "") {
			return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "mtls requires caFile or both certFile and keyFile under %s", SecretBaseDir)
		}
		if out.CAFile != "" {
			if out.CAFile, err = ValidateSecretPath(out.CAFile); err != nil {
				return "", PrometheusSourceSpec{}, err
			}
		}
		if (out.CertFile != "") != (out.KeyFile != "") {
			return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "certFile and keyFile must both be provided")
		}
		if out.CertFile != "" {
			if out.CertFile, err = ValidateSecretPath(out.CertFile); err != nil {
				return "", PrometheusSourceSpec{}, err
			}
			if out.KeyFile, err = ValidateSecretPath(out.KeyFile); err != nil {
				return "", PrometheusSourceSpec{}, err
			}
		}
	default:
		return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "unsupported authKind %q", out.AuthKind)
	}

	if len(spec.Labels) > 0 {
		cleanLabels := make(map[string]string, len(spec.Labels))
		for k, v := range spec.Labels {
			if !labelKeyPattern.MatchString(k) || containsExpansion(k) || containsExpansion(v) {
				return "", PrometheusSourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid label %q", k)
			}
			cleanLabels[k] = v
		}
		out.Labels = cleanLabels
	} else {
		out.Labels = nil
	}

	return name, out, nil
}

func BuildPrometheusYAML(name string, spec PrometheusSourceSpec, secretFilePath string) (string, error) {
	if secretFilePath != "" {
		var err error
		secretFilePath, err = ValidateSecretPath(secretFilePath)
		if err != nil {
			return "", err
		}
	}

	staticCfg := map[string]any{
		"targets": spec.Targets,
	}
	if len(spec.Labels) > 0 {
		keys := make([]string, 0, len(spec.Labels))
		for k := range spec.Labels {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		labels := make(map[string]string, len(keys))
		for _, k := range keys {
			labels[k] = spec.Labels[k]
		}
		staticCfg["labels"] = labels
	}

	job := map[string]any{
		"job_name":        name,
		"scrape_interval": spec.ScrapeInterval,
		"scheme":          spec.Scheme,
		"metrics_path":    spec.MetricsPath,
		"static_configs":  []any{staticCfg},
	}
	if spec.ScrapeTimeout != "" {
		job["scrape_timeout"] = spec.ScrapeTimeout
	}

	switch spec.AuthKind {
	case AuthKindBearer:
		if secretFilePath == "" {
			return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret %q could not be resolved to a file path", spec.SecretName)
		}
		job["authorization"] = map[string]any{
			"type":             "Bearer",
			"credentials_file": secretFilePath,
		}
	case AuthKindBasic:
		if secretFilePath == "" {
			return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret %q could not be resolved to a file path", spec.SecretName)
		}
		job["basic_auth"] = map[string]any{
			"username":      spec.Username,
			"password_file": secretFilePath,
		}
	case AuthKindOAuth2:
		if secretFilePath == "" {
			return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret %q could not be resolved to a file path", spec.SecretName)
		}
		job["oauth2"] = map[string]any{
			"client_id":          spec.ClientID,
			"client_secret_file": secretFilePath,
			"token_url":          spec.TokenURL,
		}
	case AuthKindMTLS:
		tlsCfg := map[string]any{}
		if spec.CAFile != "" {
			tlsCfg["ca_file"] = spec.CAFile
		}
		if spec.CertFile != "" {
			tlsCfg["cert_file"] = spec.CertFile
			tlsCfg["key_file"] = spec.KeyFile
		}
		job["tls_config"] = tlsCfg
	}

	doc := map[string]any{
		"receivers": map[string]any{
			"prometheus": map[string]any{
				"config": map[string]any{
					"scrape_configs": []any{job},
				},
			},
		},
	}
	encoded, err := yaml.Marshal(doc)
	if err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to marshal prometheus config yaml")
	}
	return string(encoded), nil
}

func ParseStatusWindow(raw string) (string, time.Duration, error) {
	switch strings.TrimSpace(raw) {
	case "", "15m":
		return "15m", 15 * time.Minute, nil
	case "1h":
		return "1h", time.Hour, nil
	case "6h":
		return "6h", 6 * time.Hour, nil
	default:
		return "", 0, errors.NewInvalidInputf(errors.CodeInvalidInput, "window must be 15m, 1h, or 6h")
	}
}

func ValidateSecretInput(req PostableSecret) (string, string, string, error) {
	name := strings.TrimSpace(req.Name)
	if !jobNamePattern.MatchString(name) || containsExpansion(name) {
		return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret name must match %s", jobNamePattern.String())
	}
	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	if kind == "" {
		if req.Value != "" {
			kind = SecretKindUI
		} else {
			kind = SecretKindK8s
		}
	}
	switch kind {
	case SecretKindUI:
		if req.Value == "" {
			return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "value is required for ui secrets")
		}
	case SecretKindK8s:
		if req.Value != "" {
			return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "k8s secret references must not include a value")
		}
	default:
		return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret kind must be %q or %q", SecretKindUI, SecretKindK8s)
	}
	fileName := req.FileName
	if strings.TrimSpace(fileName) == "" {
		fileName = name
	}
	fileName, err := ValidateSecretFileName(fileName)
	if err != nil {
		return "", "", "", err
	}
	return name, kind, fileName, nil
}

func FormatSecretFilePath(fileName string) string {
	return fmt.Sprintf("%s%s", SecretBaseDir, fileName)
}
