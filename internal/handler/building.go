package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/middleware"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/service"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/utils"
	"github.com/go-chi/chi/v5"
)

type BuildingHandler struct {
	buildingService *service.BuildingService
}

func NewBuildingHandler(buildingService *service.BuildingService) *BuildingHandler {
	return &BuildingHandler{
		buildingService: buildingService,
	}
}

type CreateBuildingRequest struct {
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type UpdateBuildingRequest struct {
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Create xử lý POST /api/v1/buildings
func (h *BuildingHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateBuildingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		utils.WriteError(w, http.StatusBadRequest, "name is required")
		return
	}

	result, err := h.buildingService.CreateBuilding(r.Context(), tenantID, service.CreateBuildingInput{
		Name:      req.Name,
		Address:   req.Address,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	})
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusCreated, result)
}

// List xử lý GET /api/v1/buildings
func (h *BuildingHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	result, err := h.buildingService.ListBuildings(r.Context(), tenantID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// GetByID xử lý GET /api/v1/buildings/{id}
func (h *BuildingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	buildingID := chi.URLParam(r, "id")
	if buildingID == "" {
		utils.WriteError(w, http.StatusBadRequest, "building id is required")
		return
	}

	result, err := h.buildingService.GetBuildingByID(r.Context(), tenantID, buildingID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// Update xử lý PUT /api/v1/buildings/{id}
func (h *BuildingHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	buildingID := chi.URLParam(r, "id")
	if buildingID == "" {
		utils.WriteError(w, http.StatusBadRequest, "building id is required")
		return
	}

	var req UpdateBuildingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		utils.WriteError(w, http.StatusBadRequest, "name is required")
		return
	}

	result, err := h.buildingService.UpdateBuilding(r.Context(), tenantID, buildingID, service.UpdateBuildingInput{
		Name:      req.Name,
		Address:   req.Address,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	})
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// Delete xử lý DELETE /api/v1/buildings/{id}
func (h *BuildingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	buildingID := chi.URLParam(r, "id")
	if buildingID == "" {
		utils.WriteError(w, http.StatusBadRequest, "building id is required")
		return
	}

	err := h.buildingService.DeleteBuilding(r.Context(), tenantID, buildingID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Building deleted successfully"})
}
