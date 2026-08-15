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

type MeterReadingHandler struct {
	meterReadingService *service.MeterReadingService
}

func NewMeterReadingHandler(meterReadingService *service.MeterReadingService) *MeterReadingHandler {
	return &MeterReadingHandler{
		meterReadingService: meterReadingService,
	}
}

type CreateMeterReadingRequest struct {
	RoomID              string  `json:"room_id"`
	ReadingMonth        int32   `json:"reading_month"`
	ReadingYear         int32   `json:"reading_year"`
	ElectricOld         int32   `json:"electric_old"`
	ElectricNew         int32   `json:"electric_new"`
	ElectricPricePerKwh float64 `json:"electric_price_per_kwh"`
	WaterOld            int32   `json:"water_old"`
	WaterNew            int32   `json:"water_new"`
	WaterPricePerM3     float64 `json:"water_price_per_m3"`
}

// Create xử lý POST /api/v1/meter-readings
func (h *MeterReadingHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateMeterReadingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.RoomID = strings.TrimSpace(req.RoomID)
	if req.RoomID == "" {
		utils.WriteError(w, http.StatusBadRequest, "room_id is required")
		return
	}

	result, err := h.meterReadingService.CreateMeterReading(r.Context(), tenantID, service.CreateMeterReadingInput{
		RoomID:              req.RoomID,
		ReadingMonth:        req.ReadingMonth,
		ReadingYear:         req.ReadingYear,
		ElectricOld:         req.ElectricOld,
		ElectricNew:         req.ElectricNew,
		ElectricPricePerKwh: req.ElectricPricePerKwh,
		WaterOld:            req.WaterOld,
		WaterNew:            req.WaterNew,
		WaterPricePerM3:     req.WaterPricePerM3,
	})
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			utils.WriteError(w, http.StatusConflict, err.Error())
			return
		}
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		if strings.Contains(err.Error(), "must be") || strings.Contains(err.Error(), "invalid") {
			utils.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusCreated, result)
}

// Latest xử lý GET /api/v1/meter-readings/latest?room_id=...
func (h *MeterReadingHandler) Latest(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	roomID := r.URL.Query().Get("room_id")
	if roomID == "" {
		utils.WriteError(w, http.StatusBadRequest, "room_id query parameter is required")
		return
	}

	result, err := h.meterReadingService.GetLatestReadingByRoom(r.Context(), tenantID, roomID)
	if err != nil {
		if strings.Contains(err.Error(), "no previous") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// List xử lý GET /api/v1/meter-readings (hỗ trợ ?room_id=...)
func (h *MeterReadingHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	roomID := r.URL.Query().Get("room_id")

	result, err := h.meterReadingService.ListMeterReadings(r.Context(), tenantID, roomID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// GetByID xử lý GET /api/v1/meter-readings/{id}
func (h *MeterReadingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	readingID := chi.URLParam(r, "id")
	if readingID == "" {
		utils.WriteError(w, http.StatusBadRequest, "reading id is required")
		return
	}

	result, err := h.meterReadingService.GetMeterReadingByID(r.Context(), tenantID, readingID)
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

// Delete xử lý DELETE /api/v1/meter-readings/{id}
func (h *MeterReadingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	readingID := chi.URLParam(r, "id")
	if readingID == "" {
		utils.WriteError(w, http.StatusBadRequest, "reading id is required")
		return
	}

	err := h.meterReadingService.DeleteMeterReading(r.Context(), tenantID, readingID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Meter reading deleted successfully"})
}
