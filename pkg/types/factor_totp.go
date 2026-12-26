package types

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"
	"github.com/pquerna/otp/totp"
	"github.com/uptrace/bun"
)

const (
	// Wrong codes that are allowed before codes are refused for TOTPLockout.
	TOTPMaxAttempts int           = 5
	TOTPLockout     time.Duration = 15 * time.Minute

	totpIssuer string = "SigNoz"
	totpPeriod int64  = 30
	// Steps before and after the current one that are accepted.
	totpSkew int64 = 1

	totpRecoveryCodeCount int = 10
	// Base32 characters, so 80 random bits.
	totpRecoveryCodeLength int = 16
	totpRecoveryCodeGroup  int = 4
)

var (
	ErrCodeTOTPRequired        = errors.MustNewCode("totp_required")
	ErrCodeTOTPInvalidCode     = errors.MustNewCode("totp_invalid_code")
	ErrCodeTOTPTooManyAttempts = errors.MustNewCode("totp_too_many_attempts")
	ErrCodeTOTPAlreadyEnabled  = errors.MustNewCode("totp_already_enabled")
	ErrCodeTOTPNotFound        = errors.MustNewCode("totp_not_found")
)

type FactorTOTP struct {
	bun.BaseModel `bun:"table:factor_totp" json:"-"`

	Identifiable
	UserID valuer.UUID `bun:"user_id,type:text,notnull,unique" json:"userId"`
	Secret string      `bun:"secret,type:text,notnull" json:"-"`
	// A factor that is not confirmed yet never affects the login.
	Confirmed bool `bun:"confirmed,type:boolean,notnull" json:"confirmed"`
	// Codes of this step and of earlier ones are refused.
	LastUsedStep int64 `bun:"last_used_step,type:bigint,notnull" json:"-"`
	// Codes checked since the last correct one. Reset by a correct code, or TOTPLockout after LastAttemptAt.
	Attempts      int       `bun:"attempts,type:integer,notnull" json:"-"`
	LastAttemptAt time.Time `bun:"last_attempt_at,type:timestamptz,notnull" json:"-"`
	TimeAuditable
}

type FactorTOTPRecoveryCode struct {
	bun.BaseModel `bun:"table:factor_totp_recovery_code" json:"-"`

	Identifiable
	FactorTOTPID valuer.UUID `bun:"factor_totp_id,type:text,notnull" json:"factorTotpId"`
	CodeHash     string      `bun:"code_hash,type:text,notnull" json:"-"`
	TimeAuditable
}

type GettableFactorTOTP struct {
	Enabled                bool `json:"enabled" required:"true"`
	RecoveryCodesRemaining int  `json:"recoveryCodesRemaining" required:"true"`
}

type PostableFactorTOTP struct {
	Password string `json:"password" required:"true"`
}

type GettableFactorTOTPSetup struct {
	Secret string `json:"secret" required:"true"`
	URI    string `json:"uri" required:"true" description:"The otpauth:// URI for the QR code."`
}

type PostableFactorTOTPConfirmation struct {
	Code string `json:"code" required:"true"`
}

type PostableFactorTOTPVerification struct {
	Password string `json:"password" required:"true"`
	Code     string `json:"code" required:"true" description:"A code from the authenticator app, or a recovery code."`
}

type GettableFactorTOTPRecoveryCodes struct {
	RecoveryCodes []string `json:"recoveryCodes" required:"true" nullable:"false"`
}

type FactorTOTPStore interface {
	GetByUserID(ctx context.Context, userID valuer.UUID) (*FactorTOTP, error)

	// Replaces a pending factor of the user. Fails if the user has a confirmed one.
	Create(ctx context.Context, factor *FactorTOTP) error

	// Returns false if the factor does not exist any more or is already confirmed.
	Confirm(ctx context.Context, id valuer.UUID, step int64) (bool, error)

	// Counts one attempt. Returns false if codes are refused at the moment.
	ReserveAttempt(ctx context.Context, id valuer.UUID, now time.Time) (bool, error)

	// Resets the attempts. Returns false if a code of this step or of a later one was already used.
	ConsumeStep(ctx context.Context, id valuer.UUID, step int64) (bool, error)

	ListRecoveryCodes(ctx context.Context, id valuer.UUID) ([]*FactorTOTPRecoveryCode, error)

	ReplaceRecoveryCodes(ctx context.Context, id valuer.UUID, recoveryCodes []*FactorTOTPRecoveryCode) error

	// Resets the attempts. Returns false if the recovery code was already used.
	ConsumeRecoveryCode(ctx context.Context, id valuer.UUID, recoveryCodeID valuer.UUID) (bool, error)

	DeleteByUserID(ctx context.Context, userID valuer.UUID) error

	RunInTx(ctx context.Context, cb func(ctx context.Context) error) error
}

func NewFactorTOTP(userID valuer.UUID, email valuer.Email) (*FactorTOTP, *GettableFactorTOTPSetup, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      totpIssuer,
		AccountName: email.StringValue(),
		Period:      uint(totpPeriod),
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return nil, nil, err
	}

	now := time.Now()
	factor := &FactorTOTP{
		Identifiable:  Identifiable{ID: valuer.GenerateUUID()},
		UserID:        userID,
		Secret:        key.Secret(),
		LastAttemptAt: now,
		TimeAuditable: TimeAuditable{CreatedAt: now, UpdatedAt: now},
	}

	return factor, &GettableFactorTOTPSetup{Secret: key.Secret(), URI: key.URL()}, nil
}

// NewFactorTOTPRecoveryCodes returns the codes to show to the user once, and their hashes to store.
func NewFactorTOTPRecoveryCodes(factorTOTPID valuer.UUID) ([]string, []*FactorTOTPRecoveryCode) {
	now := time.Now()
	codes := make([]string, totpRecoveryCodeCount)
	recoveryCodes := make([]*FactorTOTPRecoveryCode, totpRecoveryCodeCount)

	for index := range codes {
		code := rand.Text()[:totpRecoveryCodeLength]

		groups := make([]string, 0, totpRecoveryCodeLength/totpRecoveryCodeGroup)
		for start := 0; start < totpRecoveryCodeLength; start += totpRecoveryCodeGroup {
			groups = append(groups, code[start:start+totpRecoveryCodeGroup])
		}

		codes[index] = strings.Join(groups, "-")
		recoveryCodes[index] = &FactorTOTPRecoveryCode{
			Identifiable:  Identifiable{ID: valuer.GenerateUUID()},
			FactorTOTPID:  factorTOTPID,
			CodeHash:      hashRecoveryCode(code),
			TimeAuditable: TimeAuditable{CreatedAt: now, UpdatedAt: now},
		}
	}

	return codes, recoveryCodes
}

// NormalizeTOTPCode removes the spaces and hyphens that apps and people put between the characters.
func NormalizeTOTPCode(code string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(code)))
}

func IsTOTPRecoveryCode(normalizedCode string) bool {
	return len(normalizedCode) == totpRecoveryCodeLength
}

// MatchStep returns the time step that the code belongs to. It does not tell if the code was used before.
func (factor *FactorTOTP) MatchStep(normalizedCode string, now time.Time) (int64, bool) {
	current := now.Unix() / totpPeriod
	for step := current - totpSkew; step <= current+totpSkew; step++ {
		// Compares in constant time.
		valid, err := hotp.ValidateCustom(normalizedCode, uint64(step), factor.Secret, hotp.ValidateOpts{Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
		if err == nil && valid {
			return step, true
		}
	}

	return 0, false
}

func (factor *FactorTOTP) LockoutRemaining(now time.Time) time.Duration {
	return max(factor.LastAttemptAt.Add(TOTPLockout).Sub(now), time.Second)
}

// MatchTOTPRecoveryCode returns nil if no recovery code matches.
func MatchTOTPRecoveryCode(recoveryCodes []*FactorTOTPRecoveryCode, normalizedCode string) *FactorTOTPRecoveryCode {
	codeHash := []byte(hashRecoveryCode(normalizedCode))

	var match *FactorTOTPRecoveryCode
	for _, recoveryCode := range recoveryCodes {
		if subtle.ConstantTimeCompare([]byte(recoveryCode.CodeHash), codeHash) == 1 {
			match = recoveryCode
		}
	}

	return match
}

// The codes are random with 80 bits, so a hash without salt or stretching is enough.
func hashRecoveryCode(normalizedCode string) string {
	hash := sha256.Sum256([]byte(normalizedCode))
	return hex.EncodeToString(hash[:])
}
