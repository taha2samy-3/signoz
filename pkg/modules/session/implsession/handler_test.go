package implsession

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/global"
	"github.com/SigNoz/signoz/pkg/modules/session"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

// fakeModule records the browser ID that the handler passes on.
type fakeModule struct {
	session.Module
	provider  authtypes.AuthNProvider
	browserID string
}

func (module *fakeModule) GetSessionContext(ctx context.Context, _ valuer.Email, _ *url.URL) (*authtypes.SessionContext, error) {
	module.browserID, _ = authtypes.BrowserIDFromContext(ctx)

	orgContext := authtypes.NewOrgSessionContext(valuer.GenerateUUID(), "org").AddCallbackAuthNSupport(module.provider, "https://idp.example.com")
	return authtypes.NewSessionContext().AddOrgContext(orgContext), nil
}

func (module *fakeModule) CreateCallbackAuthNSession(ctx context.Context, _ authtypes.AuthNProvider, _ url.Values) (string, error) {
	browserID, err := authtypes.BrowserIDFromContext(ctx)
	if err != nil {
		return "", errors.New(errors.TypeInvalidInput, authtypes.ErrCodeInvalidState, "no browser id")
	}

	module.browserID = browserID
	return "https://signoz.example.com/signoz", nil
}

func getSessionContext(t *testing.T, module session.Module, ref string, cookies ...*http.Cookie) *http.Response {
	t.Helper()

	query := url.Values{"email": {"jane@example.com"}, "ref": {ref}}
	req := httptest.NewRequest(http.MethodGet, "/api/v2/sessions/context?"+query.Encode(), nil)
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	rw := httptest.NewRecorder()
	NewHandler(module, global.Config{ExternalURL: &url.URL{Path: "/signoz"}}).GetSessionContext(rw, req)
	require.Equal(t, http.StatusOK, rw.Code)

	return rw.Result()
}

func TestGetSessionContextSetsBrowserIDCookie(t *testing.T) {
	module := &fakeModule{provider: authtypes.AuthNProviderOIDC}
	response := getSessionContext(t, module, "https://signoz.example.com/signoz/login")

	require.Len(t, response.Cookies(), 1)
	cookie := response.Cookies()[0]
	assert.Equal(t, module.browserID, cookie.Value)
	assert.Equal(t, "/signoz/", cookie.Path)
	assert.Equal(t, int(authtypes.LoginAttemptTTL.Seconds()), cookie.MaxAge)
	assert.True(t, cookie.HttpOnly)
	assert.True(t, cookie.Secure)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	assert.Equal(t, "no-store", response.Header.Get("Cache-Control"))

	// A second tab must not break the login of the first.
	response = getSessionContext(t, module, "http://localhost:8080/login", cookie)
	require.Len(t, response.Cookies(), 1)
	assert.Equal(t, cookie.Value, response.Cookies()[0].Value)
	assert.False(t, response.Cookies()[0].Secure)

	// A value that was not made by the server is replaced.
	response = getSessionContext(t, module, "http://localhost:8080/login", &http.Cookie{Name: browserIDCookieName, Value: "chosen"})
	require.Len(t, response.Cookies(), 1)
	assert.NotEqual(t, "chosen", response.Cookies()[0].Value)
}

func TestGetSessionContextWithoutOIDCSetsNoCookie(t *testing.T) {
	response := getSessionContext(t, &fakeModule{provider: authtypes.AuthNProviderGoogle}, "https://signoz.example.com/login")
	assert.Empty(t, response.Cookies())
}

func TestCreateSessionByOIDCCallback(t *testing.T) {
	module := &fakeModule{}
	handler := NewHandler(module, global.Config{ExternalURL: &url.URL{Path: "/signoz"}})
	browserID := authtypes.NewBrowserID()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/complete/oidc?state=state&code=code", nil)
	req.AddCookie(&http.Cookie{Name: browserIDCookieName, Value: browserID})
	rw := httptest.NewRecorder()
	handler.CreateSessionByOIDCCallback(rw, req)
	assert.Equal(t, http.StatusSeeOther, rw.Code)
	assert.Equal(t, "https://signoz.example.com/signoz", rw.Header().Get("Location"))
	assert.Equal(t, browserID, module.browserID)

	rw = httptest.NewRecorder()
	handler.CreateSessionByOIDCCallback(rw, httptest.NewRequest(http.MethodGet, "/api/v1/complete/oidc?state=state&code=code", nil))
	assert.Equal(t, http.StatusSeeOther, rw.Code)
	assert.Contains(t, rw.Header().Get("Location"), "/signoz/login?callbackauthnerr=true")
}
