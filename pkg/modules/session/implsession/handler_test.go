package implsession

import (
	"context"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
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

	// callbackValues are the values of the last callback.
	callbackValues url.Values
}

func (module *fakeModule) GetSessionContext(ctx context.Context, _ valuer.Email, _ *url.URL) (*authtypes.SessionContext, error) {
	module.browserID, _ = authtypes.BrowserIDFromContext(ctx)

	orgContext := authtypes.NewOrgSessionContext(valuer.GenerateUUID(), "org").AddCallbackAuthNSupport(module.provider, "https://idp.example.com")
	return authtypes.NewSessionContext().AddOrgContext(orgContext), nil
}

func (module *fakeModule) CreateCallbackAuthNSession(ctx context.Context, _ authtypes.AuthNProvider, values url.Values) (string, error) {
	module.callbackValues = values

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

func TestGetSessionContextSetsBrowserIDCookieForSAML(t *testing.T) {
	module := &fakeModule{provider: authtypes.AuthNProviderSAML}
	response := getSessionContext(t, module, "https://signoz.example.com/login")

	require.Len(t, response.Cookies(), 1)
	assert.Equal(t, module.browserID, response.Cookies()[0].Value)
	assert.Equal(t, http.SameSiteLaxMode, response.Cookies()[0].SameSite)
}

func TestGetSessionContextWithoutBrowserIDSetsNoCookie(t *testing.T) {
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

func postSAMLCallback(module session.Module, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/complete/saml?RelayState=query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	rw := httptest.NewRecorder()
	NewHandler(module, global.Config{ExternalURL: &url.URL{Path: "/signoz"}}).CreateSessionBySAMLCallback(rw, req)

	return rw
}

func TestCreateSessionBySAMLCallback(t *testing.T) {
	form := url.Values{"RelayState": {"state"}, "SAMLResponse": {"cmVzcG9uc2U="}}
	resubmittedForm := url.Values{"RelayState": {"state"}, "SAMLResponse": {"cmVzcG9uc2U="}, samlResubmittedField: {"true"}}
	browserID := authtypes.NewBrowserID()
	cookie := &http.Cookie{Name: browserIDCookieName, Value: browserID}

	t.Run("WithCookie", func(t *testing.T) {
		module := &fakeModule{}
		rw := postSAMLCallback(module, form.Encode(), cookie)

		assert.Equal(t, http.StatusSeeOther, rw.Code)
		assert.Equal(t, "https://signoz.example.com/signoz", rw.Header().Get("Location"))
		assert.Equal(t, browserID, module.browserID)
		assert.Equal(t, form, module.callbackValues, "the query must not be used")
	})

	t.Run("CrossSite_CookieArrivesWithSecondPost", func(t *testing.T) {
		module := &fakeModule{}
		rw := postSAMLCallback(module, form.Encode())

		require.Equal(t, http.StatusOK, rw.Code)
		assert.Nil(t, module.callbackValues)
		assert.Equal(t, "no-store", rw.Header().Get("Cache-Control"))
		assert.Contains(t, rw.Header().Get("Content-Security-Policy"), "default-src 'none'")

		resubmitted := url.Values{}
		for _, input := range regexp.MustCompile(`<input type="hidden" name="([^"]*)" value="([^"]*)">`).FindAllStringSubmatch(rw.Body.String(), -1) {
			resubmitted.Set(input[1], html.UnescapeString(input[2]))
		}
		assert.Equal(t, resubmittedForm, resubmitted)

		rw = postSAMLCallback(module, resubmitted.Encode(), cookie)
		assert.Equal(t, "https://signoz.example.com/signoz", rw.Header().Get("Location"))
		assert.Equal(t, browserID, module.browserID)
	})

	t.Run("NoCookieAfterResubmit", func(t *testing.T) {
		rw := postSAMLCallback(&fakeModule{}, resubmittedForm.Encode())

		assert.Equal(t, http.StatusSeeOther, rw.Code)
		assert.Contains(t, rw.Header().Get("Location"), "/signoz/login?callbackauthnerr=true")
	})

	t.Run("ResubmitPageEscapesValues", func(t *testing.T) {
		rw := postSAMLCallback(&fakeModule{}, url.Values{"RelayState": {`"><script>alert(1)</script>`}, "SAMLResponse": {`"><img src=x>`}}.Encode())

		require.Equal(t, http.StatusOK, rw.Code)
		assert.NotContains(t, rw.Body.String(), "<script>alert")
		assert.NotContains(t, rw.Body.String(), "<img")
	})

	t.Run("TooLarge", func(t *testing.T) {
		module := &fakeModule{}
		rw := postSAMLCallback(module, "SAMLResponse="+strings.Repeat("A", maxSAMLFormBytes), cookie)

		assert.Equal(t, http.StatusSeeOther, rw.Code)
		assert.Contains(t, rw.Header().Get("Location"), "/signoz/login?callbackauthnerr=true")
		assert.Nil(t, module.callbackValues)
	})
}
