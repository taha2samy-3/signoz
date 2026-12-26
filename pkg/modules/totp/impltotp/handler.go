package impltotp

import (
	"context"
	"net/http"
	"time"

	"github.com/SigNoz/signoz/pkg/http/binding"
	"github.com/SigNoz/signoz/pkg/http/render"
	"github.com/SigNoz/signoz/pkg/modules/totp"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
)

type handler struct {
	module totp.Module
}

func NewHandler(module totp.Module) totp.Handler {
	return &handler{module: module}
}

func (handler *handler) Get(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	_, userID, err := orgIDAndUserIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}

	factor, err := handler.module.Get(ctx, userID)
	if err != nil {
		render.Error(rw, err)
		return
	}

	render.Success(rw, http.StatusOK, factor)
}

func (handler *handler) Create(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, userID, err := orgIDAndUserIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}

	req := new(types.PostableFactorTOTP)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}

	setup, err := handler.module.Create(ctx, orgID, userID, req.Password)
	if err != nil {
		render.Error(rw, err)
		return
	}

	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusCreated, setup)
}

func (handler *handler) Confirm(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	_, userID, err := orgIDAndUserIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}

	req := new(types.PostableFactorTOTPConfirmation)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}

	codes, err := handler.module.Confirm(ctx, userID, req.Code)
	if err != nil {
		render.Error(rw, err)
		return
	}

	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusOK, &types.GettableFactorTOTPRecoveryCodes{RecoveryCodes: codes})
}

func (handler *handler) RegenerateRecoveryCodes(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	_, userID, err := orgIDAndUserIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}

	req := new(types.PostableFactorTOTPVerification)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}

	codes, err := handler.module.RegenerateRecoveryCodes(ctx, userID, req.Password, req.Code)
	if err != nil {
		render.Error(rw, err)
		return
	}

	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusOK, &types.GettableFactorTOTPRecoveryCodes{RecoveryCodes: codes})
}

func (handler *handler) Disable(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	_, userID, err := orgIDAndUserIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}

	req := new(types.PostableFactorTOTPVerification)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}

	if err := handler.module.Disable(ctx, userID, req.Password, req.Code); err != nil {
		render.Error(rw, err)
		return
	}

	render.Success(rw, http.StatusNoContent, nil)
}

func (handler *handler) DeleteForUser(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}

	userID, err := valuer.NewUUID(mux.Vars(r)["id"])
	if err != nil {
		render.Error(rw, err)
		return
	}

	if err := handler.module.DeleteForUser(ctx, valuer.MustNewUUID(claims.OrgID), claims.UserID, userID); err != nil {
		render.Error(rw, err)
		return
	}

	render.Success(rw, http.StatusNoContent, nil)
}

func orgIDAndUserIDFromContext(ctx context.Context) (valuer.UUID, valuer.UUID, error) {
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		return valuer.UUID{}, valuer.UUID{}, err
	}

	// Empty for service accounts.
	userID, err := valuer.NewUUID(claims.UserID)
	if err != nil {
		return valuer.UUID{}, valuer.UUID{}, err
	}

	return valuer.MustNewUUID(claims.OrgID), userID, nil
}
