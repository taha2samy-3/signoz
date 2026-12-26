package impltotp

import (
	"context"
	"database/sql"
	"time"

	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
)

type store struct {
	sqlstore sqlstore.SQLStore
}

func NewStore(sqlstore sqlstore.SQLStore) types.FactorTOTPStore {
	return &store{sqlstore: sqlstore}
}

func (store *store) GetByUserID(ctx context.Context, userID valuer.UUID) (*types.FactorTOTP, error) {
	factor := new(types.FactorTOTP)

	err := store.
		sqlstore.
		BunDBCtx(ctx).
		NewSelect().
		Model(factor).
		Where("user_id = ?", userID).
		Scan(ctx)
	if err != nil {
		return nil, store.sqlstore.WrapNotFoundErrf(err, types.ErrCodeTOTPNotFound, "two-factor codes are not turned on for user %s", userID)
	}

	return factor, nil
}

func (store *store) Create(ctx context.Context, factor *types.FactorTOTP) error {
	ctx = sqlstore.NewContextWithSensitiveQuery(ctx)

	return store.RunInTx(ctx, func(ctx context.Context) error {
		_, err := store.
			sqlstore.
			BunDBCtx(ctx).
			NewDelete().
			Model(new(types.FactorTOTP)).
			Where("user_id = ?", factor.UserID).
			Where("confirmed = ?", false).
			Exec(ctx)
		if err != nil {
			return err
		}

		_, err = store.
			sqlstore.
			BunDBCtx(ctx).
			NewInsert().
			Model(factor).
			Exec(ctx)
		if err != nil {
			return store.sqlstore.WrapAlreadyExistsErrf(err, types.ErrCodeTOTPAlreadyEnabled, "two-factor codes are already turned on")
		}

		return nil
	})
}

func (store *store) Confirm(ctx context.Context, id valuer.UUID, step int64) (bool, error) {
	return isAffected(store.
		sqlstore.
		BunDBCtx(ctx).
		NewUpdate().
		Model(new(types.FactorTOTP)).
		Set("confirmed = ?", true).
		Set("last_used_step = ?", step).
		Set("attempts = 0").
		Set("updated_at = ?", time.Now()).
		Where("id = ?", id).
		Where("confirmed = ?", false).
		Exec(ctx))
}

func (store *store) ReserveAttempt(ctx context.Context, id valuer.UUID, now time.Time) (bool, error) {
	forgottenBefore := now.Add(-types.TOTPLockout)

	return isAffected(store.
		sqlstore.
		BunDBCtx(ctx).
		NewUpdate().
		Model(new(types.FactorTOTP)).
		Set("attempts = CASE WHEN last_attempt_at <= ? THEN 1 ELSE attempts + 1 END", forgottenBefore).
		Set("last_attempt_at = ?", now).
		Where("id = ?", id).
		Where("attempts < ? OR last_attempt_at <= ?", types.TOTPMaxAttempts, forgottenBefore).
		Exec(ctx))
}

func (store *store) ConsumeStep(ctx context.Context, id valuer.UUID, step int64) (bool, error) {
	return isAffected(store.
		sqlstore.
		BunDBCtx(ctx).
		NewUpdate().
		Model(new(types.FactorTOTP)).
		Set("last_used_step = ?", step).
		Set("attempts = 0").
		Where("id = ?", id).
		Where("last_used_step < ?", step).
		Exec(ctx))
}

func (store *store) ListRecoveryCodes(ctx context.Context, id valuer.UUID) ([]*types.FactorTOTPRecoveryCode, error) {
	recoveryCodes := make([]*types.FactorTOTPRecoveryCode, 0)

	err := store.
		sqlstore.
		BunDBCtx(ctx).
		NewSelect().
		Model(&recoveryCodes).
		Where("factor_totp_id = ?", id).
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	return recoveryCodes, nil
}

func (store *store) ReplaceRecoveryCodes(ctx context.Context, id valuer.UUID, recoveryCodes []*types.FactorTOTPRecoveryCode) error {
	ctx = sqlstore.NewContextWithSensitiveQuery(ctx)

	return store.RunInTx(ctx, func(ctx context.Context) error {
		if err := store.deleteRecoveryCodes(ctx, id); err != nil {
			return err
		}

		_, err := store.
			sqlstore.
			BunDBCtx(ctx).
			NewInsert().
			Model(&recoveryCodes).
			Exec(ctx)
		return err
	})
}

func (store *store) ConsumeRecoveryCode(ctx context.Context, id valuer.UUID, recoveryCodeID valuer.UUID) (bool, error) {
	consumed := false

	err := store.RunInTx(ctx, func(ctx context.Context) error {
		var err error
		consumed, err = isAffected(store.
			sqlstore.
			BunDBCtx(ctx).
			NewDelete().
			Model(new(types.FactorTOTPRecoveryCode)).
			Where("factor_totp_id = ?", id).
			Where("id = ?", recoveryCodeID).
			Exec(ctx))
		if err != nil || !consumed {
			return err
		}

		_, err = store.
			sqlstore.
			BunDBCtx(ctx).
			NewUpdate().
			Model(new(types.FactorTOTP)).
			Set("attempts = 0").
			Where("id = ?", id).
			Exec(ctx)
		return err
	})
	if err != nil {
		return false, err
	}

	return consumed, nil
}

func (store *store) DeleteByUserID(ctx context.Context, userID valuer.UUID) error {
	return store.RunInTx(ctx, func(ctx context.Context) error {
		factor, err := store.GetByUserID(ctx, userID)
		if err != nil {
			return err
		}

		if err := store.deleteRecoveryCodes(ctx, factor.ID); err != nil {
			return err
		}

		_, err = store.
			sqlstore.
			BunDBCtx(ctx).
			NewDelete().
			Model(new(types.FactorTOTP)).
			Where("id = ?", factor.ID).
			Exec(ctx)
		return err
	})
}

func (store *store) RunInTx(ctx context.Context, cb func(ctx context.Context) error) error {
	return store.sqlstore.RunInTxCtx(ctx, nil, func(ctx context.Context) error {
		return cb(ctx)
	})
}

func (store *store) deleteRecoveryCodes(ctx context.Context, id valuer.UUID) error {
	_, err := store.
		sqlstore.
		BunDBCtx(ctx).
		NewDelete().
		Model(new(types.FactorTOTPRecoveryCode)).
		Where("factor_totp_id = ?", id).
		Exec(ctx)
	return err
}

func isAffected(result sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}
