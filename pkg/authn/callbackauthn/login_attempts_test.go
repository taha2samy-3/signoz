package callbackauthn

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/SigNoz/signoz/pkg/cache"
	"github.com/SigNoz/signoz/pkg/cache/cachetest"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

func TestLoginAttemptsConsume(t *testing.T) {
	memoryCache, err := cachetest.New(cache.Config{Provider: "memory", Memory: cache.Memory{NumCounters: 1000, MaxCost: 1 << 20}})
	require.NoError(t, err)

	attempts := NewLoginAttempts(memoryCache)
	domainID := valuer.GenerateUUID()
	siteURL := &url.URL{Scheme: "https", Host: "signoz.example.com"}
	browser := authtypes.NewContextWithBrowserID(context.Background(), authtypes.NewBrowserID())

	t.Run("Once", func(t *testing.T) {
		state, started, err := attempts.Start(browser, domainID, siteURL)
		require.NoError(t, err)

		consumed, err := attempts.Consume(browser, state)
		require.NoError(t, err)
		assert.Equal(t, domainID, consumed.DomainID)
		assert.Equal(t, siteURL.String(), consumed.SiteURL)
		assert.Equal(t, started.Nonce, consumed.Nonce)

		_, err = attempts.Consume(browser, state)
		assert.True(t, errors.Asc(err, authtypes.ErrCodeInvalidState))
	})

	t.Run("Expired", func(t *testing.T) {
		browserID, err := authtypes.BrowserIDFromContext(browser)
		require.NoError(t, err)

		state, attempt := authtypes.NewLoginAttempt(domainID, siteURL, browserID)
		attempt.ExpiresAt = time.Now().Add(-time.Second)
		require.NoError(t, memoryCache.Set(browser, emptyOrgID, loginAttemptCacheKey(state), attempt, time.Minute))

		_, err = attempts.Consume(browser, state)
		assert.True(t, errors.Asc(err, authtypes.ErrCodeInvalidState))
	})

	t.Run("OtherBrowser", func(t *testing.T) {
		state, _, err := attempts.Start(browser, domainID, siteURL)
		require.NoError(t, err)

		other := authtypes.NewContextWithBrowserID(context.Background(), authtypes.NewBrowserID())
		_, err = attempts.Consume(other, state)
		assert.True(t, errors.Asc(err, authtypes.ErrCodeInvalidState))
	})

	t.Run("NoBrowserID", func(t *testing.T) {
		_, _, err := attempts.Start(context.Background(), domainID, siteURL)
		assert.True(t, errors.Asc(err, authtypes.ErrCodeInvalidState))
	})
}
