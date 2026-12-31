package implsession

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	otp "github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/SigNoz/signoz/pkg/authn"
	"github.com/SigNoz/signoz/pkg/authn/authnstore/sqlauthnstore"
	"github.com/SigNoz/signoz/pkg/authn/passwordauthn/emailpasswordauthn"
	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/global"
	"github.com/SigNoz/signoz/pkg/modules/totp/impltotp"
	"github.com/SigNoz/signoz/pkg/modules/totp/totptest"
	"github.com/SigNoz/signoz/pkg/modules/user/impluser"
	"github.com/SigNoz/signoz/pkg/tokenizer"
	"github.com/SigNoz/signoz/pkg/tokenizer/tokenizertest"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

func TestCreateSessionByEmailPassword_TOTP(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	settings := factorytest.NewSettings()
	userGetter := impluser.NewGetter(impluser.NewStore(sqlstore, settings), nil, nil)
	totpModule := impltotp.NewModule(settings, impltotp.NewStore(sqlstore), userGetter)
	authNs := map[authtypes.AuthNProvider]authn.AuthN{
		authtypes.AuthNProviderEmailPassword: emailpasswordauthn.New(sqlauthnstore.NewStore(sqlstore)),
	}

	mockTokenizer := tokenizertest.NewMockTokenizer(t)
	mockTokenizer.On("CreateToken", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(new(authtypes.Token), nil)
	mockTokenizer.On("Config").Return(tokenizer.Config{})

	handler := NewHandler(NewModule(settings, authNs, nil, userGetter, nil, mockTokenizer, nil, nil, nil, nil, global.Config{}, totpModule), global.Config{})
	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())

	login := func(password string, code string) (int, string) {
		data, err := json.Marshal(map[string]string{"email": "jane@example.com", "password": password, "orgId": user.OrgID.StringValue(), "code": code})
		require.NoError(t, err)

		rw := httptest.NewRecorder()
		handler.CreateSessionByEmailPassword(rw, httptest.NewRequest(http.MethodPost, "/api/v2/sessions/email_password", strings.NewReader(string(data))))
		return rw.Code, rw.Body.String()
	}

	wrongPasswordStatus, wrongPasswordBody := login("wrong", "")
	require.Equal(t, http.StatusUnauthorized, wrongPasswordStatus)
	status, _ := login(totptest.Password, "")
	require.Equal(t, http.StatusOK, status)

	setup, err := totpModule.Create(t.Context(), user.OrgID, user.ID, totptest.Password)
	require.NoError(t, err)
	status, _ = login(totptest.Password, "")
	assert.Equal(t, http.StatusOK, status, "a pending factor must not affect the login")

	now := time.Now()
	setupCode, err := otp.GenerateCode(setup.Secret, now)
	require.NoError(t, err)
	_, err = totpModule.Confirm(t.Context(), user.ID, setupCode)
	require.NoError(t, err)
	mockTokenizer.AssertNumberOfCalls(t, "CreateToken", 2)

	// More often than the number of allowed wrong codes: a wrong password must not lock the user out.
	for range types.TOTPMaxAttempts + 1 {
		for _, code := range []string{"", "000000"} {
			status, body := login("wrong", code)
			assert.Equal(t, wrongPasswordStatus, status)
			assert.Equal(t, wrongPasswordBody, body)
		}
	}

	status, body := login(totptest.Password, "")
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.Contains(t, body, `"code":"totp_required"`)

	status, body = login(totptest.Password, setupCode)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.Contains(t, body, `"code":"totp_invalid_code"`)
	mockTokenizer.AssertNumberOfCalls(t, "CreateToken", 2)

	code, err := otp.GenerateCode(setup.Secret, now.Add(30*time.Second))
	require.NoError(t, err)
	status, _ = login(totptest.Password, code)
	assert.Equal(t, http.StatusOK, status)
	mockTokenizer.AssertNumberOfCalls(t, "CreateToken", 3)
}
