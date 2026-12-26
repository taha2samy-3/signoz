package impltotp

import (
	"context"
	"log/slog"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/modules/totp"
	"github.com/SigNoz/signoz/pkg/modules/user"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
)

type module struct {
	settings   factory.ScopedProviderSettings
	store      types.FactorTOTPStore
	userGetter user.Getter
}

func NewModule(providerSettings factory.ProviderSettings, store types.FactorTOTPStore, userGetter user.Getter) totp.Module {
	return &module{
		settings:   factory.NewScopedProviderSettings(providerSettings, "github.com/SigNoz/signoz/pkg/modules/totp/impltotp"),
		store:      store,
		userGetter: userGetter,
	}
}

func (module *module) Authenticate(ctx context.Context, userID valuer.UUID, code string) error {
	factor, err := module.getConfirmed(ctx, userID)
	if err != nil {
		if errors.Asc(err, types.ErrCodeTOTPNotFound) {
			return nil
		}

		return err
	}

	normalizedCode := types.NormalizeTOTPCode(code)
	if normalizedCode == "" {
		return errors.New(errors.TypeUnauthenticated, types.ErrCodeTOTPRequired, "a two-factor code is required")
	}

	if err := module.consumeCode(ctx, factor, normalizedCode); err != nil {
		if errors.Asc(err, types.ErrCodeTOTPInvalidCode) {
			return errors.New(errors.TypeUnauthenticated, types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")
		}

		return err
	}

	return nil
}

func (module *module) Get(ctx context.Context, userID valuer.UUID) (*types.GettableFactorTOTP, error) {
	factor, err := module.getConfirmed(ctx, userID)
	if err != nil {
		if errors.Asc(err, types.ErrCodeTOTPNotFound) {
			return new(types.GettableFactorTOTP), nil
		}

		return nil, err
	}

	recoveryCodes, err := module.store.ListRecoveryCodes(ctx, factor.ID)
	if err != nil {
		return nil, err
	}

	return &types.GettableFactorTOTP{Enabled: true, RecoveryCodesRemaining: len(recoveryCodes)}, nil
}

func (module *module) Create(ctx context.Context, orgID valuer.UUID, userID valuer.UUID, password string) (*types.GettableFactorTOTPSetup, error) {
	user, err := module.userGetter.GetUserByOrgIDAndID(ctx, orgID, userID)
	if err != nil {
		return nil, err
	}

	if err := module.checkPassword(ctx, userID, password); err != nil {
		return nil, err
	}

	factor, setup, err := types.NewFactorTOTP(userID, user.Email)
	if err != nil {
		return nil, err
	}

	if err := module.store.Create(ctx, factor); err != nil {
		return nil, err
	}

	return setup, nil
}

func (module *module) Confirm(ctx context.Context, userID valuer.UUID, code string) ([]string, error) {
	factor, err := module.store.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if factor.Confirmed {
		return nil, errors.New(errors.TypeAlreadyExists, types.ErrCodeTOTPAlreadyEnabled, "two-factor codes are already turned on")
	}

	if err := module.reserveAttempt(ctx, factor); err != nil {
		return nil, err
	}

	step, ok := factor.MatchStep(types.NormalizeTOTPCode(code), time.Now())
	if !ok {
		return nil, newInvalidCodeError()
	}

	codes, recoveryCodes := types.NewFactorTOTPRecoveryCodes(factor.ID)
	if err := module.store.RunInTx(ctx, func(ctx context.Context) error {
		confirmed, err := module.store.Confirm(ctx, factor.ID, step)
		if err != nil {
			return err
		}

		if !confirmed {
			return errors.New(errors.TypeAlreadyExists, types.ErrCodeTOTPAlreadyEnabled, "two-factor codes were turned on or set up again by another request")
		}

		return module.store.ReplaceRecoveryCodes(ctx, factor.ID, recoveryCodes)
	}); err != nil {
		return nil, err
	}

	return codes, nil
}

func (module *module) RegenerateRecoveryCodes(ctx context.Context, userID valuer.UUID, password string, code string) ([]string, error) {
	factor, err := module.verify(ctx, userID, password, code)
	if err != nil {
		return nil, err
	}

	codes, recoveryCodes := types.NewFactorTOTPRecoveryCodes(factor.ID)
	if err := module.store.ReplaceRecoveryCodes(ctx, factor.ID, recoveryCodes); err != nil {
		return nil, err
	}

	return codes, nil
}

func (module *module) Disable(ctx context.Context, userID valuer.UUID, password string, code string) error {
	if _, err := module.verify(ctx, userID, password, code); err != nil {
		return err
	}

	return module.store.DeleteByUserID(ctx, userID)
}

func (module *module) DeleteForUser(ctx context.Context, orgID valuer.UUID, actorID string, userID valuer.UUID) error {
	if actorID == userID.StringValue() {
		return errors.New(errors.TypeForbidden, errors.CodeForbidden, "turn off your own two-factor codes in your account settings")
	}

	user, err := module.userGetter.GetUserByOrgIDAndID(ctx, orgID, userID)
	if err != nil {
		return err
	}

	if err := user.ErrIfRoot(); err != nil {
		return errors.WithAdditionalf(err, "cannot remove two-factor codes of the root user")
	}

	if err := user.ErrIfDeleted(); err != nil {
		return errors.WithAdditionalf(err, "cannot remove two-factor codes of a deleted user")
	}

	return module.store.DeleteByUserID(ctx, userID)
}

func (module *module) getConfirmed(ctx context.Context, userID valuer.UUID) (*types.FactorTOTP, error) {
	factor, err := module.store.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !factor.Confirmed {
		return nil, errors.New(errors.TypeNotFound, types.ErrCodeTOTPNotFound, "two-factor codes are not turned on")
	}

	return factor, nil
}

func (module *module) checkPassword(ctx context.Context, userID valuer.UUID, password string) error {
	factorPassword, err := module.userGetter.GetFactorPasswordByUserID(ctx, userID)
	if err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			return errors.New(errors.TypeInvalidInput, types.ErrCodePasswordNotFound, "two-factor codes protect password logins, and this user has no password")
		}

		return err
	}

	if !factorPassword.Equals(password) {
		return errors.New(errors.TypeInvalidInput, types.ErrCodeIncorrectPassword, "password is incorrect")
	}

	return nil
}

func (module *module) verify(ctx context.Context, userID valuer.UUID, password string, code string) (*types.FactorTOTP, error) {
	if err := module.checkPassword(ctx, userID, password); err != nil {
		return nil, err
	}

	factor, err := module.getConfirmed(ctx, userID)
	if err != nil {
		return nil, err
	}

	if err := module.consumeCode(ctx, factor, types.NormalizeTOTPCode(code)); err != nil {
		return nil, err
	}

	return factor, nil
}

func (module *module) consumeCode(ctx context.Context, factor *types.FactorTOTP, normalizedCode string) error {
	// The attempt is counted before the code is checked, so that parallel requests cannot check more codes than allowed.
	if err := module.reserveAttempt(ctx, factor); err != nil {
		return err
	}

	consumed := false
	if types.IsTOTPRecoveryCode(normalizedCode) {
		recoveryCodes, err := module.store.ListRecoveryCodes(ctx, factor.ID)
		if err != nil {
			return err
		}

		if recoveryCode := types.MatchTOTPRecoveryCode(recoveryCodes, normalizedCode); recoveryCode != nil {
			consumed, err = module.store.ConsumeRecoveryCode(ctx, factor.ID, recoveryCode.ID)
			if err != nil {
				return err
			}
		}
	} else if step, ok := factor.MatchStep(normalizedCode, time.Now()); ok {
		var err error
		consumed, err = module.store.ConsumeStep(ctx, factor.ID, step)
		if err != nil {
			return err
		}
	}

	if !consumed {
		return newInvalidCodeError()
	}

	return nil
}

func (module *module) reserveAttempt(ctx context.Context, factor *types.FactorTOTP) error {
	now := time.Now()

	reserved, err := module.store.ReserveAttempt(ctx, factor.ID, now)
	if err != nil || reserved {
		return err
	}

	module.settings.Logger().WarnContext(ctx, "too many wrong two-factor codes", slog.String("user_id", factor.UserID.StringValue()))

	// Read again, because parallel requests may have moved the last attempt.
	factor, err = module.store.GetByUserID(ctx, factor.UserID)
	if err != nil {
		return err
	}

	return errors.
		New(errors.TypeTooManyRequests, types.ErrCodeTOTPTooManyAttempts, "too many wrong two-factor codes, try again later").
		WithRetryAfter(factor.LockoutRemaining(now))
}

func newInvalidCodeError() error {
	return errors.New(errors.TypeInvalidInput, types.ErrCodeTOTPInvalidCode, "the two-factor code is wrong or was already used")
}
