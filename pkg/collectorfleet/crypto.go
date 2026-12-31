package collectorfleet

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"os"
	"regexp"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
)

const (
	EnvSecretsKey          = "SIGNOZ_COLLECTOR_SECRETS_KEY"
	EnvSecretsKeyFile      = "SIGNOZ_COLLECTOR_SECRETS_KEY_FILE"
	EnvSecretsKeyID        = "SIGNOZ_COLLECTOR_SECRETS_KEY_ID"
	EnvSecretsPreviousKeys = "SIGNOZ_COLLECTOR_SECRETS_PREVIOUS_KEYS"

	defaultKeyID           = "1"
	legacyCiphertextPrefix = "v1:"
)

var secretKeyIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)

type SecretCipher struct {
	activeKeyID string
	keys        map[string]cipher.AEAD
}

func NewSecretCipher(key []byte) (*SecretCipher, error) {
	return NewSecretCipherWithKeyRing(defaultKeyID, key, nil)
}

func NewSecretCipherWithKeyRing(activeKeyID string, activeKey []byte, previous map[string][]byte) (*SecretCipher, error) {
	activeKeyID = strings.TrimSpace(activeKeyID)
	if activeKeyID == "" {
		activeKeyID = defaultKeyID
	}
	if !secretKeyIDPattern.MatchString(activeKeyID) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "collector secrets key id %q must match %s", activeKeyID, secretKeyIDPattern.String())
	}
	activeAEAD, err := newAESGCM(activeKey)
	if err != nil {
		return nil, err
	}
	keys := map[string]cipher.AEAD{
		activeKeyID: activeAEAD,
	}
	for id, k := range previous {
		id = strings.TrimSpace(id)
		if !secretKeyIDPattern.MatchString(id) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "previous collector secrets key id %q must match %s", id, secretKeyIDPattern.String())
		}
		if id == activeKeyID {
			continue
		}
		aead, err := newAESGCM(k)
		if err != nil {
			return nil, err
		}
		keys[id] = aead
	}
	return &SecretCipher{
		activeKeyID: activeKeyID,
		keys:        keys,
	}, nil
}

func newAESGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "collector secrets encryption key must be 32 bytes (got %d)", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to initialize AES cipher")
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to initialize AES-GCM")
	}
	return aead, nil
}

func NewSecretCipherFromEnv() (*SecretCipher, error) {
	raw := strings.TrimSpace(os.Getenv(EnvSecretsKey))
	if raw == "" {
		if path := strings.TrimSpace(os.Getenv(EnvSecretsKeyFile)); path != "" {
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to read %s", EnvSecretsKeyFile)
			}
			raw = strings.TrimSpace(string(data))
		}
	}
	if raw == "" {
		return nil, nil
	}
	activeKey, err := decodeSecretKey(raw)
	if err != nil {
		return nil, err
	}
	activeKeyID := strings.TrimSpace(os.Getenv(EnvSecretsKeyID))
	if activeKeyID == "" {
		activeKeyID = defaultKeyID
	}

	var previous map[string][]byte
	if prevEnv := strings.TrimSpace(os.Getenv(EnvSecretsPreviousKeys)); prevEnv != "" {
		previous = make(map[string][]byte)
		for _, entry := range strings.Split(prevEnv, ",") {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			id, keyStr, ok := strings.Cut(entry, ":")
			if !ok {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "%s entries must use <id>:<key> format", EnvSecretsPreviousKeys)
			}
			k, err := decodeSecretKey(strings.TrimSpace(keyStr))
			if err != nil {
				return nil, err
			}
			previous[strings.TrimSpace(id)] = k
		}
	}
	return NewSecretCipherWithKeyRing(activeKeyID, activeKey, previous)
}

func decodeSecretKey(raw string) ([]byte, error) {
	if len(raw) == 64 {
		if key, err := hex.DecodeString(raw); err == nil {
			return key, nil
		}
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if key, err := enc.DecodeString(raw); err == nil && len(key) == 32 {
			return key, nil
		}
	}
	return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "%s must encode 32 bytes as base64 or 64-character hex", EnvSecretsKey)
}

func (c *SecretCipher) ActiveKeyID() string {
	if c == nil {
		return ""
	}
	return c.activeKeyID
}

// Encrypt seals plaintext using the active key and encodes the key number as k<id>:<base64>.
func (c *SecretCipher) Encrypt(plaintext string) (string, error) {
	if c == nil || len(c.keys) == 0 {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "collector secrets encryption key is not configured (%s or %s)", EnvSecretsKey, EnvSecretsKeyFile)
	}
	aead := c.keys[c.activeKeyID]
	if aead == nil {
		return "", errors.NewInternalf(errors.CodeInternal, "active collector secrets key %q is missing", c.activeKeyID)
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to generate nonce")
	}
	sealed := aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return "k" + c.activeKeyID + ":" + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt accepts both key-numbered ciphertexts (k<id>:<base64>) and legacy v1:<base64>.
func (c *SecretCipher) Decrypt(encoded string) (string, error) {
	if c == nil || len(c.keys) == 0 {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "collector secrets encryption key is not configured (%s or %s)", EnvSecretsKey, EnvSecretsKeyFile)
	}
	var aead cipher.AEAD
	var payload string
	switch {
	case strings.HasPrefix(encoded, "k"):
		header, rest, ok := strings.Cut(encoded, ":")
		if !ok || len(header) < 2 {
			return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "malformed secret ciphertext header")
		}
		keyID := header[1:]
		aead = c.keys[keyID]
		if aead == nil {
			return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "unknown secret encryption key id %q", keyID)
		}
		payload = rest
	case strings.HasPrefix(encoded, legacyCiphertextPrefix):
		aead = c.keys[c.activeKeyID]
		payload = strings.TrimPrefix(encoded, legacyCiphertextPrefix)
	default:
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "unsupported secret ciphertext version")
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "invalid secret ciphertext encoding")
	}
	nonceSize := aead.NonceSize()
	if len(data) < nonceSize {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "truncated secret ciphertext")
	}
	plaintext, err := aead.Open(nil, data[:nonceSize], data[nonceSize:], nil)
	if err != nil {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "failed to decrypt secret (wrong key or modified data)")
	}
	return string(plaintext), nil
}
