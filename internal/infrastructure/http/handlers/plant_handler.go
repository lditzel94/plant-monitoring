package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/lditzel94/plant-monitoring/internal/application/plant"
	plantDomain "github.com/lditzel94/plant-monitoring/internal/domain/plant"
	httpinfra "github.com/lditzel94/plant-monitoring/internal/infrastructure/http"
	"github.com/lditzel94/plant-monitoring/internal/infrastructure/observability"
)

// PlantHandler handles plant-related HTTP requests
type PlantHandler struct {
	service *plant.Service
	logger  *observability.Logger
}

// NewPlantHandler creates a new plant handler
func NewPlantHandler(service *plant.Service, logger *observability.Logger) *PlantHandler {
	return &PlantHandler{
		service: service,
		logger:  logger,
	}
}

// RegisterRoutes registers plant routes
func (h *PlantHandler) RegisterRoutes(r chi.Router) {
	r.Route("/plants", func(r chi.Router) {
		r.Get("/", h.listPlants)
		r.Post("/", h.createPlant)
		r.Get("/{id}", h.getPlant)
		r.Put("/{id}/status", h.updatePlantStatus)
		r.Delete("/{id}", h.deletePlant)
	})
}

// listPlants handles GET /api/v1/plants
func (h *PlantHandler) listPlants(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters for filtering
	filter := plantDomain.ListFilter{
		Limit:  50,
		Offset: 0,
	}

	plants, err := h.service.ListPlants(ctx, filter)
	if err != nil {
		h.logger.Error("failed to list plants", observability.Error(err))
		httpinfra.RespondError(w, http.StatusInternalServerError, "failed to list plants")
		return
	}

	httpinfra.RespondJSON(w, http.StatusOK, plants)
}

// createPlant handles POST /api/v1/plants
func (h *PlantHandler) createPlant(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req plant.CreatePlantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpinfra.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	p, err := h.service.CreatePlant(ctx, &req)
	if err != nil {
		h.logger.Error("failed to create plant", observability.Error(err))
		httpinfra.RespondError(w, http.StatusInternalServerError, "failed to create plant")
		return
	}

	httpinfra.RespondJSON(w, http.StatusCreated, p)
}

// getPlant handles GET /api/v1/plants/{id}
func (h *PlantHandler) getPlant(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")

	p, err := h.service.GetPlant(ctx, id)
	if err != nil {
		h.logger.Error("failed to get plant", observability.Error(err))
		httpinfra.RespondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if p == nil {
		httpinfra.RespondError(w, http.StatusNotFound, "plant not found")
		return
	}

	httpinfra.RespondJSON(w, http.StatusOK, p)
}

// updatePlantStatus handles PUT /api/v1/plants/{id}/status
func (h *PlantHandler) updatePlantStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")

	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpinfra.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updateReq := &plant.UpdatePlantStatusRequest{
		PlantID: id,
		Status:  plantDomain.Status(req.Status),
	}

	if err := h.service.UpdatePlantStatus(ctx, updateReq); err != nil {
		h.logger.Error("failed to update plant status", observability.Error(err))
		httpinfra.RespondError(w, http.StatusInternalServerError, "failed to update plant status")
		return
	}

	httpinfra.RespondJSON(w, http.StatusOK, map[string]string{"message": "status updated"})
}

// deletePlant handles DELETE /api/v1/plants/{id}
func (h *PlantHandler) deletePlant(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")

	if err := h.service.DeletePlant(ctx, id); err != nil {
		h.logger.Error("failed to delete plant", observability.Error(err))
		httpinfra.RespondError(w, http.StatusInternalServerError, "failed to delete plant")
		return
	}

	httpinfra.RespondJSON(w, http.StatusNoContent, nil)
}

