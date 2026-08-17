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

type InvoiceHandler struct {
	invoiceService *service.InvoiceService
}

func NewInvoiceHandler(invoiceService *service.InvoiceService) *InvoiceHandler {
	return &InvoiceHandler{
		invoiceService: invoiceService,
	}
}

type GenerateInvoiceRequest struct {
	RoomID        string                     `json:"room_id"`
	InvoiceMonth  int32                      `json:"invoice_month"`
	InvoiceYear   int32                      `json:"invoice_year"`
	DueDate       string                     `json:"due_date"`
	OtherServices []service.OtherServiceItem `json:"other_services"`
}

type UpdatePaymentStatusRequest struct {
	PaymentStatus string `json:"payment_status"`
}

// Generate xử lý POST /api/v1/invoices/generate (Động cơ tự động tính tiền & tạo hóa đơn)
func (h *InvoiceHandler) Generate(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req GenerateInvoiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.RoomID = strings.TrimSpace(req.RoomID)
	req.DueDate = strings.TrimSpace(req.DueDate)

	if req.RoomID == "" {
		utils.WriteError(w, http.StatusBadRequest, "room_id is required")
		return
	}
	if req.InvoiceMonth < 1 || req.InvoiceMonth > 12 {
		utils.WriteError(w, http.StatusBadRequest, "invoice_month must be between 1 and 12")
		return
	}
	if req.InvoiceYear < 2024 {
		utils.WriteError(w, http.StatusBadRequest, "invoice_year must be >= 2024")
		return
	}
	if req.DueDate == "" {
		utils.WriteError(w, http.StatusBadRequest, "due_date is required (format: YYYY-MM-DD)")
		return
	}

	result, err := h.invoiceService.GenerateInvoice(r.Context(), tenantID, service.GenerateInvoiceInput{
		RoomID:        req.RoomID,
		InvoiceMonth:  req.InvoiceMonth,
		InvoiceYear:   req.InvoiceYear,
		DueDate:       req.DueDate,
		OtherServices: req.OtherServices,
	})
	if err != nil {
		if strings.Contains(err.Error(), "no active contract") {
			utils.WriteError(w, http.StatusConflict, err.Error())
			return
		}
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "invalid") {
			utils.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusCreated, result)
}

// List xử lý GET /api/v1/invoices (hỗ trợ ?contract_id=...)
func (h *InvoiceHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	contractID := r.URL.Query().Get("contract_id")

	result, err := h.invoiceService.ListInvoices(r.Context(), tenantID, contractID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, result)
}

// GetByID xử lý GET /api/v1/invoices/{id}
func (h *InvoiceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	invoiceID := chi.URLParam(r, "id")
	if invoiceID == "" {
		utils.WriteError(w, http.StatusBadRequest, "invoice id is required")
		return
	}

	result, err := h.invoiceService.GetInvoiceByID(r.Context(), tenantID, invoiceID)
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

// GetQR xử lý GET /api/v1/invoices/{id}/qr (Lấy thông tin thanh toán & Link ảnh VietQR)
func (h *InvoiceHandler) GetQR(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	invoiceID := chi.URLParam(r, "id")
	if invoiceID == "" {
		utils.WriteError(w, http.StatusBadRequest, "invoice id is required")
		return
	}

	result, err := h.invoiceService.GetInvoiceQR(r.Context(), tenantID, invoiceID)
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

// UpdatePaymentStatus xử lý PATCH /api/v1/invoices/{id}/payment-status
func (h *InvoiceHandler) UpdatePaymentStatus(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	invoiceID := chi.URLParam(r, "id")
	if invoiceID == "" {
		utils.WriteError(w, http.StatusBadRequest, "invoice id is required")
		return
	}

	var req UpdatePaymentStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.PaymentStatus = strings.TrimSpace(req.PaymentStatus)
	if req.PaymentStatus == "" {
		utils.WriteError(w, http.StatusBadRequest, "payment_status is required ('unpaid', 'partial', 'paid')")
		return
	}

	result, err := h.invoiceService.UpdatePaymentStatus(r.Context(), tenantID, invoiceID, req.PaymentStatus)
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

// Delete xử lý DELETE /api/v1/invoices/{id}
func (h *InvoiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.TenantIDKey).(string)
	if tenantID == "" {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	invoiceID := chi.URLParam(r, "id")
	if invoiceID == "" {
		utils.WriteError(w, http.StatusBadRequest, "invoice id is required")
		return
	}

	err := h.invoiceService.DeleteInvoice(r.Context(), tenantID, invoiceID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Invoice deleted successfully"})
}
