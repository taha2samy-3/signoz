package oidccallbackauthn

import (
	"strings"
)

// claimSources are the claims of the ID token, followed by those of the userinfo
// endpoint when it is used. A claim is taken from the first source that has it.
type claimSources []map[string]any

func (sources claimSources) get(name string) any {
	for _, claims := range sources {
		if value := claims[name]; value != nil {
			return value
		}
	}

	return nil
}

// getString returns a claim that is a string, or a list with only one string: some
// providers send every multi-valued claim as a list. Anything else is ambiguous and
// treated as missing.
func (sources claimSources) getString(name string) string {
	if values := sources.getStrings(name); len(values) == 1 {
		return values[0]
	}

	return ""
}

// getStrings returns a claim that is a list of strings or one string. One string is one
// value, it is not split.
func (sources claimSources) getStrings(name string) []string {
	var values []string

	switch claim := sources.get(name).(type) {
	case string:
		if claim != "" {
			values = append(values, claim)
		}
	case []any:
		for _, item := range claim {
			if value, ok := item.(string); ok && value != "" {
				values = append(values, value)
			}
		}
	}

	return values
}

// isEmailVerified follows the first source that says whether email is verified. The
// email_verified claim is about the standard email claim next to it, so it says nothing
// about a different address in a claim chosen by the claim mapping.
func (sources claimSources) isEmailVerified(email string) bool {
	for _, claims := range sources {
		standardEmail, _ := claims["email"].(string)
		if !strings.EqualFold(standardEmail, email) {
			continue
		}

		switch verified := claims["email_verified"].(type) {
		case bool:
			return verified
		case string:
			// AWS Cognito sends a string.
			return strings.EqualFold(verified, "true")
		}
	}

	return false
}
