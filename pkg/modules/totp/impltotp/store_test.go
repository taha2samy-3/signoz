package impltotp

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/modules/totp/totptest"
	"github.com/SigNoz/signoz/pkg/modules/user/impluser"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newFactor(t *testing.T, sqlstore sqlstore.SQLStore) *types.FactorTOTP {
	t.Helper()

	user := totptest.CreateActiveUser(t, sqlstore, "jane@example.com", valuer.GenerateUUID())
	factor, _, err := types.NewFactorTOTP(user.ID, user.Email)
	require.NoError(t, err)
	require.NoError(t, NewStore(sqlstore).Create(t.Context(), factor))

	return factor
}

func hasCode(err error, code errors.Code) bool {
	return err != nil && errors.Asc(err, code)
}

// countInParallel runs the function in 20 goroutines and returns how often it returned true.
func countInParallel(t *testing.T, fn func() (bool, error)) int {
	t.Helper()

	var count atomic.Int64
	var group sync.WaitGroup
	for range 20 {
		group.Go(func() {
			ok, err := fn()
			assert.NoError(t, err)
			if ok {
				count.Add(1)
			}
		})
	}
	group.Wait()

	return int(count.Load())
}

func TestStoreCreate(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	store := NewStore(sqlstore)
	first := newFactor(t, sqlstore)

	second, _, err := types.NewFactorTOTP(first.UserID, valuer.MustNewEmail("jane@example.com"))
	require.NoError(t, err)
	require.NoError(t, store.Create(t.Context(), second))

	stored, err := store.GetByUserID(t.Context(), first.UserID)
	require.NoError(t, err)
	assert.Equal(t, second.ID, stored.ID)
	assert.Equal(t, second.Secret, stored.Secret)
	assert.False(t, stored.Confirmed)

	confirmed, err := store.Confirm(t.Context(), first.ID, 1)
	require.NoError(t, err)
	assert.False(t, confirmed, "a replaced factor must not be confirmed")

	confirmed, err = store.Confirm(t.Context(), second.ID, 1)
	require.NoError(t, err)
	assert.True(t, confirmed)

	third, _, err := types.NewFactorTOTP(first.UserID, valuer.MustNewEmail("jane@example.com"))
	require.NoError(t, err)
	err = store.Create(t.Context(), third)
	assert.True(t, hasCode(err, types.ErrCodeTOTPAlreadyEnabled))
	assert.True(t, errors.Ast(err, errors.TypeAlreadyExists))
}

func TestStoreConsumeStep(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	store := NewStore(sqlstore)
	factor := newFactor(t, sqlstore)

	assert.Equal(t, 1, countInParallel(t, func() (bool, error) { return store.ConsumeStep(t.Context(), factor.ID, 100) }))

	consumed, err := store.ConsumeStep(t.Context(), factor.ID, 99)
	require.NoError(t, err)
	assert.False(t, consumed)

	consumed, err = store.ConsumeStep(t.Context(), factor.ID, 101)
	require.NoError(t, err)
	assert.True(t, consumed)
}

func TestStoreReserveAttempt(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	store := NewStore(sqlstore)
	factor := newFactor(t, sqlstore)
	now := time.Now()

	reserve := func(now time.Time) func() (bool, error) {
		return func() (bool, error) { return store.ReserveAttempt(t.Context(), factor.ID, now) }
	}

	assert.Equal(t, types.TOTPMaxAttempts, countInParallel(t, reserve(now)))
	assert.Equal(t, 0, countInParallel(t, reserve(now.Add(types.TOTPLockout-time.Second))))
	assert.Equal(t, types.TOTPMaxAttempts, countInParallel(t, reserve(now.Add(types.TOTPLockout))))

	consumed, err := store.ConsumeStep(t.Context(), factor.ID, 100)
	require.NoError(t, err)
	require.True(t, consumed)
	assert.Equal(t, types.TOTPMaxAttempts, countInParallel(t, reserve(now.Add(types.TOTPLockout))))
}

func TestStoreRecoveryCodes(t *testing.T) {
	sqlstore := totptest.NewSQLStore(t)
	store := NewStore(sqlstore)
	factor := newFactor(t, sqlstore)

	_, first := types.NewFactorTOTPRecoveryCodes(factor.ID)
	require.NoError(t, store.ReplaceRecoveryCodes(t.Context(), factor.ID, first))
	_, second := types.NewFactorTOTPRecoveryCodes(factor.ID)
	require.NoError(t, store.ReplaceRecoveryCodes(t.Context(), factor.ID, second))

	consumed, err := store.ConsumeRecoveryCode(t.Context(), factor.ID, first[0].ID)
	require.NoError(t, err)
	assert.False(t, consumed, "a replaced recovery code must not work")

	assert.Equal(t, 1, countInParallel(t, func() (bool, error) {
		return store.ConsumeRecoveryCode(t.Context(), factor.ID, second[0].ID)
	}))

	recoveryCodes, err := store.ListRecoveryCodes(t.Context(), factor.ID)
	require.NoError(t, err)
	assert.Len(t, recoveryCodes, len(second)-1)
}

func TestStoreDelete(t *testing.T) {
	testCases := []struct {
		name   string
		delete func(t *testing.T, sqlstore sqlstore.SQLStore, factor *types.FactorTOTP) error
	}{
		{
			name: "Factor",
			delete: func(t *testing.T, sqlstore sqlstore.SQLStore, factor *types.FactorTOTP) error {
				return NewStore(sqlstore).DeleteByUserID(t.Context(), factor.UserID)
			},
		},
		{
			name: "User",
			delete: func(t *testing.T, sqlstore sqlstore.SQLStore, factor *types.FactorTOTP) error {
				userStore := impluser.NewStore(sqlstore, factorytest.NewSettings())
				user, err := userStore.GetUser(t.Context(), factor.UserID)
				require.NoError(t, err)
				return userStore.SoftDeleteUser(t.Context(), user.OrgID.StringValue(), user.ID.StringValue())
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			sqlstore := totptest.NewSQLStore(t)
			store := NewStore(sqlstore)
			factor := newFactor(t, sqlstore)
			_, recoveryCodes := types.NewFactorTOTPRecoveryCodes(factor.ID)
			require.NoError(t, store.ReplaceRecoveryCodes(t.Context(), factor.ID, recoveryCodes))

			require.NoError(t, testCase.delete(t, sqlstore, factor))

			_, err := store.GetByUserID(t.Context(), factor.UserID)
			assert.True(t, hasCode(err, types.ErrCodeTOTPNotFound))
			remaining, err := store.ListRecoveryCodes(t.Context(), factor.ID)
			require.NoError(t, err)
			assert.Empty(t, remaining)
		})
	}
}
