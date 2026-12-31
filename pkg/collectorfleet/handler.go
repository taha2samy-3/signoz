package collectorfleet

import (
	"context"
	"net/http"
	"time"

	"github.com/SigNoz/signoz/pkg/http/binding"
	"github.com/SigNoz/signoz/pkg/http/render"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
)

type yamlVisibilityKey struct{}

// ContextWithCanViewYAML marks whether the caller may view rendered collector YAML.
// Viewers cannot see YAML; Editors and Admins can.
func ContextWithCanViewYAML(ctx context.Context, allowed bool) context.Context {
	return context.WithValue(ctx, yamlVisibilityKey{}, allowed)
}

func canViewYAML(ctx context.Context) bool {
	allowed, ok := ctx.Value(yamlVisibilityKey{}).(bool)
	return ok && allowed
}

type Handler interface {
	ListClusters(http.ResponseWriter, *http.Request)
	CreateCluster(http.ResponseWriter, *http.Request)
	GetCluster(http.ResponseWriter, *http.Request)
	UpdateCluster(http.ResponseWriter, *http.Request)
	DeleteCluster(http.ResponseWriter, *http.Request)
	RotateClusterToken(http.ResponseWriter, *http.Request)
	ApplyClusterConfig(http.ResponseWriter, *http.Request)
	ListClusterVersions(http.ResponseWriter, *http.Request)
	CreateOrRestoreClusterVersion(http.ResponseWriter, *http.Request)

	ListSources(http.ResponseWriter, *http.Request)
	GetSource(http.ResponseWriter, *http.Request)
	CreateSource(http.ResponseWriter, *http.Request)
	UpdateSource(http.ResponseWriter, *http.Request)
	DeleteSource(http.ResponseWriter, *http.Request)
	PreviewSource(http.ResponseWriter, *http.Request)
	GetSourceStatus(http.ResponseWriter, *http.Request)
	PreviewMetricsRules(http.ResponseWriter, *http.Request)
	PreviewTracesRules(http.ResponseWriter, *http.Request)

	ListSecrets(http.ResponseWriter, *http.Request)
	CreateSecret(http.ResponseWriter, *http.Request)
	ReplaceSecret(http.ResponseWriter, *http.Request)
	DeleteSecret(http.ResponseWriter, *http.Request)
	FetchClusterSecrets(http.ResponseWriter, *http.Request)
}

type handler struct {
	service Service
}

func NewHandler(service Service) Handler {
	return &handler{service: service}
}

func (h *handler) ListClusters(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	clusters, err := h.service.ListClusters(ctx, orgID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, clusters)
}

func (h *handler) CreateCluster(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.PostableCluster)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	created, err := h.service.CreateCluster(ctx, orgID, req)
	if err != nil {
		render.Error(rw, err)
		return
	}
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusCreated, created)
}

func (h *handler) GetCluster(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	cluster, err := h.service.GetCluster(ctx, orgID, clusterID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, cluster)
}

func (h *handler) UpdateCluster(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.UpdatableCluster)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	updated, err := h.service.UpdateCluster(ctx, orgID, clusterID, req)
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) DeleteCluster(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if err := h.service.DeleteCluster(ctx, orgID, clusterID); err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusNoContent, nil)
}

func (h *handler) RotateClusterToken(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	rotated, err := h.service.RotateClusterToken(ctx, orgID, clusterID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusOK, rotated)
}

func (h *handler) ApplyClusterConfig(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	ver, err := h.service.ApplyClusterConfig(ctx, orgID, claims.IdentityID(), clusterID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusCreated, ver)
}

func (h *handler) ListClusterVersions(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	versions, err := h.service.ListClusterVersions(ctx, orgID, clusterID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		for i := range versions {
			versions[i].YAML = ""
		}
	}
	render.Success(rw, http.StatusOK, versions)
}

func (h *handler) CreateOrRestoreClusterVersion(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.RestoreVersionRequest)
	if r.Body != nil && r.ContentLength != 0 {
		if err := binding.JSON.BindBody(r.Body, req); err != nil {
			render.Error(rw, err)
			return
		}
	}
	var ver *collectorfleettypes.GettableConfigVersion
	if req.Version > 0 {
		ver, err = h.service.RestoreClusterVersion(ctx, orgID, claims.IdentityID(), clusterID, req.Version)
	} else {
		ver, err = h.service.ApplyClusterConfig(ctx, orgID, claims.IdentityID(), clusterID)
	}
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusCreated, ver)
}

func (h *handler) ListSources(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	sources, err := h.service.ListSources(ctx, orgID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		for i := range sources {
			sources[i].YAML = ""
		}
	}
	render.Success(rw, http.StatusOK, sources)
}

func (h *handler) GetSource(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	src, err := h.service.GetSource(ctx, orgID, id)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		src.YAML = ""
	}
	render.Success(rw, http.StatusOK, src)
}

func (h *handler) CreateSource(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.PostableSource)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	created, err := h.service.CreateSource(ctx, orgID, req)
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusCreated, created)
}

func (h *handler) UpdateSource(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.UpdatableSource)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	updated, err := h.service.UpdateSource(ctx, orgID, id, req)
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) DeleteSource(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if err := h.service.DeleteSource(ctx, orgID, id); err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusNoContent, nil)
}

func (h *handler) PreviewSource(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.PreviewSourceRequest)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	preview := h.service.PreviewSource(ctx, orgID, req)
	render.Success(rw, http.StatusOK, preview)
}

func (h *handler) GetSourceStatus(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	status, err := h.service.GetSourceStatus(ctx, orgID, id, r.URL.Query().Get("window"), r.URL.Query().Get("cluster"))
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, status)
}

func (h *handler) PreviewMetricsRules(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.MetricPreviewRequest)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	resp, err := h.service.PreviewMetricsRules(ctx, orgID, req)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		resp.GeneratedYAML = ""
	}
	render.Success(rw, http.StatusOK, resp)
}

func (h *handler) PreviewTracesRules(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.TracePreviewRequest)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	resp, err := h.service.PreviewTracesRules(ctx, orgID, req)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		resp.GeneratedYAML = ""
	}
	render.Success(rw, http.StatusOK, resp)
}

func (h *handler) ListSecrets(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	secrets, err := h.service.ListSecrets(ctx, orgID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, secrets)
}

func (h *handler) CreateSecret(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.PostableSecret)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	created, err := h.service.CreateSecret(ctx, orgID, req)
	if err != nil {
		render.Error(rw, err)
		return
	}
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusCreated, created)
}

func (h *handler) ReplaceSecret(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.UpdatableSecret)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	updated, err := h.service.ReplaceSecret(ctx, orgID, id, req)
	if err != nil {
		render.Error(rw, err)
		return
	}
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) DeleteSecret(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if err := h.service.DeleteSecret(ctx, orgID, id); err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusNoContent, nil)
}

func (h *handler) FetchClusterSecrets(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	bundle, err := h.service.FetchClusterSecrets(ctx, r.Header.Get("Authorization"))
	if err != nil {
		render.Error(rw, err)
		return
	}
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusOK, bundle)
}

func orgIDFromContext(ctx context.Context) (valuer.UUID, error) {
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		return valuer.UUID{}, err
	}
	return valuer.NewUUID(claims.OrgID)
}

func orgAndClusterID(ctx context.Context, r *http.Request) (valuer.UUID, valuer.UUID, error) {
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		return valuer.UUID{}, valuer.UUID{}, err
	}
	clusterID, err := valuer.NewUUID(mux.Vars(r)["id"])
	if err != nil {
		return valuer.UUID{}, valuer.UUID{}, err
	}
	return orgID, clusterID, nil
}
