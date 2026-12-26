package impltotp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/modules/totp/totptest"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serve(t *testing.T, handlerFunc http.HandlerFunc, claims authtypes.Claims, id string, body map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	data, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(data)))
	req = mux.SetURLVars(req.WithContext(authtypes.NewContextWithClaims(t.Context(), claims)), map[string]string{"id": id})
	rw := httptest.NewRecorder()
	handlerFunc(rw, req)

	return rw
}

func decode[T any](t *testing.T, rw *httptest.ResponseRecorder) T {
	t.Helper()

	var response struct {
		Data T `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rw.Body.Bytes(), &response))

	return response.Data
}

func assertResponseError(t *testing.T, rw *httptest.ResponseRecorder, status int, code errors.Code) {
	t.Helper()

	var response struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.Unmarshal(rw.Body.Bytes(), &response))
	assert.Equal(t, status, rw.Code)
	assert.Equal(t, code.String(), response.Error.Code)
}

func TestHandler(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	handler := NewHandler(newTestModule(sqlstore))
	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())
	claims := authtypes.Claims{UserID: user.ID.StringValue(), OrgID: user.OrgID.StringValue()}

	assertResponseError(t, serve(t, handler.Create, claims, "", map[string]string{"password": "wrong"}), http.StatusBadRequest, types.ErrCodeIncorrectPassword)

	rw := serve(t, handler.Create, claims, "", map[string]string{"password": totptest.Password})
	require.Equal(t, http.StatusCreated, rw.Code)
	assert.Equal(t, "no-store", rw.Header().Get("Cache-Control"))
	setup := decode[types.GettableFactorTOTPSetup](t, rw)

	assertResponseError(t, serve(t, handler.Confirm, claims, "", map[string]string{"code": wrongCode(t, setup.Secret)}), http.StatusBadRequest, types.ErrCodeTOTPInvalidCode)

	code, nextCode := currentAndNextCode(t, setup.Secret)
	rw = serve(t, handler.Confirm, claims, "", map[string]string{"code": code})
	require.Equal(t, http.StatusOK, rw.Code)
	assert.Equal(t, "no-store", rw.Header().Get("Cache-Control"))
	recoveryCodes := decode[types.GettableFactorTOTPRecoveryCodes](t, rw).RecoveryCodes
	require.Len(t, recoveryCodes, 10)

	assertResponseError(t, serve(t, handler.Create, claims, "", map[string]string{"password": totptest.Password}), http.StatusConflict, types.ErrCodeTOTPAlreadyEnabled)

	rw = serve(t, handler.RegenerateRecoveryCodes, claims, "", map[string]string{"password": totptest.Password, "code": nextCode})
	require.Equal(t, http.StatusOK, rw.Code)
	assert.Equal(t, "no-store", rw.Header().Get("Cache-Control"))
	recoveryCodes = decode[types.GettableFactorTOTPRecoveryCodes](t, rw).RecoveryCodes

	rw = serve(t, handler.Get, claims, "", nil)
	require.Equal(t, http.StatusOK, rw.Code)
	assert.Equal(t, types.GettableFactorTOTP{Enabled: true, RecoveryCodesRemaining: 10}, decode[types.GettableFactorTOTP](t, rw))
	assert.NotContains(t, rw.Body.String(), setup.Secret)

	for range types.TOTPMaxAttempts {
		assertResponseError(t, serve(t, handler.Disable, claims, "", map[string]string{"password": totptest.Password, "code": wrongCode(t, setup.Secret)}), http.StatusBadRequest, types.ErrCodeTOTPInvalidCode)
	}
	rw = serve(t, handler.Disable, claims, "", map[string]string{"password": totptest.Password, "code": recoveryCodes[0]})
	assertResponseError(t, rw, http.StatusTooManyRequests, types.ErrCodeTOTPTooManyAttempts)
	assert.NotEmpty(t, rw.Header().Get("Retry-After"))

	assertResponseError(t, serve(t, handler.DeleteForUser, claims, user.ID.StringValue(), nil), http.StatusForbidden, errors.CodeForbidden)

	admin := authtypes.Claims{UserID: valuer.GenerateUUID().StringValue(), OrgID: user.OrgID.StringValue()}
	assert.Equal(t, http.StatusNoContent, serve(t, handler.DeleteForUser, admin, user.ID.StringValue(), nil).Code)
	assertResponseError(t, serve(t, handler.DeleteForUser, admin, user.ID.StringValue(), nil), http.StatusNotFound, types.ErrCodeTOTPNotFound)
	assertResponseError(t, serve(t, handler.Disable, claims, "", map[string]string{"password": totptest.Password, "code": nextCode}), http.StatusNotFound, types.ErrCodeTOTPNotFound)
}

func TestHandler_ServiceAccount(t *testing.T) {
	handler := NewHandler(newTestModule(totptest.NewSQLStore(t)))
	claims := authtypes.Claims{ServiceAccountID: valuer.GenerateUUID().StringValue(), OrgID: valuer.GenerateUUID().StringValue()}

	assert.Equal(t, http.StatusBadRequest, serve(t, handler.Get, claims, "", nil).Code)
}
