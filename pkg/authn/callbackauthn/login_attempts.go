// Package callbackauthn has what the callback providers share.
//
// # How a callback is tied to the login that caused it
//
// LoginURL can only return a URL, so what a login needs to remember is stored on
// the server: an authtypes.LoginAttempt with the auth domain, the site to return
// to, the nonce and the browser ID. It is stored in the cache under a random
// state, and only the state and the nonce leave the server.
//
//   - Forged or replayed state: the state has no content, it is only a key. A
//     state that was not issued here is not found, and the callback reads and
//     deletes the attempt in one step, so it works once and expires after
//     authtypes.LoginAttemptTTL.
//   - Login CSRF, where a victim is made to open the callback of an attacker's
//     login: the session handler puts a random browser ID in an HttpOnly cookie
//     when it hands out the login URL. The callback needs the same cookie.
//
// With more than one replica the cache must be shared (the redis provider), as
// for the OAuth consent flow of the session module.
package callbackauthn

import (
	"context"
	"net/url"

	"github.com/SigNoz/signoz/pkg/cache"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/cachetypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

// The auth domain, and so the org, is only known after the attempt is read.
var emptyOrgID valuer.UUID = valuer.UUID{}

type LoginAttempts struct {
	cache cache.Cache
}

func NewLoginAttempts(cache cache.Cache) *LoginAttempts {
	return &LoginAttempts{cache: cache}
}

// Start remembers a login of the browser in ctx, and returns the state to send to the provider.
func (attempts *LoginAttempts) Start(ctx context.Context, domainID valuer.UUID, siteURL *url.URL) (string, *authtypes.LoginAttempt, error) {
	browserID, err := authtypes.BrowserIDFromContext(ctx)
	if err != nil {
		return "", nil, err
	}

	state, attempt := authtypes.NewLoginAttempt(domainID, siteURL, browserID)
	if err := attempts.cache.Set(ctx, emptyOrgID, loginAttemptCacheKey(state), attempt, authtypes.LoginAttemptTTL); err != nil {
		return "", nil, err
	}

	return state, attempt, nil
}

// Consume returns the login that state belongs to, at most once and only to the browser that started it.
func (attempts *LoginAttempts) Consume(ctx context.Context, state string) (*authtypes.LoginAttempt, error) {
	attempt := new(authtypes.LoginAttempt)
	if err := attempts.cache.GetAndDelete(ctx, emptyOrgID, loginAttemptCacheKey(state), attempt); err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			return nil, errors.New(errors.TypeInvalidInput, authtypes.ErrCodeInvalidState, "the login has expired or was already used, please log in again")
		}

		return nil, err
	}

	if attempt.IsExpired() {
		return nil, errors.New(errors.TypeInvalidInput, authtypes.ErrCodeInvalidState, "the login has expired or was already used, please log in again")
	}

	browserID, err := authtypes.BrowserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if !attempt.VerifyBrowserID(browserID) {
		return nil, errors.New(errors.TypeInvalidInput, authtypes.ErrCodeInvalidState, "the login was not started in this browser")
	}

	return attempt, nil
}

func loginAttemptCacheKey(state string) string {
	return "login_attempt::" + cachetypes.NewSha1CacheKey(state)
}
