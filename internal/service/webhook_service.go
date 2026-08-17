package service

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/config"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/utils"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WebhookService struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
	cfg     *config.Config
}

func NewWebhookService(pool *pgxpool.Pool, cfg *config.Config) *WebhookService {
	return &WebhookService{
		pool:    pool,
		queries: sqlc.New(pool),
		cfg:     cfg,
	}
}

type PaymentWebhookPayload struct {
	Amount          float64 `json:"amount"`           // Số tiền nhận được
	Content         string  `json:"content"`          // Nội dung chuyển khoản (VD: "TRO P101 T0826")
	Description     string  `json:"description"`      // Dự phòng nếu cổng dùng tên "description"
	TransactionDate string  `json:"transaction_date"` // Thời gian giao dịch
	ReferenceCode   string  `json:"reference_code"`   // Mã tham chiếu ngân hàng
}

type WebhookProcessResult struct {
	MatchedInvoiceID string  `json:"matched_invoice_id"`
	RoomNumber       string  `json:"room_number"`
	Month            int32   `json:"month"`
	Year             int32   `json:"year"`
	AmountPaid       float64 `json:"amount_paid"`
	Status           string  `json:"status"`
}

// ProcessPaymentWebhook tự động tìm hóa đơn khớp với nội dung chuyển khoản và đổi status sang 'paid'
func (s *WebhookService) ProcessPaymentWebhook(ctx context.Context, payload PaymentWebhookPayload) (*WebhookProcessResult, error) {
	memo := payload.Content
	if memo == "" {
		memo = payload.Description
	}
	memo = strings.ToUpper(strings.TrimSpace(memo))

	// Biểu thức chính quy trích xuất: "TRO" + [Mã Phòng] + "T" + [Tháng (2 số)] + [Năm (2 số)]
	// Ví dụ khớp: "TRO P101 T0826" -> Room="P101", Month="08", Year="26"
	re := regexp.MustCompile(`TRO\s*([A-Z0-9_-]+)\s*T(\d{2})(\d{2})`)
	matches := re.FindStringSubmatch(memo)
	if len(matches) < 4 {
		return nil, fmt.Errorf("transfer memo does not match invoice pattern (expected 'TRO <ROOM> T<MM><YY>', received '%s')", memo)
	}

	roomNumber := matches[1]
	monthInt, _ := strconv.Atoi(matches[2])
	yearShort, _ := strconv.Atoi(matches[3])
	yearInt := 2000 + yearShort

	// 1. Tìm tất cả hóa đơn khớp với tháng & năm
	// Duyệt qua DB để tìm phòng khớp và hóa đơn chưa thanh toán
	rows, err := s.pool.Query(ctx, `
		SELECT i.id, i.tenant_id, i.total_amount, i.payment_status, r.room_number
		FROM invoices i
		JOIN contracts c ON i.contract_id = c.id
		JOIN rooms r ON c.room_id = r.id
		WHERE i.invoice_month = $1 AND i.invoice_year = $2 AND UPPER(REPLACE(r.room_number, ' ', '')) = $3
		LIMIT 1
	`, int32(monthInt), int32(yearInt), strings.ReplaceAll(roomNumber, " ", ""))
	if err != nil {
		return nil, fmt.Errorf("failed to query matching invoice: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, fmt.Errorf("no invoice found for room '%s' in %02d/%d", roomNumber, monthInt, yearInt)
	}

	var invoiceID pgtype.UUID
	var tenantID pgtype.UUID
	var totalAmount pgtype.Numeric
	var paymentStatus pgtype.Text
	var matchedRoomNumber string

	if err := rows.Scan(&invoiceID, &tenantID, &totalAmount, &paymentStatus, &matchedRoomNumber); err != nil {
		return nil, fmt.Errorf("failed to scan invoice row: %w", err)
	}

	totalAmountFloat := utils.NumericToFloat64(totalAmount)

	// 2. Kiểm tra số tiền chuyển có đủ không
	if payload.Amount < totalAmountFloat {
		return nil, fmt.Errorf("paid amount (%.0f) is less than invoice total amount (%.0f)", payload.Amount, totalAmountFloat)
	}

	// 3. Tự động cập nhật trạng thái sang 'paid'
	_, err = s.queries.UpdateInvoicePaymentStatus(ctx, sqlc.UpdateInvoicePaymentStatusParams{
		ID:            invoiceID,
		TenantID:      tenantID,
		PaymentStatus: utils.StringToText("paid"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	return &WebhookProcessResult{
		MatchedInvoiceID: utils.UUIDToString(invoiceID),
		RoomNumber:       matchedRoomNumber,
		Month:            int32(monthInt),
		Year:             int32(yearInt),
		AmountPaid:       payload.Amount,
		Status:           "paid",
	}, nil
}
