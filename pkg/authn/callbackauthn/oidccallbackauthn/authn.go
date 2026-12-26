// Package oidccallbackauthn logs users in with any OpenID Connect provider,
// using the authorization code flow.
//
// # How a callback is tied to the login that caused it
//
// LoginURL can only return a URL, so what a login needs to remember is stored on
// the server: an authtypes.LoginAttempt with the auth domain, the site to return
// to, the nonce, the PKCE verifier and the browser ID. It is stored in the cache
// under a random state, and only the state, the nonce and the hash of the
// verifier leave the server.
//
//   - Forged or replayed state: the state has no content, it is only a key. A
//     state that was not issued here is not found, and the callback reads and
//     deletes the attempt in one step, so it works once and expires after
//     authtypes.LoginAttemptTTL.
//   - Login CSRF, where a victim is made to open the callback of an attacker's
//     login: the session handler puts a random browser ID in an HttpOnly cookie
//     when it hands out the login URL. The callback needs the same cookie.
//   - Stolen or injected code: the provider only exchanges the code for the PKCE
//     verifier (S256), and the ID token must contain the nonce.
//
// With more than one replica the cache must be shared (the redis provider), as
// for the OAuth consent flow of the session module.
package oidccallbackauthn

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/SigNoz/signoz/pkg/authn"
	"github.com/SigNoz/signoz/pkg/cache"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/global"
	"github.com/SigNoz/signoz/pkg/http/client"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/cachetypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

const (
	redirectPath string = "/api/v1/complete/oidc"
)

var (
	scopes []string = []string{oidc.ScopeOpenID, "email", "profile"}

	// The auth domain, and so the org, is only known after the attempt is read.
	emptyOrgID valuer.UUID = valuer.UUID{}
)

var _ authn.CallbackAuthN = (*AuthN)(nil)

type AuthN struct {
	store        authtypes.AuthNStore
	cache        cache.Cache
	settings     factory.ScopedProviderSettings
	httpClient   *http.Client
	globalConfig global.Config
}

func New(ctx context.Context, store authtypes.AuthNStore, cache cache.Cache, providerSettings factory.ProviderSettings, globalConfig global.Config) (*AuthN, error) {
	settings := factory.NewScopedProviderSettings(providerSettings, "github.com/SigNoz/signoz/pkg/authn/callbackauthn/oidccallbackauthn")

	httpClient, err := client.New(settings.Logger(), providerSettings.TracerProvider, providerSettings.MeterProvider)
	if err != nil {
		return nil, err
	}

	return &AuthN{
		store:        store,
		cache:        cache,
		settings:     settings,
		httpClient:   httpClient.Client(),
		globalConfig: globalConfig,
	}, nil
}

func (a *AuthN) LoginURL(ctx context.Context, siteURL *url.URL, authDomain *authtypes.AuthDomain) (string, error) {
	oidcConfig, err := authDomain.Config().OIDCConfig()
	if err != nil {
		return "", err
	}

	browserID, err := authtypes.BrowserIDFromContext(ctx)
	if err != nil {
		return "", err
	}

	provider, err := a.newProvider(ctx, oidcConfig)
	if err != nil {
		return "", err
	}

	state, attempt := authtypes.NewLoginAttempt(authDomain.StorableAuthDomain().ID, siteURL, browserID)
	if err := a.cache.Set(ctx, emptyOrgID, loginAttemptCacheKey(state), attempt, authtypes.LoginAttemptTTL); err != nil {
		return "", err
	}

	return a.oauth2Config(siteURL, oidcConfig, provider).AuthCodeURL(
		state,
		oidc.Nonce(attempt.Nonce),
		oauth2.S256ChallengeOption(attempt.CodeVerifier),
	), nil
}

func (a *AuthN) HandleCallback(ctx context.Context, query url.Values) (*authtypes.CallbackIdentity, error) {
	// Nothing else in the query can be trusted before this.
	attempt, err := a.consumeLoginAttempt(ctx, query.Get("state"))
	if err != nil {
		return nil, err
	}

	if code := query.Get("error"); code != "" {
		a.settings.Logger().ErrorContext(ctx, "oidc: error while authenticating", slog.String("error", code), slog.String("error_description", query.Get("error_description")))
		return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: the identity provider rejected the login").WithAdditional(nonEmpty(code, query.Get("error_description"))...)
	}

	siteURL, err := url.Parse(attempt.SiteURL)
	if err != nil {
		return nil, errors.Wrapf(err, errors.TypeInternal, authtypes.ErrCodeInvalidState, "oidc: invalid site url")
	}

	authDomain, err := a.store.GetAuthDomainFromID(ctx, attempt.DomainID)
	if err != nil {
		return nil, err
	}

	if !authDomain.Enabled() {
		return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: single sign-on is disabled for this domain")
	}

	oidcConfig, err := authDomain.Config().OIDCConfig()
	if err != nil {
		return nil, err
	}

	provider, err := a.newProvider(ctx, oidcConfig)
	if err != nil {
		return nil, err
	}

	if err := a.verifyResponseIssuer(ctx, query, oidcConfig); err != nil {
		return nil, err
	}

	claims, err := a.getClaims(ctx, query.Get("code"), siteURL, attempt, oidcConfig, provider)
	if err != nil {
		return nil, err
	}

	email, err := a.getEmail(ctx, claims, oidcConfig, authDomain.StorableAuthDomain().Name)
	if err != nil {
		return nil, err
	}

	return authtypes.NewCallbackIdentity(
		claims.getString(oidcConfig.ClaimMapping.Name),
		email,
		authDomain.StorableAuthDomain().OrgID,
		authtypes.NewState(siteURL, attempt.DomainID),
		claims.getStrings(oidcConfig.ClaimMapping.Groups),
		claims.getString(oidcConfig.ClaimMapping.Role),
	), nil
}

func (a *AuthN) ProviderInfo(ctx context.Context, authDomain *authtypes.AuthDomain) *authtypes.AuthNProviderInfo {
	return &authtypes.AuthNProviderInfo{
		RelayStatePath: nil,
	}
}

// consumeLoginAttempt returns the login that state belongs to, at most once.
func (a *AuthN) consumeLoginAttempt(ctx context.Context, state string) (*authtypes.LoginAttempt, error) {
	attempt := new(authtypes.LoginAttempt)
	if err := a.cache.GetAndDelete(ctx, emptyOrgID, loginAttemptCacheKey(state), attempt); err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			return nil, errors.New(errors.TypeInvalidInput, authtypes.ErrCodeInvalidState, "oidc: the login has expired or was already used, please log in again")
		}

		return nil, err
	}

	if attempt.IsExpired() {
		return nil, errors.New(errors.TypeInvalidInput, authtypes.ErrCodeInvalidState, "oidc: the login has expired or was already used, please log in again")
	}

	browserID, err := authtypes.BrowserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if !attempt.VerifyBrowserID(browserID) {
		a.settings.Logger().ErrorContext(ctx, "oidc: callback from a different browser", slog.String("domain_id", attempt.DomainID.StringValue()))
		return nil, errors.New(errors.TypeInvalidInput, authtypes.ErrCodeInvalidState, "oidc: the login was not started in this browser")
	}

	return attempt, nil
}

// verifyResponseIssuer checks the optional iss parameter of the callback (RFC 9207). All
// providers share one redirect URI, so this is what stops one provider from passing on
// the response of another.
func (a *AuthN) verifyResponseIssuer(ctx context.Context, query url.Values, oidcConfig authtypes.OIDCConfig) error {
	if !query.Has("iss") {
		return nil
	}

	if issuer := expectedIssuer(oidcConfig); query.Get("iss") != issuer {
		a.settings.Logger().ErrorContext(ctx, "oidc: callback from a different issuer", slog.String("expected", issuer), slog.String("actual", query.Get("iss")))
		return errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: the response came from a different issuer")
	}

	return nil
}

// getClaims exchanges the code and returns the claims of the verified ID token, completed
// with the claims of the userinfo endpoint when that is configured.
func (a *AuthN) getClaims(ctx context.Context, code string, siteURL *url.URL, attempt *authtypes.LoginAttempt, oidcConfig authtypes.OIDCConfig, provider *oidc.Provider) (claimSources, error) {
	ctx = oidc.ClientContext(ctx, a.httpClient)

	token, err := a.oauth2Config(siteURL, oidcConfig, provider).Exchange(ctx, code, oauth2.VerifierOption(attempt.CodeVerifier))
	if err != nil {
		var retrieveError *oauth2.RetrieveError
		if errors.As(err, &retrieveError) {
			// Not the error itself: it can contain the whole response body.
			a.settings.Logger().ErrorContext(ctx, "oidc: failed to get token", slog.Int("status", retrieveError.Response.StatusCode), slog.String("error", retrieveError.ErrorCode), slog.String("error_description", retrieveError.ErrorDescription))
			return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: failed to get token").WithAdditional(nonEmpty(retrieveError.ErrorCode, retrieveError.ErrorDescription)...)
		}

		a.settings.Logger().ErrorContext(ctx, "oidc: failed to get token", errors.Attr(err))
		return nil, errors.New(errors.TypeInternal, errors.CodeInternal, "oidc: failed to get token")
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "oidc: no id_token in token response")
	}

	// Checks the signature, the issuer, the audience and the expiry.
	idToken, err := provider.VerifierContext(ctx, &oidc.Config{ClientID: oidcConfig.ClientID}).Verify(ctx, rawIDToken)
	if err != nil {
		a.settings.Logger().ErrorContext(ctx, "oidc: failed to verify token", errors.Attr(err))
		return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: failed to verify token")
	}

	if !attempt.VerifyNonce(idToken.Nonce) {
		a.settings.Logger().ErrorContext(ctx, "oidc: unexpected nonce in token")
		return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: failed to verify token")
	}

	if idToken.Subject == "" {
		return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: no sub claim in token")
	}

	idTokenClaims := make(map[string]any)
	if err := idToken.Claims(&idTokenClaims); err != nil {
		a.settings.Logger().ErrorContext(ctx, "oidc: missing or invalid claims", errors.Attr(err))
		return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: missing or invalid claims")
	}

	if !oidcConfig.GetUserInfo {
		return claimSources{idTokenClaims}, nil
	}

	userInfo, err := provider.UserInfo(ctx, oauth2.StaticTokenSource(token))
	if err != nil {
		a.settings.Logger().ErrorContext(ctx, "oidc: failed to get userinfo", errors.Attr(err))
		return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: failed to get userinfo")
	}

	// OpenID Connect Core 1.0, section 5.3.2: otherwise the response must not be used.
	if userInfo.Subject != idToken.Subject {
		a.settings.Logger().ErrorContext(ctx, "oidc: userinfo is about a different subject")
		return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: userinfo is about a different user")
	}

	userInfoClaims := make(map[string]any)
	if err := userInfo.Claims(&userInfoClaims); err != nil {
		a.settings.Logger().ErrorContext(ctx, "oidc: missing or invalid userinfo claims", errors.Attr(err))
		return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: missing or invalid claims")
	}

	return claimSources{idTokenClaims, userInfoClaims}, nil
}

func (a *AuthN) getEmail(ctx context.Context, claims claimSources, oidcConfig authtypes.OIDCConfig, domainName string) (valuer.Email, error) {
	rawEmail := claims.getString(oidcConfig.ClaimMapping.Email)
	if rawEmail == "" {
		a.settings.Logger().ErrorContext(ctx, "oidc: no email in claims", slog.String("claim", oidcConfig.ClaimMapping.Email))
		return valuer.Email{}, errors.Newf(errors.TypeForbidden, errors.CodeForbidden, "oidc: the identity provider sent no %q claim with the email", oidcConfig.ClaimMapping.Email)
	}

	email, err := valuer.NewEmail(rawEmail)
	if err != nil {
		return valuer.Email{}, errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "oidc: failed to parse email").WithAdditional(err.Error())
	}

	if !oidcConfig.InsecureSkipEmailVerified && !claims.isEmailVerified(rawEmail) {
		a.settings.Logger().ErrorContext(ctx, "oidc: email is not verified", slog.String("email", email.StringValue()))
		return valuer.Email{}, errors.New(errors.TypeForbidden, errors.CodeForbidden, "oidc: email is not verified")
	}

	// The provider is only trusted for the domain it is configured for.
	if _, emailDomain, _ := strings.Cut(email.StringValue(), "@"); !strings.EqualFold(emailDomain, domainName) {
		a.settings.Logger().ErrorContext(ctx, "oidc: unexpected email domain", slog.String("expected", domainName), slog.String("actual", emailDomain))
		return valuer.Email{}, errors.Newf(errors.TypeForbidden, errors.CodeForbidden, "oidc: the email does not belong to the domain %q", domainName)
	}

	return email, nil
}

func (a *AuthN) newProvider(ctx context.Context, oidcConfig authtypes.OIDCConfig) (*oidc.Provider, error) {
	ctx = oidc.ClientContext(ctx, a.httpClient)
	if oidcConfig.IssuerAlias != "" {
		// Discover at the issuer, but expect the alias as the issuer from then on.
		ctx = oidc.InsecureIssuerURLContext(ctx, oidcConfig.IssuerAlias)
	}

	provider, err := oidc.NewProvider(ctx, oidcConfig.Issuer)
	if err != nil {
		a.settings.Logger().ErrorContext(ctx, "oidc: failed to discover the identity provider", errors.Attr(err), slog.String("issuer", oidcConfig.Issuer))
		return nil, errors.New(errors.TypeInternal, errors.CodeInternal, "oidc: failed to discover the identity provider")
	}

	return provider, nil
}

func (a *AuthN) oauth2Config(siteURL *url.URL, oidcConfig authtypes.OIDCConfig, provider *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     oidcConfig.ClientID,
		ClientSecret: oidcConfig.ClientSecret,
		Endpoint:     newEndpoint(provider),
		Scopes:       scopes,
		RedirectURL: (&url.URL{
			Scheme: siteURL.Scheme,
			Host:   siteURL.Host,
			Path:   path.Join(a.globalConfig.ExternalPath(), redirectPath),
		}).String(),
	}
}

// newEndpoint sends the client secret the way the provider asks for. Without this the
// library tries both ways, which sends the code twice and hides the first error.
func newEndpoint(provider *oidc.Provider) oauth2.Endpoint {
	endpoint := provider.Endpoint()

	var metadata struct {
		AuthMethods []string `json:"token_endpoint_auth_methods_supported"`
	}
	if err := provider.Claims(&metadata); err != nil {
		return endpoint
	}

	switch {
	case slices.Contains(metadata.AuthMethods, "client_secret_basic"):
		endpoint.AuthStyle = oauth2.AuthStyleInHeader
	case slices.Contains(metadata.AuthMethods, "client_secret_post"):
		endpoint.AuthStyle = oauth2.AuthStyleInParams
	}

	return endpoint
}

func expectedIssuer(oidcConfig authtypes.OIDCConfig) string {
	if oidcConfig.IssuerAlias != "" {
		return oidcConfig.IssuerAlias
	}

	return oidcConfig.Issuer
}

func nonEmpty(values ...string) []string {
	return slices.DeleteFunc(values, func(value string) bool { return value == "" })
}

func loginAttemptCacheKey(state string) string {
	return "login_attempt::" + cachetypes.NewSha1CacheKey(state)
}
