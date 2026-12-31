package signozapiserver

import (
	"net/http"

	"github.com/SigNoz/signoz/pkg/http/handler"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/gorilla/mux"
)

func (provider *provider) addCollectorFleetRoutes(router *mux.Router) error {
	if provider.collectorFleetHandler == nil {
		return nil
	}

	if err := router.Handle("/api/v1/collectors/clusters", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ListClusters),
		handler.OpenAPIDef{
			ID:                  "ListCollectorClusters",
			Tags:                []string{"collectors"},
			Summary:             "List collector clusters",
			Description:         "Returns collector clusters and their live state for the organization.",
			Response:            new([]collectorfleettypes.GettableCluster),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreateCluster),
		handler.OpenAPIDef{
			ID:                  "CreateCollectorCluster",
			Tags:                []string{"collectors"},
			Summary:             "Create collector cluster",
			Description:         "Creates a collector cluster and returns its OpAMP bearer token once.",
			Request:             new(collectorfleettypes.PostableCluster),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableClusterWithToken),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.GetCluster),
		handler.OpenAPIDef{
			ID:                  "GetCollectorCluster",
			Tags:                []string{"collectors"},
			Summary:             "Get collector cluster",
			Description:         "Returns one collector cluster and its collector instances.",
			Response:            new(collectorfleettypes.GettableCluster),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.UpdateCluster),
		handler.OpenAPIDef{
			ID:                  "UpdateCollectorCluster",
			Tags:                []string{"collectors"},
			Summary:             "Update collector cluster",
			Description:         "Updates a collector cluster's name and data endpoint.",
			Request:             new(collectorfleettypes.UpdatableCluster),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableCluster),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPut).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.DeleteCluster),
		handler.OpenAPIDef{
			ID:                "DeleteCollectorCluster",
			Tags:              []string{"collectors"},
			Summary:           "Delete collector cluster",
			Description:       "Deletes a collector cluster and disconnects its active collectors.",
			SuccessStatusCode: http.StatusNoContent,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/token", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.RotateClusterToken),
		handler.OpenAPIDef{
			ID:                  "RotateCollectorClusterToken",
			Tags:                []string{"collectors"},
			Summary:             "Rotate collector cluster token",
			Description:         "Replaces the cluster's OpAMP token, disconnects active collectors, and returns the new token once.",
			Response:            new(collectorfleettypes.GettableClusterWithToken),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	return nil
}
