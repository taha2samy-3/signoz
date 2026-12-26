package authtypes

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"net/url"
	"regexp"
	"time"

	"golang.org/x/oauth2"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/cachetypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

const LoginAttemptTTL = 10 * time.Minute

// The alphabet of rand.Text.
var browserIDRegex = regexp.MustCompile(`^[A-Z2-7]{26,64}$`)

type browserIDKey struct{}

var _ cachetypes.Cacheable = (*LoginAttempt)(nil)

// LoginAttempt is one login started with an external identity provider. It is
// kept on the server, under the random state that is sent to the provider, until
// the callback consumes it.
type LoginAttempt struct {
	DomainID valuer.UUID `json:"domainId"`

	// SiteURL is where the browser is sent after the login.
	SiteURL string `json:"siteUrl"`

	// BrowserID is the value of the cookie of the browser that started the login.
	BrowserID string `json:"browserId"`

	// Nonce must come back from the provider: in the ID token, or in the InResponseTo of a SAML response.
	Nonce string `json:"nonce"`

	// CodeVerifier is the PKCE secret (RFC 7636). The provider only sees its hash
	// until the code is exchanged.
	CodeVerifier string `json:"codeVerifier"`

	ExpiresAt time.Time `json:"expiresAt"`
}

// NewLoginAttempt returns the state to send to the provider and the LoginAttempt to store under it.
func NewLoginAttempt(domainID valuer.UUID, siteURL *url.URL, browserID string) (string, *LoginAttempt) {
	return rand.Text(), &LoginAttempt{
		DomainID:     domainID,
		SiteURL:      siteURL.String(),
		BrowserID:    browserID,
		Nonce:        rand.Text(),
		CodeVerifier: oauth2.GenerateVerifier(),
		ExpiresAt:    time.Now().Add(LoginAttemptTTL),
	}
}

func (attempt *LoginAttempt) IsExpired() bool {
	return time.Now().After(attempt.ExpiresAt)
}

func (attempt *LoginAttempt) VerifyBrowserID(browserID string) bool {
	return subtle.ConstantTimeCompare([]byte(attempt.BrowserID), []byte(browserID)) == 1
}

func (attempt *LoginAttempt) VerifyNonce(nonce string) bool {
	return nonce != "" && subtle.ConstantTimeCompare([]byte(attempt.Nonce), []byte(nonce)) == 1
}

func (attempt LoginAttempt) MarshalBinary() ([]byte, error) {
	return json.Marshal(attempt)
}

func (attempt *LoginAttempt) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, attempt)
}

// NewBrowserID returns a random ID that ties a login to the browser that started it.
func NewBrowserID() string {
	return rand.Text()
}

// IsBrowserID reports whether a value sent by a client can be a browser ID.
func IsBrowserID(browserID string) bool {
	return browserIDRegex.MatchString(browserID)
}

func NewContextWithBrowserID(ctx context.Context, browserID string) context.Context {
	return context.WithValue(ctx, browserIDKey{}, browserID)
}

func BrowserIDFromContext(ctx context.Context) (string, error) {
	browserID, ok := ctx.Value(browserIDKey{}).(string)
	if !ok || !IsBrowserID(browserID) {
		return "", errors.New(errors.TypeInvalidInput, ErrCodeInvalidState, "the login was not started in this browser")
	}

	return browserID, nil
}
