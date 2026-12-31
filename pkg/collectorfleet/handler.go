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

type Handler interface {
	ListClusters(http.ResponseWriter, *http.Request)
	CreateCluster(http.ResponseWriter, *http.Request)
	GetCluster(http.ResponseWriter, *http.Request)
	UpdateCluster(http.ResponseWriter, *http.Request)
	DeleteCluster(http.ResponseWriter, *http.Request)
	RotateClusterToken(http.ResponseWriter, *http.Request)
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
