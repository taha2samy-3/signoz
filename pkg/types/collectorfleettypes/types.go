package collectorfleettypes

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/uptrace/bun"
)

const (
	TokenPrefix = "sgz_col_"

	StateConnected    = "connected"
	StateDisconnected = "disconnected"
	StateError        = "error"

	VersionStatePending = "pending"
	VersionStateSent    = "sent"
	VersionStateApplied = "applied"
	VersionStateFailed  = "failed"

	DefaultStaleAfter = 90 * time.Second
)

type CollectorCluster struct {
	bun.BaseModel `bun:"table:collector_cluster"`

	types.Identifiable
	types.TimeAuditable
	OrgID        valuer.UUID `bun:"org_id,type:text,notnull"`
	Name         string      `bun:"name,type:text,notnull"`
	TokenHash    string      `bun:"token_hash,type:text,notnull"`
	DataEndpoint string      `bun:"data_endpoint,type:text,notnull"`
}

type CollectorInstance struct {
	bun.BaseModel `bun:"table:collector_instance"`

	types.Identifiable
	types.TimeAuditable
	ClusterID   valuer.UUID `bun:"cluster_id,type:text,notnull"`
	InstanceUID string      `bun:"instance_uid,type:text,notnull"`
	Version     string      `bun:"version,type:text,notnull"`
	State       string      `bun:"state,type:text,notnull"`
	LastSeenAt  time.Time   `bun:"last_seen_at,notnull"`
	LastError   string      `bun:"last_error,type:text,notnull"`
}

type CollectorSource struct {
	bun.BaseModel `bun:"table:collector_source"`

	types.Identifiable
	types.TimeAuditable
	OrgID   valuer.UUID `bun:"org_id,type:text,notnull"`
	Kind    string      `bun:"kind,type:text,notnull"`
	Name    string      `bun:"name,type:text,notnull"`
	Spec    string      `bun:"spec,type:text,notnull"`
	Enabled bool        `bun:"enabled,notnull"`
}

type CollectorSourceCluster struct {
	bun.BaseModel `bun:"table:collector_source_cluster"`

	SourceID  valuer.UUID `bun:"source_id,type:text,notnull,pk"`
	ClusterID valuer.UUID `bun:"cluster_id,type:text,notnull,pk"`
}

type CollectorSecret struct {
	bun.BaseModel `bun:"table:collector_secret"`

	types.Identifiable
	types.TimeAuditable
	OrgID      valuer.UUID `bun:"org_id,type:text,notnull"`
	Name       string      `bun:"name,type:text,notnull"`
	Kind       string      `bun:"kind,type:text,notnull"`
	FileName   string      `bun:"file_name,type:text,notnull"`
	Ciphertext string      `bun:"ciphertext,type:text,notnull"`
}

type CollectorConfigVersion struct {
	bun.BaseModel `bun:"table:collector_config_version"`

	types.Identifiable
	types.TimeAuditable
	ClusterID valuer.UUID `bun:"cluster_id,type:text,notnull"`
	Version   int         `bun:"version,notnull"`
	YAML      string      `bun:"yaml,type:text,notnull"`
	Hash      string      `bun:"hash,type:text,notnull"`
	State     string      `bun:"state,type:text,notnull"`
	CreatedBy string      `bun:"created_by,type:text,notnull"`
}

type PostableCluster struct {
	Name         string `json:"name"`
	DataEndpoint string `json:"dataEndpoint"`
}

type UpdatableCluster struct {
	Name         string `json:"name"`
	DataEndpoint string `json:"dataEndpoint"`
}

type GettableCollectorInstance struct {
	ID          valuer.UUID `json:"id"`
	ClusterID   valuer.UUID `json:"clusterId"`
	InstanceUID string      `json:"instanceUid"`
	Version     string      `json:"version"`
	State       string      `json:"state"`
	LastSeenAt  time.Time   `json:"lastSeenAt"`
	LastError   string      `json:"lastError"`
}

type GettableCluster struct {
	ID             valuer.UUID                 `json:"id"`
	OrgID          valuer.UUID                 `json:"orgId"`
	Name           string                      `json:"name"`
	DataEndpoint   string                      `json:"dataEndpoint"`
	CollectorCount int                         `json:"collectorCount"`
	ConnectedCount int                         `json:"connectedCount"`
	State          string                      `json:"state"`
	LastSeenAt     *time.Time                  `json:"lastSeenAt,omitempty"`
	Collectors     []GettableCollectorInstance `json:"collectors,omitempty"`
	CreatedAt      time.Time                   `json:"createdAt"`
	UpdatedAt      time.Time                   `json:"updatedAt"`
}

type GettableClusterWithToken struct {
	GettableCluster
	Token string `json:"token"`
}

func GenerateClusterToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to generate cluster token")
	}
	return TokenPrefix + base64.RawURLEncoding.EncodeToString(raw), nil
}

func HashClusterToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func VerifyClusterTokenHash(token, expectedHash string) bool {
	if token == "" || expectedHash == "" {
		return false
	}
	actualHash := HashClusterToken(token)
	return subtle.ConstantTimeCompare([]byte(actualHash), []byte(expectedHash)) == 1
}

func ParseBearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false
	}
	return token, true
}

func ValidateClusterInput(name, dataEndpoint string) (string, string, error) {
	name = strings.TrimSpace(name)
	dataEndpoint = strings.TrimSpace(dataEndpoint)
	if name == "" {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "cluster name is required")
	}
	if len(name) > 128 {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "cluster name must be 128 characters or fewer")
	}
	if strings.Contains(name, "${") || strings.Contains(dataEndpoint, "${") {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	if dataEndpoint != "" {
		parsed, err := url.Parse(dataEndpoint)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "dataEndpoint must be a valid http:// or https:// URL")
		}
	}
	return name, dataEndpoint, nil
}

func EffectiveInstanceState(state string, lastSeenAt, now time.Time, staleAfter time.Duration) string {
	if state == StateDisconnected {
		return StateDisconnected
	}
	if staleAfter > 0 && now.Sub(lastSeenAt) > staleAfter {
		return StateDisconnected
	}
	if state == StateError {
		return StateError
	}
	return StateConnected
}
