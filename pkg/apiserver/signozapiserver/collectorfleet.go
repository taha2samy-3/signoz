package signozapiserver

import (
	"net/http"

	"github.com/SigNoz/signoz/pkg/collectorfleet"
	"github.com/SigNoz/signoz/pkg/http/handler"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
)

func (provider *provider) withCollectorYAMLVisibility(next http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		allowYAML := false
		if claims, err := authtypes.ClaimsFromContext(ctx); err == nil {
			selectors := []coretypes.Selector{
				coretypes.TypeRole.MustSelector(authtypes.SigNozAdminRoleName),
				coretypes.TypeRole.MustSelector(authtypes.SigNozEditorRoleName),
			}
			if err := provider.authzService.CheckWithTupleCreation(
				ctx,
				claims,
				valuer.MustNewUUID(claims.OrgID),
				authtypes.Relation{Verb: coretypes.VerbAssignee},
				coretypes.NewResourceRole(),
				selectors,
				selectors,
			); err == nil {
				allowYAML = true
			}
		}
		next(rw, req.WithContext(collectorfleet.ContextWithCanViewYAML(ctx, allowYAML)))
	}
}

func (provider *provider) addCollectorFleetRoutes(router *mux.Router) error {
	if provider.collectorFleetHandler == nil {
		return nil
	}

	if err := router.Handle("/api/v1/collectors/clusters", handler.New(
		provider.authzMiddleware.ViewAccess(provider.collectorFleetHandler.ListClusters),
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
		provider.authzMiddleware.ViewAccess(provider.collectorFleetHandler.GetCluster),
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

	if err := router.Handle("/api/v1/collectors/clusters/{id}/apply", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ApplyClusterConfig),
		handler.OpenAPIDef{
			ID:                  "ApplyCollectorClusterConfig",
			Tags:                []string{"collectors"},
			Summary:             "Apply cluster collector configuration",
			Description:         "Builds a merged collector YAML for the cluster's enabled sources, saves a new version, and pushes it over OpAMP.",
			Response:            new(collectorfleettypes.GettableConfigVersion),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/versions", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.ListClusterVersions)),
		handler.OpenAPIDef{
			ID:                  "ListCollectorClusterVersions",
			Tags:                []string{"collectors"},
			Summary:             "List cluster config versions",
			Description:         "Returns configuration version history for the cluster. YAML is omitted for viewers.",
			Response:            new([]collectorfleettypes.GettableConfigVersion),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/versions", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreateOrRestoreClusterVersion),
		handler.OpenAPIDef{
			ID:                  "CreateOrRestoreCollectorClusterVersion",
			Tags:                []string{"collectors"},
			Summary:             "Apply new config version or restore an earlier one",
			Description:         "When version > 0, copies that version's YAML into a new version and pushes it; otherwise builds and applies the current enabled sources.",
			Request:             new(collectorfleettypes.RestoreVersionRequest),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableConfigVersion),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.ListSources)),
		handler.OpenAPIDef{
			ID:                  "ListCollectorSources",
			Tags:                []string{"collectors"},
			Summary:             "List collector sources",
			Description:         "Returns configured scrape sources and their generated YAML.",
			Response:            new([]collectorfleettypes.GettableSource),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreateSource),
		handler.OpenAPIDef{
			ID:                  "CreateCollectorSource",
			Tags:                []string{"collectors"},
			Summary:             "Create collector source",
			Description:         "Creates a Prometheus scrape source linked to clusters.",
			Request:             new(collectorfleettypes.PostableSource),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableSource),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources/preview", handler.New(
		provider.authzMiddleware.EditAccess(provider.collectorFleetHandler.PreviewSource),
		handler.OpenAPIDef{
			ID:                  "PreviewCollectorSource",
			Tags:                []string{"collectors"},
			Summary:             "Preview collector source YAML",
			Description:         "Validates a source and returns generated collector YAML without saving.",
			Request:             new(collectorfleettypes.PreviewSourceRequest),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.PreviewSourceResponse),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources/{id}", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.GetSource)),
		handler.OpenAPIDef{
			ID:                  "GetCollectorSource",
			Tags:                []string{"collectors"},
			Summary:             "Get collector source",
			Description:         "Returns one scrape source by id.",
			Response:            new(collectorfleettypes.GettableSource),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.UpdateSource),
		handler.OpenAPIDef{
			ID:                  "UpdateCollectorSource",
			Tags:                []string{"collectors"},
			Summary:             "Update collector source",
			Description:         "Updates a scrape source and its assigned clusters.",
			Request:             new(collectorfleettypes.UpdatableSource),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableSource),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPut).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.DeleteSource),
		handler.OpenAPIDef{
			ID:                "DeleteCollectorSource",
			Tags:              []string{"collectors"},
			Summary:           "Delete collector source",
			Description:       "Deletes a scrape source and its cluster links.",
			SuccessStatusCode: http.StatusNoContent,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources/{id}/status", handler.New(
		provider.authzMiddleware.ViewAccess(provider.collectorFleetHandler.GetSourceStatus),
		handler.OpenAPIDef{
			ID:                  "GetCollectorSourceStatus",
			Tags:                []string{"collectors"},
			Summary:             "Check collector source scrape status and values",
			Description:         "Queries up, scrape_duration_seconds, scrape_samples_scraped, and sample metric values for the source job.",
			Response:            new(collectorfleettypes.SourceStatusResponse),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/preview/metrics", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.PreviewMetricsRules)),
		handler.OpenAPIDef{
			ID:                  "PreviewCollectorMetricRules",
			Tags:                []string{"collectors"},
			Summary:             "Preview metric processing rules against sample series",
			Description:         "Read-only simulation of drop/keep/label rules against live or provided metric samples. YAML is omitted for viewers.",
			Request:             new(collectorfleettypes.MetricPreviewRequest),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.MetricPreviewResponse),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/preview/traces", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.PreviewTracesRules)),
		handler.OpenAPIDef{
			ID:                  "PreviewCollectorTraceRules",
			Tags:                []string{"collectors"},
			Summary:             "Preview trace processing rules against sample spans",
			Description:         "Read-only simulation of span filter, attribute, redaction, and tail sampling rules against live or provided spans. YAML is omitted for viewers.",
			Request:             new(collectorfleettypes.TracePreviewRequest),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.TracePreviewResponse),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/secrets", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ListSecrets),
		handler.OpenAPIDef{
			ID:                  "ListCollectorSecrets",
			Tags:                []string{"collectors"},
			Summary:             "List collector secrets",
			Description:         "Returns secret names, kinds, file paths, and referencing sources. Values are never returned.",
			Response:            new([]collectorfleettypes.GettableSecret),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/secrets", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreateSecret),
		handler.OpenAPIDef{
			ID:                  "CreateCollectorSecret",
			Tags:                []string{"collectors"},
			Summary:             "Create collector secret",
			Description:         "Stores an encrypted UI secret or a Kubernetes Secret file reference. Values are never returned.",
			Request:             new(collectorfleettypes.PostableSecret),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableSecret),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/secrets/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ReplaceSecret),
		handler.OpenAPIDef{
			ID:                  "ReplaceCollectorSecret",
			Tags:                []string{"collectors"},
			Summary:             "Replace collector secret value",
			Description:         "Replaces the encrypted value of a UI secret without returning it.",
			Request:             new(collectorfleettypes.UpdatableSecret),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableSecret),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPut).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/secrets/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.DeleteSecret),
		handler.OpenAPIDef{
			ID:                "DeleteCollectorSecret",
			Tags:              []string{"collectors"},
			Summary:           "Delete collector secret",
			Description:       "Deletes a secret that is not referenced by any source.",
			SuccessStatusCode: http.StatusNoContent,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	return nil
}
