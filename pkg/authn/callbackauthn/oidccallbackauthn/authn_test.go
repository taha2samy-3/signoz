package oidccallbackauthn

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/SigNoz/signoz/pkg/cache"
	"github.com/SigNoz/signoz/pkg/cache/cachetest"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/global"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

const (
	testClientID     = "signoz-client"
	testClientSecret = "signoz-secret"
	testCode         = "test-code"
	testAccessToken  = "test-access-token"
	testDomainName   = "example.com"
	testKeyID        = "test-key"
	testSubject      = "subject-1"
)

// fakeIDP is an OpenID provider that runs in the test process and has its own signing key.
type fakeIDP struct {
	t      *testing.T
	server *httptest.Server
	key    *rsa.PrivateKey

	// signingKey signs the ID token. The published key is always key.
	signingKey *rsa.PrivateKey

	// editIDToken changes the claims of a valid ID token.
	editIDToken func(claims jwt.MapClaims)

	// userInfo is the response of the userinfo endpoint.
	userInfo map[string]any

	// metadataIssuer is the issuer in the discovery document. Defaults to the URL of the server.
	metadataIssuer string

	// authMethod is how the client must send its secret to the token endpoint.
	authMethod string

	// Seen at the authorization endpoint.
	nonce         string
	codeChallenge string

	tokenRequests int
}

func newFakeIDP(t *testing.T) *fakeIDP {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	idp := &fakeIDP{t: t, key: key, signingKey: key, authMethod: "client_secret_basic"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", idp.discovery)
	mux.HandleFunc("GET /keys", idp.keys)
	mux.HandleFunc("POST /token", idp.token)
	mux.HandleFunc("GET /userinfo", idp.userinfo)

	idp.server = httptest.NewServer(mux)
	t.Cleanup(idp.server.Close)

	return idp
}

func (idp *fakeIDP) discovery(rw http.ResponseWriter, _ *http.Request) {
	issuer := idp.metadataIssuer
	if issuer == "" {
		issuer = idp.server.URL
	}

	idp.writeJSON(rw, http.StatusOK, map[string]any{
		"issuer":                                issuer,
		"authorization_endpoint":                idp.server.URL + "/authorize",
		"token_endpoint":                        idp.server.URL + "/token",
		"jwks_uri":                              idp.server.URL + "/keys",
		"userinfo_endpoint":                     idp.server.URL + "/userinfo",
		"id_token_signing_alg_values_supported": []string{"RS256"},
		"token_endpoint_auth_methods_supported": []string{idp.authMethod},
	})
}

func (idp *fakeIDP) keys(rw http.ResponseWriter, _ *http.Request) {
	idp.writeJSON(rw, http.StatusOK, map[string]any{
		"keys": []map[string]any{{
			"kty": "RSA",
			"use": "sig",
			"alg": "RS256",
			"kid": testKeyID,
			"n":   base64.RawURLEncoding.EncodeToString(idp.key.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(idp.key.E)).Bytes()),
		}},
	})
}

func (idp *fakeIDP) token(rw http.ResponseWriter, req *http.Request) {
	idp.tokenRequests++

	clientID, clientSecret, _ := req.BasicAuth()
	if idp.authMethod == "client_secret_post" {
		clientID, clientSecret = req.PostFormValue("client_id"), req.PostFormValue("client_secret")
	}

	if clientID != testClientID || clientSecret != testClientSecret {
		idp.writeJSON(rw, http.StatusUnauthorized, map[string]any{"error": "invalid_client"})
		return
	}

	if req.PostFormValue("code") != testCode || oauth2.S256ChallengeFromVerifier(req.PostFormValue("code_verifier")) != idp.codeChallenge {
		idp.writeJSON(rw, http.StatusBadRequest, map[string]any{"error": "invalid_grant", "error_description": "bad code"})
		return
	}

	claims := jwt.MapClaims{
		"iss":            idp.server.URL,
		"aud":            testClientID,
		"sub":            testSubject,
		"iat":            time.Now().Unix(),
		"exp":            time.Now().Add(time.Hour).Unix(),
		"nonce":          idp.nonce,
		"email":          "jane@example.com",
		"email_verified": true,
		"name":           "Jane Doe",
	}
	if idp.editIDToken != nil {
		idp.editIDToken(claims)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = testKeyID
	idToken, err := token.SignedString(idp.signingKey)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}

	idp.writeJSON(rw, http.StatusOK, map[string]any{
		"access_token": testAccessToken,
		"token_type":   "Bearer",
		"expires_in":   3600,
		"id_token":     idToken,
	})
}

func (idp *fakeIDP) userinfo(rw http.ResponseWriter, req *http.Request) {
	if idp.userInfo == nil || req.Header.Get("Authorization") != "Bearer "+testAccessToken {
		http.Error(rw, "unauthorized", http.StatusUnauthorized)
		return
	}

	idp.writeJSON(rw, http.StatusOK, idp.userInfo)
}

func (idp *fakeIDP) writeJSON(rw http.ResponseWriter, status int, body any) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(status)
	assert.NoError(idp.t, json.NewEncoder(rw).Encode(body))
}

type fakeStore struct {
	authtypes.AuthNStore
	domains map[valuer.UUID]*authtypes.AuthDomain
}

func (store *fakeStore) GetAuthDomainFromID(_ context.Context, domainID valuer.UUID) (*authtypes.AuthDomain, error) {
	domain, ok := store.domains[domainID]
	if !ok {
		return nil, errors.New(errors.TypeNotFound, authtypes.ErrCodeAuthDomainNotFound, "not found")
	}

	return domain, nil
}

type fixture struct {
	t         *testing.T
	idp       *fakeIDP
	authN     *AuthN
	cache     cache.Cache
	domain    *authtypes.AuthDomain
	browserID string
	siteURL   *url.URL
}

func newFixture(t *testing.T, editConfig func(config *authtypes.OIDCConfig)) *fixture {
	t.Helper()

	idp := newFakeIDP(t)

	config := authtypes.OIDCConfig{
		Issuer:       idp.server.URL,
		ClientID:     testClientID,
		ClientSecret: testClientSecret,
		ClaimMapping: authtypes.AttributeMapping{Email: "email", Name: "name", Groups: "groups", Role: "role"},
	}
	if editConfig != nil {
		editConfig(&config)
	}

	domain, err := authtypes.NewAuthDomainFromPostableAuthDomain(&authtypes.PostableAuthDomain{
		Name:    testDomainName,
		Enabled: true,
		Config:  authtypes.AuthDomainConfig{Kind: authtypes.AuthNProviderOIDC, Spec: config},
	}, valuer.GenerateUUID())
	require.NoError(t, err)

	memoryCache, err := cachetest.New(cache.Config{Provider: "memory", Memory: cache.Memory{NumCounters: 1000, MaxCost: 1 << 20}})
	require.NoError(t, err)

	store := &fakeStore{domains: map[valuer.UUID]*authtypes.AuthDomain{domain.StorableAuthDomain().ID: domain}}
	authN, err := New(context.Background(), store, memoryCache, factorytest.NewSettings(), global.Config{ExternalURL: &url.URL{Path: "/signoz"}})
	require.NoError(t, err)

	return &fixture{
		t:         t,
		idp:       idp,
		authN:     authN,
		cache:     memoryCache,
		domain:    domain,
		browserID: authtypes.NewBrowserID(),
		siteURL:   &url.URL{Scheme: "https", Host: "signoz.example.com", Path: "/signoz/login"},
	}
}

func (f *fixture) context() context.Context {
	return authtypes.NewContextWithBrowserID(context.Background(), f.browserID)
}

// startLogin returns the query of the authorization request, and lets the fake provider see it.
func (f *fixture) startLogin() url.Values {
	f.t.Helper()

	loginURL, err := f.authN.LoginURL(f.context(), f.siteURL, f.domain)
	require.NoError(f.t, err)

	parsed, err := url.Parse(loginURL)
	require.NoError(f.t, err)

	query := parsed.Query()
	f.idp.nonce = query.Get("nonce")
	f.idp.codeChallenge = query.Get("code_challenge")

	return query
}

func (f *fixture) login() (*authtypes.CallbackIdentity, error) {
	f.t.Helper()

	return f.authN.HandleCallback(f.context(), url.Values{"state": {f.startLogin().Get("state")}, "code": {testCode}})
}

func requireError(t *testing.T, err error, message string) {
	t.Helper()

	require.Error(t, err)
	_, _, actual, _, _, _ := errors.Unwrapb(err)
	assert.Contains(t, actual, message)
}

func TestLoginURL(t *testing.T) {
	f := newFixture(t, nil)
	query := f.startLogin()

	assert.Equal(t, "code", query.Get("response_type"))
	assert.Equal(t, testClientID, query.Get("client_id"))
	assert.Equal(t, "openid email profile", query.Get("scope"))
	assert.Equal(t, "https://signoz.example.com/signoz/api/v1/complete/oidc", query.Get("redirect_uri"))
	assert.Equal(t, "S256", query.Get("code_challenge_method"))
	assert.Len(t, query.Get("code_challenge"), 43)
	assert.NotEmpty(t, query.Get("nonce"))
	assert.NotEmpty(t, query.Get("state"))
	assert.NotContains(t, query.Encode(), testClientSecret)

	second := f.startLogin()
	for _, name := range []string{"state", "nonce", "code_challenge"} {
		assert.NotEqual(t, query.Get(name), second.Get(name), name)
	}
}

func TestLoginURLWithoutBrowserID(t *testing.T) {
	f := newFixture(t, nil)

	_, err := f.authN.LoginURL(context.Background(), f.siteURL, f.domain)
	requireError(t, err, "not started in this browser")
}

func TestLoginURLWithUnexpectedMetadataIssuer(t *testing.T) {
	f := newFixture(t, nil)
	f.idp.metadataIssuer = "https://other.example.com"

	_, err := f.authN.LoginURL(f.context(), f.siteURL, f.domain)
	requireError(t, err, "failed to discover")
}

func TestHandleCallback(t *testing.T) {
	f := newFixture(t, nil)

	identity, err := f.login()
	require.NoError(t, err)

	assert.Equal(t, "Jane Doe", identity.Name)
	assert.Equal(t, "jane@example.com", identity.Email.StringValue())
	assert.Equal(t, f.domain.StorableAuthDomain().OrgID, identity.OrgID)
	assert.Equal(t, f.domain.StorableAuthDomain().ID, identity.State.DomainID)
	assert.Equal(t, f.siteURL.Host, identity.State.URL.Host)
	assert.Equal(t, f.siteURL.Path, identity.State.URL.Path)
	assert.Empty(t, identity.Groups)
	assert.Empty(t, identity.Role)
}

func TestHandleCallbackRejectsIDToken(t *testing.T) {
	testCases := []struct {
		name    string
		edit    func(claims jwt.MapClaims)
		message string
	}{
		{name: "WrongIssuer", edit: func(c jwt.MapClaims) { c["iss"] = "https://evil.example.com" }, message: "failed to verify token"},
		{name: "WrongAudience", edit: func(c jwt.MapClaims) { c["aud"] = "other-client" }, message: "failed to verify token"},
		{name: "Expired", edit: func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Minute).Unix() }, message: "failed to verify token"},
		{name: "WrongNonce", edit: func(c jwt.MapClaims) { c["nonce"] = "other-nonce" }, message: "failed to verify token"},
		{name: "MissingNonce", edit: func(c jwt.MapClaims) { delete(c, "nonce") }, message: "failed to verify token"},
		{name: "MissingSubject", edit: func(c jwt.MapClaims) { delete(c, "sub") }, message: "no sub claim"},
		{name: "MissingEmail", edit: func(c jwt.MapClaims) { delete(c, "email") }, message: `no "email" claim`},
		{name: "InvalidEmail", edit: func(c jwt.MapClaims) { c["email"] = "jane" }, message: "failed to parse email"},
		{name: "UnverifiedEmail", edit: func(c jwt.MapClaims) { c["email_verified"] = false }, message: "email is not verified"},
		{name: "UnverifiedEmailAsString", edit: func(c jwt.MapClaims) { c["email_verified"] = "false" }, message: "email is not verified"},
		{name: "MissingEmailVerified", edit: func(c jwt.MapClaims) { delete(c, "email_verified") }, message: "email is not verified"},
		{name: "ForeignEmailDomain", edit: func(c jwt.MapClaims) { c["email"] = "jane@other.com" }, message: "does not belong to the domain"},
		{name: "SubdomainOfEmailDomain", edit: func(c jwt.MapClaims) { c["email"] = "jane@sub.example.com" }, message: "does not belong to the domain"},
		{name: "SuffixOfEmailDomain", edit: func(c jwt.MapClaims) { c["email"] = "jane@evilexample.com" }, message: "does not belong to the domain"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newFixture(t, nil)
			f.idp.editIDToken = testCase.edit

			identity, err := f.login()
			assert.Nil(t, identity)
			requireError(t, err, testCase.message)
		})
	}
}

func TestHandleCallbackRejectsBadSignature(t *testing.T) {
	f := newFixture(t, nil)

	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	f.idp.signingKey = otherKey

	_, err = f.login()
	requireError(t, err, "failed to verify token")
}

func TestHandleCallbackSkipEmailVerified(t *testing.T) {
	f := newFixture(t, func(config *authtypes.OIDCConfig) { config.InsecureSkipEmailVerified = true })
	f.idp.editIDToken = func(c jwt.MapClaims) { delete(c, "email_verified") }

	_, err := f.login()
	require.NoError(t, err)

	// The other checks still apply.
	f.idp.editIDToken = func(c jwt.MapClaims) { c["email"] = "jane@other.com" }

	_, err = f.login()
	requireError(t, err, "does not belong to the domain")
}

func TestHandleCallbackState(t *testing.T) {
	t.Run("Replayed", func(t *testing.T) {
		f := newFixture(t, nil)
		query := url.Values{"state": {f.startLogin().Get("state")}, "code": {testCode}}

		_, err := f.authN.HandleCallback(f.context(), query)
		require.NoError(t, err)

		_, err = f.authN.HandleCallback(f.context(), query)
		requireError(t, err, "expired or was already used")
		assert.Equal(t, 1, f.idp.tokenRequests)
	})

	t.Run("Tampered", func(t *testing.T) {
		f := newFixture(t, nil)
		state := f.startLogin().Get("state")

		for _, tampered := range []string{
			"",
			state + "A",
			state[1:],
			// The format of the unsigned state that is used for Google.
			authtypes.NewState(f.siteURL, f.domain.StorableAuthDomain().ID).URL.String(),
		} {
			_, err := f.authN.HandleCallback(f.context(), url.Values{"state": {tampered}, "code": {testCode}})
			requireError(t, err, "expired or was already used")
		}
		assert.Zero(t, f.idp.tokenRequests)
	})

	t.Run("Expired", func(t *testing.T) {
		f := newFixture(t, nil)

		state, attempt := authtypes.NewLoginAttempt(f.domain.StorableAuthDomain().ID, f.siteURL, f.browserID)
		attempt.ExpiresAt = time.Now().Add(-time.Second)
		require.NoError(t, f.cache.Set(context.Background(), emptyOrgID, loginAttemptCacheKey(state), attempt, time.Minute))

		_, err := f.authN.HandleCallback(f.context(), url.Values{"state": {state}, "code": {testCode}})
		requireError(t, err, "expired or was already used")
		assert.Zero(t, f.idp.tokenRequests)
	})

	t.Run("OtherBrowser", func(t *testing.T) {
		f := newFixture(t, nil)
		query := url.Values{"state": {f.startLogin().Get("state")}, "code": {testCode}}

		_, err := f.authN.HandleCallback(authtypes.NewContextWithBrowserID(context.Background(), authtypes.NewBrowserID()), query)
		requireError(t, err, "not started in this browser")
		assert.Zero(t, f.idp.tokenRequests)
	})

	t.Run("NoBrowserID", func(t *testing.T) {
		f := newFixture(t, nil)
		query := url.Values{"state": {f.startLogin().Get("state")}, "code": {testCode}}

		_, err := f.authN.HandleCallback(authtypes.NewContextWithBrowserID(context.Background(), ""), query)
		requireError(t, err, "not started in this browser")
		assert.Zero(t, f.idp.tokenRequests)
	})
}

func TestHandleCallbackSwappedState(t *testing.T) {
	f := newFixture(t, nil)
	first := f.startLogin()
	f.startLogin() // The provider now holds the nonce and the challenge of a second login.

	// The code of the second login cannot be redeemed with the state of the first.
	_, err := f.authN.HandleCallback(f.context(), url.Values{"state": {first.Get("state")}, "code": {testCode}})
	requireError(t, err, "failed to get token")
}

func TestHandleCallbackProviderError(t *testing.T) {
	f := newFixture(t, nil)
	state := f.startLogin().Get("state")

	_, err := f.authN.HandleCallback(f.context(), url.Values{"state": {state}, "error": {"access_denied"}, "error_description": {"denied by the user"}})
	requireError(t, err, "rejected the login")
	assert.Contains(t, errors.AsURLValues(err).Get("errors"), "access_denied")
	assert.Zero(t, f.idp.tokenRequests)

	// Text from a callback that does not belong to a login is not shown to the user.
	_, err = f.authN.HandleCallback(f.context(), url.Values{"error": {"access_denied"}, "error_description": {"call this number"}})
	requireError(t, err, "expired or was already used")
	assert.NotContains(t, errors.AsURLValues(err).Encode(), "number")
}

func TestHandleCallbackTokenError(t *testing.T) {
	f := newFixture(t, nil)
	state := f.startLogin().Get("state")

	_, err := f.authN.HandleCallback(f.context(), url.Values{"state": {state}, "code": {"other-code"}})
	requireError(t, err, "failed to get token")
	assert.Contains(t, errors.AsURLValues(err).Get("errors"), "invalid_grant")
	assert.Equal(t, 1, f.idp.tokenRequests)
}

func TestHandleCallbackClientSecretPost(t *testing.T) {
	f := newFixture(t, nil)
	f.idp.authMethod = "client_secret_post"

	_, err := f.login()
	require.NoError(t, err)
	assert.Equal(t, 1, f.idp.tokenRequests)
}

func TestHandleCallbackResponseIssuer(t *testing.T) {
	f := newFixture(t, nil)

	_, err := f.authN.HandleCallback(f.context(), url.Values{"state": {f.startLogin().Get("state")}, "code": {testCode}, "iss": {f.idp.server.URL}})
	require.NoError(t, err)

	_, err = f.authN.HandleCallback(f.context(), url.Values{"state": {f.startLogin().Get("state")}, "code": {testCode}, "iss": {"https://evil.example.com"}})
	requireError(t, err, "different issuer")
}

func TestHandleCallbackDisabledDomain(t *testing.T) {
	f := newFixture(t, nil)
	state := f.startLogin().Get("state")

	require.NoError(t, f.domain.Update(&authtypes.UpdatableAuthDomain{Enabled: false, Config: f.domain.Config()}))

	_, err := f.authN.HandleCallback(f.context(), url.Values{"state": {state}, "code": {testCode}})
	requireError(t, err, "disabled")
}

func TestHandleCallbackIssuerAlias(t *testing.T) {
	const alias = "https://login.example.com/tenant"

	f := newFixture(t, func(config *authtypes.OIDCConfig) { config.IssuerAlias = alias })
	f.idp.metadataIssuer = "https://login.example.com/{tenant}"

	// A token of the alias is accepted, one of the discovery URL is not.
	f.idp.editIDToken = func(c jwt.MapClaims) { c["iss"] = alias }
	_, err := f.login()
	require.NoError(t, err)

	f.idp.editIDToken = nil
	_, err = f.login()
	requireError(t, err, "failed to verify token")
}

func TestHandleCallbackClaimMapping(t *testing.T) {
	mapping := authtypes.AttributeMapping{Email: "upn", Name: "display_name", Groups: "https://example.com/groups", Role: "signoz_role"}

	f := newFixture(t, func(config *authtypes.OIDCConfig) { config.ClaimMapping = mapping })
	f.idp.editIDToken = func(c jwt.MapClaims) {
		c["upn"] = "Jane@Example.com"
		c["display_name"] = "Jane"
		c["https://example.com/groups"] = []string{"a", "b"}
		c["signoz_role"] = "EDITOR"
	}

	identity, err := f.login()
	require.NoError(t, err)
	assert.Equal(t, "jane@example.com", identity.Email.StringValue())
	assert.Equal(t, "Jane", identity.Name)
	assert.Equal(t, []string{"a", "b"}, identity.Groups)
	assert.Equal(t, "EDITOR", identity.Role)

	// email_verified is about "email", not about the mapped claim.
	f.idp.editIDToken = func(c jwt.MapClaims) { c["upn"] = "admin@example.com" }
	_, err = f.login()
	requireError(t, err, "email is not verified")
}

func TestHandleCallbackGroupsAndRole(t *testing.T) {
	testCases := []struct {
		name     string
		groups   any
		role     any
		want     []string
		wantRole string
	}{
		{name: "Array", groups: []any{"admins", "devs"}, role: "ADMIN", want: []string{"admins", "devs"}, wantRole: "ADMIN"},
		{name: "String", groups: "team one, admins", role: []any{"ADMIN"}, want: []string{"team one, admins"}, wantRole: "ADMIN"},
		{name: "OtherTypes", groups: []any{1, "devs", nil, map[string]any{}}, role: []any{"VIEWER", "ADMIN"}, want: []string{"devs"}, wantRole: ""},
		{name: "Object", groups: map[string]any{"a": "b"}, role: true, want: nil, wantRole: ""},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newFixture(t, nil)
			f.idp.editIDToken = func(c jwt.MapClaims) {
				c["groups"] = testCase.groups
				c["role"] = testCase.role
			}

			identity, err := f.login()
			require.NoError(t, err)
			assert.Equal(t, testCase.want, identity.Groups)
			assert.Equal(t, testCase.wantRole, identity.Role)
		})
	}
}

func TestHandleCallbackUserInfo(t *testing.T) {
	enable := func(config *authtypes.OIDCConfig) { config.GetUserInfo = true }

	t.Run("CompletesThinToken", func(t *testing.T) {
		f := newFixture(t, enable)
		f.idp.editIDToken = func(c jwt.MapClaims) {
			delete(c, "email")
			delete(c, "email_verified")
			delete(c, "name")
		}
		f.idp.userInfo = map[string]any{"sub": testSubject, "email": "jane@example.com", "email_verified": "true", "name": "Jane", "groups": []string{"devs"}}

		identity, err := f.login()
		require.NoError(t, err)
		assert.Equal(t, "jane@example.com", identity.Email.StringValue())
		assert.Equal(t, "Jane", identity.Name)
		assert.Equal(t, []string{"devs"}, identity.Groups)
	})

	t.Run("DoesNotOverrideToken", func(t *testing.T) {
		f := newFixture(t, enable)
		f.idp.userInfo = map[string]any{"sub": testSubject, "email": "admin@example.com", "email_verified": true}

		identity, err := f.login()
		require.NoError(t, err)
		assert.Equal(t, "jane@example.com", identity.Email.StringValue())
	})

	t.Run("VerifiedFlagOfAnotherEmail", func(t *testing.T) {
		f := newFixture(t, enable)
		f.idp.editIDToken = func(c jwt.MapClaims) { delete(c, "email_verified") }
		f.idp.userInfo = map[string]any{"sub": testSubject, "email": "other@example.com", "email_verified": true}

		_, err := f.login()
		requireError(t, err, "email is not verified")
	})

	for name, userInfo := range map[string]map[string]any{
		"SubjectMismatch": {"sub": "subject-2", "email": "jane@example.com", "email_verified": true},
		"SubjectMissing":  {"email": "jane@example.com", "email_verified": true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, enable)
			f.idp.userInfo = userInfo

			_, err := f.login()
			requireError(t, err, "different user")
		})
	}

	t.Run("EndpointFails", func(t *testing.T) {
		f := newFixture(t, enable)

		_, err := f.login()
		requireError(t, err, "failed to get userinfo")
	})
}
