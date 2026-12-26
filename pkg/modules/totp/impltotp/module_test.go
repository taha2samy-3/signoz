package impltotp

import (
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/modules/totp"
	"github.com/SigNoz/signoz/pkg/modules/totp/totptest"
	"github.com/SigNoz/signoz/pkg/modules/user/impluser"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
	otp "github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestModule(sqlstore sqlstore.SQLStore) totp.Module {
	settings := factorytest.NewSettings()
	return NewModule(settings, NewStore(sqlstore), impluser.NewGetter(impluser.NewStore(sqlstore, settings), nil, nil))
}

func codeAt(t *testing.T, secret string, at time.Time) string {
	t.Helper()

	code, err := otp.GenerateCode(secret, at)
	require.NoError(t, err)

	return code
}

// currentAndNextCode returns two codes that are valid now.
func currentAndNextCode(t *testing.T, secret string) (string, string) {
	t.Helper()

	now := time.Now()
	return codeAt(t, secret, now), codeAt(t, secret, now.Add(30*time.Second))
}

// wrongCode returns a code that is far outside of the accepted steps.
func wrongCode(t *testing.T, secret string) string {
	t.Helper()
	return codeAt(t, secret, time.Now().Add(-time.Hour))
}

// enable turns two-factor codes on without using up a code.
func enable(t *testing.T, sqlstore sqlstore.SQLStore, user *types.User) (string, []string) {
	t.Helper()

	module := newTestModule(sqlstore)
	setup, err := module.Create(t.Context(), user.OrgID, user.ID, totptest.Password)
	require.NoError(t, err)

	code, _ := currentAndNextCode(t, setup.Secret)
	recoveryCodes, err := module.Confirm(t.Context(), user.ID, code)
	require.NoError(t, err)

	_, err = sqlstore.BunDB().NewUpdate().Model(new(types.FactorTOTP)).Set("last_used_step = 0").Where("user_id = ?", user.ID).Exec(t.Context())
	require.NoError(t, err)

	return setup.Secret, recoveryCodes
}

func assertError(t *testing.T, err error, code errors.Code, message string) {
	t.Helper()

	require.Error(t, err)
	_, actualCode, actualMessage, _, _, _ := errors.Unwrapb(err)
	assert.Equal(t, code, actualCode)
	assert.Equal(t, message, actualMessage)
}

func TestAuthenticate_NotEnabled(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	module := newTestModule(sqlstore)
	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())
	assert.NoError(t, module.Authenticate(t.Context(), user.ID, ""))

	_, err := module.Create(t.Context(), user.OrgID, user.ID, totptest.Password)
	require.NoError(t, err)
	assert.NoError(t, module.Authenticate(t.Context(), user.ID, ""), "a pending factor must not affect the login")
	assert.NoError(t, module.Authenticate(t.Context(), user.ID, "000000"))

	factor, err := module.Get(t.Context(), user.ID)
	require.NoError(t, err)
	assert.Equal(t, &types.GettableFactorTOTP{}, factor)
}

func TestAuthenticate_Codes(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	module := newTestModule(sqlstore)
	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())
	secret, recoveryCodes := enable(t, sqlstore, user)

	err := module.Authenticate(t.Context(), user.ID, " ")
	assertError(t, err, types.ErrCodeTOTPRequired, "a two-factor code is required")
	assert.True(t, errors.Ast(err, errors.TypeUnauthenticated))

	err = module.Authenticate(t.Context(), user.ID, wrongCode(t, secret))
	assertError(t, err, types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")
	assert.True(t, errors.Ast(err, errors.TypeUnauthenticated))

	code, nextCode := currentAndNextCode(t, secret)
	require.NoError(t, module.Authenticate(t.Context(), user.ID, code[:3]+" "+code[3:]))
	assertError(t, module.Authenticate(t.Context(), user.ID, code), types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")
	require.NoError(t, module.Authenticate(t.Context(), user.ID, nextCode))
	assertError(t, module.Authenticate(t.Context(), user.ID, code), types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")

	require.NoError(t, module.Authenticate(t.Context(), user.ID, recoveryCodes[3]))
	assertError(t, module.Authenticate(t.Context(), user.ID, recoveryCodes[3]), types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")

	factor, err := module.Get(t.Context(), user.ID)
	require.NoError(t, err)
	assert.Equal(t, &types.GettableFactorTOTP{Enabled: true, RecoveryCodesRemaining: 9}, factor)
}

func TestAuthenticate_ParallelReuse(t *testing.T) {
	testCases := []struct {
		name string
		code func(t *testing.T, secret string, recoveryCodes []string) string
	}{
		{name: "TOTPCode", code: func(t *testing.T, secret string, _ []string) string {
			code, _ := currentAndNextCode(t, secret)
			return code
		}},
		{name: "RecoveryCode", code: func(_ *testing.T, _ string, recoveryCodes []string) string { return recoveryCodes[0] }},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			sqlstore := totptest.NewSQLStore(t)
			module := newTestModule(sqlstore)
			user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())
			secret, recoveryCodes := enable(t, sqlstore, user)
			code := testCase.code(t, secret, recoveryCodes)

			assert.Equal(t, 1, countInParallel(t, func() (bool, error) {
				err := module.Authenticate(t.Context(), user.ID, code)
				if hasCode(err, types.ErrCodeTOTPInvalidCode) || hasCode(err, types.ErrCodeTOTPTooManyAttempts) {
					return false, nil
				}
				return err == nil, err
			}))
		})
	}
}

func TestAuthenticate_Lockout(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	module := newTestModule(sqlstore)
	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())
	secret, recoveryCodes := enable(t, sqlstore, user)

	for range types.TOTPMaxAttempts {
		assertError(t, module.Authenticate(t.Context(), user.ID, wrongCode(t, secret)), types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")
	}

	code, _ := currentAndNextCode(t, secret)
	for _, refused := range []string{code, recoveryCodes[0]} {
		err := module.Authenticate(t.Context(), user.ID, refused)
		assertError(t, err, types.ErrCodeTOTPTooManyAttempts, "too many wrong two-factor codes, try again later")
		assert.True(t, errors.Ast(err, errors.TypeTooManyRequests))
		assert.InDelta(t, types.TOTPLockout.Seconds(), errors.RetryDelayOf(err).Seconds(), 10)
	}

	assertError(t, module.Disable(t.Context(), user.ID, totptest.Password, code), types.ErrCodeTOTPTooManyAttempts, "too many wrong two-factor codes, try again later")

	_, err := sqlstore.BunDB().NewUpdate().Model(new(types.FactorTOTP)).Set("last_attempt_at = ?", time.Now().Add(-types.TOTPLockout)).Where("user_id = ?", user.ID).Exec(t.Context())
	require.NoError(t, err)
	require.NoError(t, module.Authenticate(t.Context(), user.ID, code))

	// The correct code reset the counter.
	for range types.TOTPMaxAttempts {
		assertError(t, module.Authenticate(t.Context(), user.ID, wrongCode(t, secret)), types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")
	}
}

func TestCreate(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	module := newTestModule(sqlstore)
	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())

	_, err := module.Create(t.Context(), user.OrgID, user.ID, "wrong")
	assertError(t, err, types.ErrCodeIncorrectPassword, "password is incorrect")
	assert.True(t, errors.Ast(err, errors.TypeInvalidInput))

	enable(t, sqlstore, user)
	_, err = module.Create(t.Context(), user.OrgID, user.ID, totptest.Password)
	assert.True(t, hasCode(err, types.ErrCodeTOTPAlreadyEnabled))

	_, err = sqlstore.BunDB().NewDelete().Model(new(types.FactorPassword)).Where("user_id = ?", user.ID).Exec(t.Context())
	require.NoError(t, err)
	_, err = module.Create(t.Context(), user.OrgID, user.ID, "")
	assertError(t, err, types.ErrCodePasswordNotFound, "two-factor codes protect password logins, and this user has no password")
}

func TestConfirm(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	module := newTestModule(sqlstore)
	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())

	_, err := module.Confirm(t.Context(), user.ID, "000000")
	assert.True(t, hasCode(err, types.ErrCodeTOTPNotFound))

	setup, err := module.Create(t.Context(), user.OrgID, user.ID, totptest.Password)
	require.NoError(t, err)

	_, err = module.Confirm(t.Context(), user.ID, wrongCode(t, setup.Secret))
	assertError(t, err, types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")
	assert.True(t, errors.Ast(err, errors.TypeInvalidInput))

	code, _ := currentAndNextCode(t, setup.Secret)
	recoveryCodes, err := module.Confirm(t.Context(), user.ID, code)
	require.NoError(t, err)
	assert.Len(t, recoveryCodes, 10)

	assertError(t, module.Authenticate(t.Context(), user.ID, code), types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")

	_, err = module.Confirm(t.Context(), user.ID, code)
	assert.True(t, hasCode(err, types.ErrCodeTOTPAlreadyEnabled))
}

func TestRegenerateRecoveryCodes(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	module := newTestModule(sqlstore)
	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())
	secret, oldCodes := enable(t, sqlstore, user)
	code, _ := currentAndNextCode(t, secret)

	_, err := module.RegenerateRecoveryCodes(t.Context(), user.ID, "wrong", code)
	assert.True(t, hasCode(err, types.ErrCodeIncorrectPassword))
	_, err = module.RegenerateRecoveryCodes(t.Context(), user.ID, totptest.Password, wrongCode(t, secret))
	assertError(t, err, types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")
	assert.True(t, errors.Ast(err, errors.TypeInvalidInput))

	newCodes, err := module.RegenerateRecoveryCodes(t.Context(), user.ID, totptest.Password, code)
	require.NoError(t, err)
	assert.Len(t, newCodes, 10)

	assert.True(t, hasCode(module.Authenticate(t.Context(), user.ID, oldCodes[0]), types.ErrCodeTOTPInvalidCode))
	assert.NoError(t, module.Authenticate(t.Context(), user.ID, newCodes[0]))
}

func TestDisable(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	module := newTestModule(sqlstore)
	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())
	assert.True(t, hasCode(module.Disable(t.Context(), user.ID, totptest.Password, "000000"), types.ErrCodeTOTPNotFound))

	secret, _ := enable(t, sqlstore, user)
	code, _ := currentAndNextCode(t, secret)

	assert.True(t, hasCode(module.Disable(t.Context(), user.ID, "wrong", code), types.ErrCodeIncorrectPassword))
	assert.True(t, hasCode(module.Disable(t.Context(), user.ID, totptest.Password, wrongCode(t, secret)), types.ErrCodeTOTPInvalidCode))
	assert.True(t, hasCode(module.Authenticate(t.Context(), user.ID, ""), types.ErrCodeTOTPRequired))

	require.NoError(t, module.Disable(t.Context(), user.ID, totptest.Password, code))
	assert.NoError(t, module.Authenticate(t.Context(), user.ID, ""))
}

func TestDeleteForUser(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	module := newTestModule(sqlstore)
	orgID := valuer.GenerateUUID()
	actorID := valuer.GenerateUUID().StringValue()

	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", orgID)
	enable(t, sqlstore, user)
	root, err := types.NewRootUser("Root", valuer.MustNewEmail("root@example.com"), orgID)
	require.NoError(t, err)
	enable(t, sqlstore, totptest.CreateUser(t, sqlstore, root))

	assert.True(t, hasCode(module.DeleteForUser(t.Context(), valuer.GenerateUUID(), actorID, user.ID), types.ErrCodeUserNotFound))
	assert.True(t, errors.Ast(module.DeleteForUser(t.Context(), orgID, user.ID.StringValue(), user.ID), errors.TypeForbidden))
	assert.True(t, hasCode(module.DeleteForUser(t.Context(), orgID, actorID, root.ID), types.ErrCodeRootUserOperationUnsupported))
	assert.True(t, hasCode(module.Authenticate(t.Context(), user.ID, ""), types.ErrCodeTOTPRequired))

	require.NoError(t, module.DeleteForUser(t.Context(), orgID, actorID, user.ID))
	assert.NoError(t, module.Authenticate(t.Context(), user.ID, ""))
	assert.True(t, hasCode(module.DeleteForUser(t.Context(), orgID, actorID, user.ID), types.ErrCodeTOTPNotFound))
	assert.True(t, hasCode(module.Authenticate(t.Context(), root.ID, ""), types.ErrCodeTOTPRequired))
}
