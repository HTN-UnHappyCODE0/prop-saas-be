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

type ContractHandler struct {
	contractService *service.ContractService
}

func NewContractHandler(contractService *service.ContractService) *ContractHandler {
	return &ContractHandler{
		contractService: contractService,
	}
}

type CreateContractRequest struct {
	RoomID        string  `json:"room_id"`
	RenterName    string  `json:"renter_name"`
	RenterPhone   string  `json:"renter_phone"`
	RenterIDCard  string  `json:"renter_id_card"`
	RenterZalo    string  `json:"renter_zalo"`
	DepositAmount float64 `json:"deposit_amount"`
	StartDate     string  `json:"start_date"`
	EndDate       string  `json:"end_date"`
	Status        string  `json:"status"`
}

type UpdateContractRequest struct {
	RenterName    string  `json:"renter_name"`
	RenterPhone   string  `json:"renter_phone"`
	RenterIDCard  string  `json:"renter_id_card"`
	RenterZalo    string  `json:"renter_zalo"`
	DepositAmount float64 `json:"deposit_amount"`
	StartDate     string  `json:"start_date"`
	EndDate       string  `json:"end_date"`
	Status        string  `json:"status"`
}

// Create xử lý POST /api/v1/contracts
func (h *ContractHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateContractRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.RoomID = strings.TrimSpace(req.RoomID)
	req.RenterName = strings.TrimSpace(req.RenterName)
	req.RenterPhone = strings.TrimSpace(req.RenterPhone)
	req.StartDate = strings.TrimSpace(req.StartDate)
	req.EndDate = strings.TrimSpace(req.EndDate)

	if req.RoomID == "" {
		utils.WriteError(w, http.StatusBadRequest, "room_id is required")
		return
	}
	if req.RenterName == "" {
		utils.WriteError(w, http.StatusBadRequest, "renter_name is required")
		return
	}
	if req.RenterPhone == "" {
		utils.WriteError(w, http.StatusBadRequest, "renter_phone is required")
		return
	}
	if req.StartDate == "" {
		utils.WriteError(w, http.StatusBadRequest, "start_date is required (format: YYYY-MM-DD)")
		return
	}
	if req.DepositAmount < 0 {
		utils.WriteError(w, http.StatusBadRequest, "deposit_amount must be greater than or equal to 0")
		return
	}

	result, err := h.contractService.CreateContract(r.Context(), tenantID, service.CreateContractInput{
		RoomID:        req.RoomID,
		RenterName:    req.RenterName,
		RenterPhone:   req.RenterPhone,
		RenterIDCard:  req.RenterIDCard,
		RenterZalo:    req.RenterZalo,
		DepositAmount: req.DepositAmount,
		StartDate:     req.StartDate,
		EndDate:       req.EndDate,
		Status:        req.Status,
	})
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		if strings.Contains(err.Error(), "not vacant") {
			utils.WriteError(w, http.StatusConflict, err.Error())
			return
		}
		if strings.Contains(err.Error(), "invalid") {
			utils.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusCreated, result)
}

// List xử lý GET /api/v1/contracts (hỗ trợ ?room_id=...)
func (h *ContractHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	roomID := r.URL.Query().Get("room_id")

	result, err := h.contractService.ListContracts(r.Context(), tenantID, roomID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// GetByID xử lý GET /api/v1/contracts/{id}
func (h *ContractHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	contractID := chi.URLParam(r, "id")
	if contractID == "" {
		utils.WriteError(w, http.StatusBadRequest, "contract id is required")
		return
	}

	result, err := h.contractService.GetContractByID(r.Context(), tenantID, contractID)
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

// Update xử lý PUT /api/v1/contracts/{id}
func (h *ContractHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	contractID := chi.URLParam(r, "id")
	if contractID == "" {
		utils.WriteError(w, http.StatusBadRequest, "contract id is required")
		return
	}

	var req UpdateContractRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.RenterName = strings.TrimSpace(req.RenterName)
	req.RenterPhone = strings.TrimSpace(req.RenterPhone)
	req.StartDate = strings.TrimSpace(req.StartDate)
	req.EndDate = strings.TrimSpace(req.EndDate)

	if req.RenterName == "" {
		utils.WriteError(w, http.StatusBadRequest, "renter_name is required")
		return
	}
	if req.RenterPhone == "" {
		utils.WriteError(w, http.StatusBadRequest, "renter_phone is required")
		return
	}
	if req.StartDate == "" {
		utils.WriteError(w, http.StatusBadRequest, "start_date is required")
		return
	}
	if req.DepositAmount < 0 {
		utils.WriteError(w, http.StatusBadRequest, "deposit_amount must be >= 0")
		return
	}

	result, err := h.contractService.UpdateContract(r.Context(), tenantID, contractID, service.UpdateContractInput{
		RenterName:    req.RenterName,
		RenterPhone:   req.RenterPhone,
		RenterIDCard:  req.RenterIDCard,
		RenterZalo:    req.RenterZalo,
		DepositAmount: req.DepositAmount,
		StartDate:     req.StartDate,
		EndDate:       req.EndDate,
		Status:        req.Status,
	})
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		if strings.Contains(err.Error(), "invalid") {
			utils.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// Terminate xử lý POST /api/v1/contracts/{id}/terminate
func (h *ContractHandler) Terminate(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	contractID := chi.URLParam(r, "id")
	if contractID == "" {
		utils.WriteError(w, http.StatusBadRequest, "contract id is required")
		return
	}

	result, err := h.contractService.TerminateContract(r.Context(), tenantID, contractID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		if strings.Contains(err.Error(), "already terminated") {
			utils.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// Delete xử lý DELETE /api/v1/contracts/{id}
func (h *ContractHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	contractID := chi.URLParam(r, "id")
	if contractID == "" {
		utils.WriteError(w, http.StatusBadRequest, "contract id is required")
		return
	}

	err := h.contractService.DeleteContract(r.Context(), tenantID, contractID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Contract deleted successfully"})
}
