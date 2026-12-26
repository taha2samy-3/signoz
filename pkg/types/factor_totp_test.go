package types

import (
	"strings"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The SHA1 vectors of RFC 6238, appendix B, cut to six digits.
func TestFactorTOTPMatchStep_RFC6238(t *testing.T) {
	factor := &FactorTOTP{Secret: "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"}

	testCases := []struct {
		name string
		unix int64
		code string
	}{
		{name: "Unix59", unix: 59, code: "287082"},
		{name: "Unix1111111109", unix: 1111111109, code: "081804"},
		{name: "Unix1234567890", unix: 1234567890, code: "005924"},
		{name: "Unix20000000000", unix: 20000000000, code: "353130"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			step, ok := factor.MatchStep(testCase.code, time.Unix(testCase.unix, 0))
			assert.True(t, ok)
			assert.Equal(t, testCase.unix/30, step)
		})
	}
}

func TestFactorTOTPMatchStep(t *testing.T) {
	now := time.Unix(1_800_000_015, 0)
	factor, _, err := NewFactorTOTP(valuer.GenerateUUID(), valuer.MustNewEmail("jane@example.com"))
	require.NoError(t, err)

	testCases := []struct {
		name       string
		codeAt     time.Time
		pass       bool
		stepOffset int64
	}{
		{name: "Current", codeAt: now, pass: true},
		{name: "OneStepOld", codeAt: now.Add(-30 * time.Second), pass: true, stepOffset: -1},
		{name: "OneStepAhead", codeAt: now.Add(30 * time.Second), pass: true, stepOffset: 1},
		{name: "TwoStepsOld", codeAt: now.Add(-60 * time.Second), pass: false},
		{name: "TwoStepsAhead", codeAt: now.Add(60 * time.Second), pass: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			code, err := totp.GenerateCode(factor.Secret, testCase.codeAt)
			require.NoError(t, err)

			step, ok := factor.MatchStep(code, now)
			assert.Equal(t, testCase.pass, ok)
			if testCase.pass {
				assert.Equal(t, now.Unix()/30+testCase.stepOffset, step)
			}
		})
	}

	for _, code := range []string{"", "12345", "1234567", "abcdef"} {
		_, ok := factor.MatchStep(code, now)
		assert.False(t, ok, "code %q", code)
	}
}

func TestNewFactorTOTP(t *testing.T) {
	factor, setup, err := NewFactorTOTP(valuer.GenerateUUID(), valuer.MustNewEmail("jane+ops@example.com"))
	require.NoError(t, err)
	assert.False(t, factor.Confirmed)
	assert.Equal(t, factor.Secret, setup.Secret)
	assert.Len(t, setup.Secret, 32)

	key, err := otp.NewKeyFromURL(setup.URI)
	require.NoError(t, err)
	assert.Equal(t, "totp", key.Type())
	assert.Equal(t, "SigNoz", key.Issuer())
	assert.Equal(t, "jane+ops@example.com", key.AccountName())
	assert.Equal(t, setup.Secret, key.Secret())
	assert.Equal(t, uint64(30), key.Period())
	assert.Equal(t, otp.DigitsSix, key.Digits())
	assert.Equal(t, otp.AlgorithmSHA1, key.Algorithm())

	other, _, err := NewFactorTOTP(factor.UserID, valuer.MustNewEmail("jane@example.com"))
	require.NoError(t, err)
	assert.NotEqual(t, factor.Secret, other.Secret)
}

func TestTOTPRecoveryCodes(t *testing.T) {
	codes, recoveryCodes := NewFactorTOTPRecoveryCodes(valuer.GenerateUUID())
	require.Len(t, codes, 10)
	require.Len(t, recoveryCodes, 10)

	unique := make(map[string]struct{})
	for index, code := range codes {
		assert.Regexp(t, `^[A-Z2-7]{4}(-[A-Z2-7]{4}){3}$`, code)
		unique[code] = struct{}{}

		normalizedCode := NormalizeTOTPCode(" " + strings.ToLower(code) + " ")
		assert.True(t, IsTOTPRecoveryCode(normalizedCode))
		assert.Equal(t, recoveryCodes[index], MatchTOTPRecoveryCode(recoveryCodes, normalizedCode))
		assert.NotContains(t, recoveryCodes[index].CodeHash, normalizedCode)
	}
	assert.Len(t, unique, 10)

	assert.Nil(t, MatchTOTPRecoveryCode(recoveryCodes, "AAAABBBBCCCCDDDD"))
	assert.Nil(t, MatchTOTPRecoveryCode(nil, NormalizeTOTPCode(codes[0])))
}

func TestNormalizeTOTPCode(t *testing.T) {
	assert.Equal(t, "123456", NormalizeTOTPCode(" 123 456\n"))
	assert.Equal(t, "", NormalizeTOTPCode(" - "))
	assert.False(t, IsTOTPRecoveryCode("123456"))
}
