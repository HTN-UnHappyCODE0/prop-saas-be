package handler

import (
	"encoding/json"
	"net/http"

	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/service"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/utils"
)

type WebhookHandler struct {
	webhookService *service.WebhookService
}

func NewWebhookHandler(webhookService *service.WebhookService) *WebhookHandler {
	return &WebhookHandler{
		webhookService: webhookService,
	}
}

// PaymentWebhook xử lý POST /api/v1/webhooks/payment (Nhận tín hiệu biến động số dư từ SePay / PayOS / Casso)
func (h *WebhookHandler) PaymentWebhook(w http.ResponseWriter, r *http.Request) {
	var payload service.PaymentWebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	result, err := h.webhookService.ProcessPaymentWebhook(r.Context(), payload)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"message": "Payment reconciled and invoice marked as paid successfully",
		"data":    result,
	})
}
