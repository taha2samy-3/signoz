package signozapiserver

import (
	"net/http"

	"github.com/SigNoz/signoz/pkg/http/handler"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/gorilla/mux"
)

func (provider *provider) addTOTPRoutes(router *mux.Router) error {
	if err := router.Handle("/api/v2/users/me/factor_totp", handler.New(provider.authzMiddleware.OpenAccess(provider.totpHandler.Get), handler.OpenAPIDef{
		ID:                  "GetMyFactorTOTP",
		Tags:                []string{"users"},
		Summary:             "Get my two-factor state",
		Description:         "This endpoint returns whether the user I belong to has turned on two-factor codes",
		Request:             nil,
		RequestContentType:  "",
		Response:            new(types.GettableFactorTOTP),
		ResponseContentType: "application/json",
		SuccessStatusCode:   http.StatusOK,
		ErrorStatusCodes:    []int{},
		Deprecated:          false,
		SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
	}, handler.WithResourceDefs(handler.BasicResourceDef{
		Resource: coretypes.ResourceMetaResourceFactorPassword,
		Verb:     coretypes.VerbRead,
		Category: coretypes.ActionCategoryAccessControl,
		Selector: coretypes.WildcardSelector,
	}))).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v2/users/me/factor_totp", handler.New(provider.authzMiddleware.OpenAccess(provider.totpHandler.Create), handler.OpenAPIDef{
		ID:                  "CreateMyFactorTOTP",
		Tags:                []string{"users"},
		Summary:             "Set up two-factor codes",
		Description:         "This endpoint creates a secret for an authenticator app. It has no effect on the login until it is confirmed with a code. Calling it again replaces the secret.",
		Request:             new(types.PostableFactorTOTP),
		RequestContentType:  "application/json",
		Response:            new(types.GettableFactorTOTPSetup),
		ResponseContentType: "application/json",
		SuccessStatusCode:   http.StatusCreated,
		ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict},
		Deprecated:          false,
		SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
	}, handler.WithResourceDefs(handler.BasicResourceDef{
		Resource: coretypes.ResourceMetaResourceFactorPassword,
		Verb:     coretypes.VerbCreate,
		Category: coretypes.ActionCategoryAccessControl,
		Selector: coretypes.WildcardSelector,
	}))).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v2/users/me/factor_totp/confirm", handler.New(provider.authzMiddleware.OpenAccess(provider.totpHandler.Confirm), handler.OpenAPIDef{
		ID:                  "ConfirmMyFactorTOTP",
		Tags:                []string{"users"},
		Summary:             "Turn on two-factor codes",
		Description:         "This endpoint turns two-factor codes on with a code from the authenticator app, and returns the recovery codes. They are not shown again.",
		Request:             new(types.PostableFactorTOTPConfirmation),
		RequestContentType:  "application/json",
		Response:            new(types.GettableFactorTOTPRecoveryCodes),
		ResponseContentType: "application/json",
		SuccessStatusCode:   http.StatusOK,
		ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusTooManyRequests},
		Deprecated:          false,
		SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
	}, handler.WithResourceDefs(handler.BasicResourceDef{
		Resource: coretypes.ResourceMetaResourceFactorPassword,
		Verb:     coretypes.VerbUpdate,
		Category: coretypes.ActionCategoryAccessControl,
		Selector: coretypes.WildcardSelector,
	}))).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v2/users/me/factor_totp/recovery_codes", handler.New(provider.authzMiddleware.OpenAccess(provider.totpHandler.RegenerateRecoveryCodes), handler.OpenAPIDef{
		ID:                  "RegenerateMyFactorTOTPRecoveryCodes",
		Tags:                []string{"users"},
		Summary:             "Replace my recovery codes",
		Description:         "This endpoint replaces all recovery codes and returns the new ones. They are not shown again.",
		Request:             new(types.PostableFactorTOTPVerification),
		RequestContentType:  "application/json",
		Response:            new(types.GettableFactorTOTPRecoveryCodes),
		ResponseContentType: "application/json",
		SuccessStatusCode:   http.StatusOK,
		ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusTooManyRequests},
		Deprecated:          false,
		SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
	}, handler.WithResourceDefs(handler.BasicResourceDef{
		Resource: coretypes.ResourceMetaResourceFactorPassword,
		Verb:     coretypes.VerbUpdate,
		Category: coretypes.ActionCategoryAccessControl,
		Selector: coretypes.WildcardSelector,
	}))).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v2/users/me/factor_totp/disable", handler.New(provider.authzMiddleware.OpenAccess(provider.totpHandler.Disable), handler.OpenAPIDef{
		ID:                  "DisableMyFactorTOTP",
		Tags:                []string{"users"},
		Summary:             "Turn off two-factor codes",
		Description:         "This endpoint turns two-factor codes off and deletes the secret and the recovery codes",
		Request:             new(types.PostableFactorTOTPVerification),
		RequestContentType:  "application/json",
		Response:            nil,
		ResponseContentType: "",
		SuccessStatusCode:   http.StatusNoContent,
		ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusTooManyRequests},
		Deprecated:          false,
		SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
	}, handler.WithResourceDefs(handler.BasicResourceDef{
		Resource: coretypes.ResourceMetaResourceFactorPassword,
		Verb:     coretypes.VerbDelete,
		Category: coretypes.ActionCategoryAccessControl,
		Selector: coretypes.WildcardSelector,
	}))).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	// Needs the same permissions as CreateResetPasswordToken.
	if err := router.Handle("/api/v2/users/{id}/factor_totp", handler.New(
		provider.authzMiddleware.CheckResources(provider.totpHandler.DeleteForUser, authtypes.SigNozAdminRoleName),
		handler.OpenAPIDef{
			ID:                  "DeleteUserFactorTOTP",
			Tags:                []string{"users"},
			Summary:             "Remove two-factor codes of a user",
			Description:         "This endpoint removes the two-factor codes of another user who has lost access to them. The user can then log in with the password only.",
			Request:             nil,
			RequestContentType:  "",
			Response:            nil,
			ResponseContentType: "",
			SuccessStatusCode:   http.StatusNoContent,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound},
			Deprecated:          false,
			SecuritySchemes: newScopedSecuritySchemes([]string{
				coretypes.ResourceMetaResourceFactorPassword.Scope(coretypes.VerbCreate),
				coretypes.ResourceUser.Scope(coretypes.VerbAttach),
			}),
		},
		handler.WithResourceDefs(
			handler.BasicResourceDef{
				Resource: coretypes.ResourceMetaResourceFactorPassword,
				Verb:     coretypes.VerbCreate,
				Category: coretypes.ActionCategoryAccessControl,
				Selector: coretypes.WildcardSelector,
			},
			handler.BasicResourceDef{
				Resource: coretypes.ResourceUser,
				Verb:     coretypes.VerbAttach,
				Category: coretypes.ActionCategoryAccessControl,
				ID:       coretypes.PathParam("id"),
				Selector: coretypes.IDSelector,
			},
		),
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	return nil
}
