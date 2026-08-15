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

type RoomHandler struct {
	roomService *service.RoomService
}

func NewRoomHandler(roomService *service.RoomService) *RoomHandler {
	return &RoomHandler{
		roomService: roomService,
	}
}

type CreateRoomRequest struct {
	BuildingID string  `json:"building_id"`
	RoomNumber string  `json:"room_number"`
	BasePrice  float64 `json:"base_price"`
	Status     string  `json:"status"`
}

type UpdateRoomRequest struct {
	RoomNumber string  `json:"room_number"`
	BasePrice  float64 `json:"base_price"`
	Status     string  `json:"status"`
}

type UpdateRoomStatusRequest struct {
	Status string `json:"status"`
}

// Create xử lý POST /api/v1/rooms
func (h *RoomHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.BuildingID = strings.TrimSpace(req.BuildingID)
	req.RoomNumber = strings.TrimSpace(req.RoomNumber)

	if req.BuildingID == "" {
		utils.WriteError(w, http.StatusBadRequest, "building_id is required")
		return
	}
	if req.RoomNumber == "" {
		utils.WriteError(w, http.StatusBadRequest, "room_number is required")
		return
	}
	if req.BasePrice < 0 {
		utils.WriteError(w, http.StatusBadRequest, "base_price must be greater than or equal to 0")
		return
	}

	result, err := h.roomService.CreateRoom(r.Context(), tenantID, service.CreateRoomInput{
		BuildingID: req.BuildingID,
		RoomNumber: req.RoomNumber,
		BasePrice:  req.BasePrice,
		Status:     req.Status,
	})
	if err != nil {
		if strings.Contains(err.Error(), "building not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		if strings.Contains(err.Error(), "already exists") {
			utils.WriteError(w, http.StatusConflict, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusCreated, result)
}

// List xử lý GET /api/v1/rooms (hỗ trợ filter ?building_id=...)
func (h *RoomHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	buildingID := r.URL.Query().Get("building_id")

	var result []service.RoomResponse
	var err error

	if buildingID != "" {
		result, err = h.roomService.ListRoomsByBuilding(r.Context(), tenantID, buildingID)
	} else {
		result, err = h.roomService.ListRoomsByTenant(r.Context(), tenantID)
	}

	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// GetByID xử lý GET /api/v1/rooms/{id}
func (h *RoomHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	roomID := chi.URLParam(r, "id")
	if roomID == "" {
		utils.WriteError(w, http.StatusBadRequest, "room id is required")
		return
	}

	result, err := h.roomService.GetRoomByID(r.Context(), tenantID, roomID)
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

// Update xử lý PUT /api/v1/rooms/{id}
func (h *RoomHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	roomID := chi.URLParam(r, "id")
	if roomID == "" {
		utils.WriteError(w, http.StatusBadRequest, "room id is required")
		return
	}

	var req UpdateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.RoomNumber = strings.TrimSpace(req.RoomNumber)
	if req.RoomNumber == "" {
		utils.WriteError(w, http.StatusBadRequest, "room_number is required")
		return
	}
	if req.BasePrice < 0 {
		utils.WriteError(w, http.StatusBadRequest, "base_price must be >= 0")
		return
	}

	result, err := h.roomService.UpdateRoom(r.Context(), tenantID, roomID, service.UpdateRoomInput{
		RoomNumber: req.RoomNumber,
		BasePrice:  req.BasePrice,
		Status:     req.Status,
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

// UpdateStatus xử lý PATCH /api/v1/rooms/{id}/status
func (h *RoomHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	roomID := chi.URLParam(r, "id")
	if roomID == "" {
		utils.WriteError(w, http.StatusBadRequest, "room id is required")
		return
	}

	var req UpdateRoomStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.Status = strings.TrimSpace(req.Status)
	if req.Status == "" {
		utils.WriteError(w, http.StatusBadRequest, "status is required")
		return
	}

	result, err := h.roomService.UpdateRoomStatus(r.Context(), tenantID, roomID, req.Status)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// Delete xử lý DELETE /api/v1/rooms/{id}
func (h *RoomHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	roomID := chi.URLParam(r, "id")
	if roomID == "" {
		utils.WriteError(w, http.StatusBadRequest, "room id is required")
		return
	}

	err := h.roomService.DeleteRoom(r.Context(), tenantID, roomID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Room deleted successfully"})
}
