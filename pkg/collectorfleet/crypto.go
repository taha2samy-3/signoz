package collectorfleet

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"os"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
)

const (
	EnvSecretsKey     = "SIGNOZ_COLLECTOR_SECRETS_KEY"
	EnvSecretsKeyFile = "SIGNOZ_COLLECTOR_SECRETS_KEY_FILE"
	ciphertextPrefix  = "v1:"
)

type SecretCipher struct {
	aead cipher.AEAD
}

func NewSecretCipher(key []byte) (*SecretCipher, error) {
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
	return &SecretCipher{aead: aead}, nil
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
	key, err := decodeSecretKey(raw)
	if err != nil {
		return nil, err
	}
	return NewSecretCipher(key)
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

func (c *SecretCipher) Encrypt(plaintext string) (string, error) {
	if c == nil || c.aead == nil {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "collector secrets encryption key is not configured (%s or %s)", EnvSecretsKey, EnvSecretsKeyFile)
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to generate nonce")
	}
	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return ciphertextPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

func (c *SecretCipher) Decrypt(encoded string) (string, error) {
	if c == nil || c.aead == nil {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "collector secrets encryption key is not configured (%s or %s)", EnvSecretsKey, EnvSecretsKeyFile)
	}
	if !strings.HasPrefix(encoded, ciphertextPrefix) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "unsupported secret ciphertext version")
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(encoded, ciphertextPrefix))
	if err != nil {
		return "", errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "invalid secret ciphertext encoding")
	}
	nonceSize := c.aead.NonceSize()
	if len(data) < nonceSize {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "truncated secret ciphertext")
	}
	plaintext, err := c.aead.Open(nil, data[:nonceSize], data[nonceSize:], nil)
	if err != nil {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "failed to decrypt secret (wrong key or modified data)")
	}
	return string(plaintext), nil
}
