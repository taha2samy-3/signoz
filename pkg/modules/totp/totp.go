package totp

import (
	"context"
	"net/http"

	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
)

type Module interface {
	// Checks the second factor of a login, after the password was correct. Does nothing for users who have not turned it on.
	Authenticate(ctx context.Context, userID valuer.UUID, code string) error

	Get(ctx context.Context, userID valuer.UUID) (*types.GettableFactorTOTP, error)

	// Creates a pending factor. It does not affect the login until it is confirmed.
	Create(ctx context.Context, orgID valuer.UUID, userID valuer.UUID, password string) (*types.GettableFactorTOTPSetup, error)

	// Turns the pending factor on and returns the recovery codes.
	Confirm(ctx context.Context, userID valuer.UUID, code string) ([]string, error)

	// Replaces all recovery codes.
	RegenerateRecoveryCodes(ctx context.Context, userID valuer.UUID, password string, code string) ([]string, error)

	Disable(ctx context.Context, userID valuer.UUID, password string, code string) error

	// Removes the factor of another user of the org, without a code. actorID is empty if a service account does it.
	DeleteForUser(ctx context.Context, orgID valuer.UUID, actorID string, userID valuer.UUID) error
}

type Handler interface {
	Get(http.ResponseWriter, *http.Request)
	Create(http.ResponseWriter, *http.Request)
	Confirm(http.ResponseWriter, *http.Request)
	RegenerateRecoveryCodes(http.ResponseWriter, *http.Request)
	Disable(http.ResponseWriter, *http.Request)
	DeleteForUser(http.ResponseWriter, *http.Request)
}
