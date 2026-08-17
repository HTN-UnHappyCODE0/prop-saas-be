package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/config"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/utils"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InvoiceService struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
	cfg     *config.Config
}

func NewInvoiceService(pool *pgxpool.Pool, cfg *config.Config) *InvoiceService {
	return &InvoiceService{
		pool:    pool,
		queries: sqlc.New(pool),
		cfg:     cfg,
	}
}

type OtherServiceItem struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

type GenerateInvoiceInput struct {
	RoomID        string             `json:"room_id"`
	InvoiceMonth  int32              `json:"invoice_month"`
	InvoiceYear   int32              `json:"invoice_year"`
	DueDate       string             `json:"due_date"` // YYYY-MM-DD
	OtherServices []OtherServiceItem `json:"other_services"`
}

type InvoiceResponse struct {
	ID             string             `json:"id"`
	TenantID       string             `json:"tenant_id"`
	ContractID     string             `json:"contract_id"`
	MeterReadingID string             `json:"meter_reading_id,omitempty"`
	InvoiceMonth   int32              `json:"invoice_month"`
	InvoiceYear    int32              `json:"invoice_year"`
	RoomCharge     float64            `json:"room_charge"`
	ElectricCharge float64            `json:"electric_charge"`
	WaterCharge    float64            `json:"water_charge"`
	OtherServices  []OtherServiceItem `json:"other_services"`
	OtherCharges   float64            `json:"other_charges"`
	TotalAmount    float64            `json:"total_amount"`
	PaymentStatus  string             `json:"payment_status"`
	DueDate        string             `json:"due_date"`
	CreatedAt      string             `json:"created_at"`
}

type InvoiceQRResponse struct {
	InvoiceID       string  `json:"invoice_id"`
	RoomID          string  `json:"room_id"`
	RoomNumber      string  `json:"room_number"`
	RenterName      string  `json:"renter_name"`
	InvoiceMonth    int32   `json:"invoice_month"`
	InvoiceYear     int32   `json:"invoice_year"`
	TotalAmount     float64 `json:"total_amount"`
	PaymentStatus   string  `json:"payment_status"`
	BankID          string  `json:"bank_id"`
	BankAccountNo   string  `json:"bank_account_no"`
	BankAccountName string  `json:"bank_account_name"`
	TransferMemo    string  `json:"transfer_memo"`
	VietQRURL       string  `json:"vietqr_url"`
}

func toInvoiceResponse(inv sqlc.Invoice) InvoiceResponse {
	var otherServices []OtherServiceItem
	if len(inv.OtherServices) > 0 {
		_ = json.Unmarshal(inv.OtherServices, &otherServices)
	}
	if otherServices == nil {
		otherServices = []OtherServiceItem{}
	}

	var meterReadingIDStr string
	if inv.MeterReadingID.Valid {
		meterReadingIDStr = utils.UUIDToString(inv.MeterReadingID)
	}

	return InvoiceResponse{
		ID:             utils.UUIDToString(inv.ID),
		TenantID:       utils.UUIDToString(inv.TenantID),
		ContractID:     utils.UUIDToString(inv.ContractID),
		MeterReadingID: meterReadingIDStr,
		InvoiceMonth:   inv.InvoiceMonth,
		InvoiceYear:    inv.InvoiceYear,
		RoomCharge:     utils.NumericToFloat64(inv.RoomCharge),
		ElectricCharge: utils.NumericToFloat64(inv.ElectricCharge),
		WaterCharge:    utils.NumericToFloat64(inv.WaterCharge),
		OtherServices:  otherServices,
		OtherCharges:   utils.NumericToFloat64(inv.OtherCharges),
		TotalAmount:    utils.NumericToFloat64(inv.TotalAmount),
		PaymentStatus:  inv.PaymentStatus.String,
		DueDate:        utils.DateToString(inv.DueDate),
		CreatedAt:      inv.CreatedAt.Time.String(),
	}
}

// GenerateInvoice tự động tổng hợp tiền phòng, tiền điện, tiền nước và phụ phí thành hóa đơn tháng
func (s *InvoiceService) GenerateInvoice(ctx context.Context, tenantIDStr string, input GenerateInvoiceInput) (*InvoiceResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	roomUUID, err := utils.StringToUUID(input.RoomID)
	if err != nil {
		return nil, errors.New("invalid room ID format")
	}

	if input.InvoiceMonth < 1 || input.InvoiceMonth > 12 {
		return nil, errors.New("invoice_month must be between 1 and 12")
	}
	if input.InvoiceYear < 2024 {
		return nil, errors.New("invoice_year must be >= 2024")
	}

	dueDate, err := utils.StringToDate(input.DueDate)
	if err != nil || !dueDate.Valid {
		return nil, errors.New("due_date is required (format: YYYY-MM-DD)")
	}

	// 1. Tìm Hợp đồng đang thuê (status = 'active') của phòng này
	contract, err := s.queries.GetActiveContractByRoom(ctx, sqlc.GetActiveContractByRoomParams{
		RoomID:   roomUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("no active contract found for this room (cannot generate invoice for vacant room)")
		}
		return nil, fmt.Errorf("failed to get active contract: %w", err)
	}

	// 2. Tìm thông tin phòng để lấy Tiền phòng gốc (room_charge)
	room, err := s.queries.GetRoomByID(ctx, sqlc.GetRoomByIDParams{
		ID:       roomUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get room info: %w", err)
	}
	roomCharge := utils.NumericToFloat64(room.BasePrice)

	// 3. Tìm phiếu chốt số điện nước của tháng/năm này (nếu có)
	var meterReadingID pgtype.UUID
	var electricCharge float64 = 0
	var waterCharge float64 = 0

	meterReading, err := s.queries.GetMeterReadingByRoomAndMonth(ctx, sqlc.GetMeterReadingByRoomAndMonthParams{
		RoomID:       roomUUID,
		ReadingMonth: input.InvoiceMonth,
		ReadingYear:  input.InvoiceYear,
		TenantID:     tenantUUID,
	})
	if err == nil && meterReading.ID.Valid {
		meterReadingID = meterReading.ID
		// Tính tiền điện = Số kWh tiêu thụ * Đơn giá điện
		electricUsage := float64(meterReading.ElectricUsage.Int32)
		electricPrice := utils.NumericToFloat64(meterReading.ElectricPricePerKwh)
		electricCharge = electricUsage * electricPrice

		// Tính tiền nước = Số m3 tiêu thụ * Đơn giá nước
		waterUsage := float64(meterReading.WaterUsage.Int32)
		waterPrice := utils.NumericToFloat64(meterReading.WaterPricePerM3)
		waterCharge = waterUsage * waterPrice
	}

	// 4. Tổng hợp các chi phí dịch vụ khác (JSONB)
	var otherCharges float64 = 0
	for _, s := range input.OtherServices {
		otherCharges += s.Amount
	}

	otherServicesJSON, err := json.Marshal(input.OtherServices)
	if err != nil {
		otherServicesJSON = []byte("[]")
	}

	// 5. Tạo bản ghi Hóa đơn tổng trong Database
	invoice, err := s.queries.CreateInvoice(ctx, sqlc.CreateInvoiceParams{
		TenantID:       tenantUUID,
		ContractID:     contract.ID,
		MeterReadingID: meterReadingID,
		InvoiceMonth:   input.InvoiceMonth,
		InvoiceYear:    input.InvoiceYear,
		RoomCharge:     utils.Float64ToNumeric(roomCharge),
		ElectricCharge: utils.Float64ToNumeric(electricCharge),
		WaterCharge:    utils.Float64ToNumeric(waterCharge),
		OtherServices:  otherServicesJSON,
		OtherCharges:   utils.Float64ToNumeric(otherCharges),
		PaymentStatus:  utils.StringToText("unpaid"),
		DueDate:        dueDate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create invoice: %w", err)
	}

	res := toInvoiceResponse(invoice)
	return &res, nil
}

// GetInvoiceQR lấy thông tin thanh toán kèm link ảnh mã QR VietQR động
func (s *InvoiceService) GetInvoiceQR(ctx context.Context, tenantIDStr, invoiceIDStr string) (*InvoiceQRResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	invoiceUUID, err := utils.StringToUUID(invoiceIDStr)
	if err != nil {
		return nil, errors.New("invalid invoice ID format")
	}

	// 1. Lấy thông tin Hóa đơn
	invoice, err := s.queries.GetInvoiceByID(ctx, sqlc.GetInvoiceByIDParams{
		ID:       invoiceUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("invoice not found")
		}
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	// 2. Lấy thông tin Hợp đồng
	contract, err := s.queries.GetContractByID(ctx, sqlc.GetContractByIDParams{
		ID:       invoice.ContractID,
		TenantID: tenantUUID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get contract info: %w", err)
	}

	// 3. Lấy thông tin Phòng
	room, err := s.queries.GetRoomByID(ctx, sqlc.GetRoomByIDParams{
		ID:       contract.RoomID,
		TenantID: tenantUUID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get room info: %w", err)
	}

	totalAmount := utils.NumericToFloat64(invoice.TotalAmount)
	transferMemo := utils.GenerateInvoiceMemo(room.RoomNumber, invoice.InvoiceMonth, invoice.InvoiceYear)
	qrURL := utils.GenerateVietQRUrl(s.cfg.BankID, s.cfg.BankAccountNo, s.cfg.BankAccountName, totalAmount, transferMemo, "compact2")

	return &InvoiceQRResponse{
		InvoiceID:       invoiceIDStr,
		RoomID:          utils.UUIDToString(room.ID),
		RoomNumber:      room.RoomNumber,
		RenterName:      contract.RenterName,
		InvoiceMonth:    invoice.InvoiceMonth,
		InvoiceYear:     invoice.InvoiceYear,
		TotalAmount:     totalAmount,
		PaymentStatus:   invoice.PaymentStatus.String,
		BankID:          s.cfg.BankID,
		BankAccountNo:   s.cfg.BankAccountNo,
		BankAccountName: s.cfg.BankAccountName,
		TransferMemo:    transferMemo,
		VietQRURL:       qrURL,
	}, nil
}

// ListInvoices lấy danh sách tất cả các hóa đơn (hỗ trợ lọc theo hợp đồng)
func (s *InvoiceService) ListInvoices(ctx context.Context, tenantIDStr, contractIDStr string) ([]InvoiceResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	var invoices []sqlc.Invoice

	if contractIDStr != "" {
		contractUUID, err := utils.StringToUUID(contractIDStr)
		if err != nil {
			return nil, errors.New("invalid contract ID format")
		}
		invoices, err = s.queries.ListInvoicesByContract(ctx, sqlc.ListInvoicesByContractParams{
			ContractID: contractUUID,
			TenantID:   tenantUUID,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to list invoices by contract: %w", err)
		}
	} else {
		invoices, err = s.queries.ListInvoicesByTenant(ctx, tenantUUID)
		if err != nil {
			return nil, fmt.Errorf("failed to list invoices: %w", err)
		}
	}

	result := make([]InvoiceResponse, 0, len(invoices))
	for _, inv := range invoices {
		result = append(result, toInvoiceResponse(inv))
	}
	return result, nil
}

// GetInvoiceByID lấy chi tiết 1 hóa đơn
func (s *InvoiceService) GetInvoiceByID(ctx context.Context, tenantIDStr, invoiceIDStr string) (*InvoiceResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	invoiceUUID, err := utils.StringToUUID(invoiceIDStr)
	if err != nil {
		return nil, errors.New("invalid invoice ID format")
	}

	invoice, err := s.queries.GetInvoiceByID(ctx, sqlc.GetInvoiceByIDParams{
		ID:       invoiceUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("invoice not found")
		}
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	res := toInvoiceResponse(invoice)
	return &res, nil
}

// UpdatePaymentStatus cập nhật trạng thái thanh toán hóa đơn ('unpaid', 'partial', 'paid')
func (s *InvoiceService) UpdatePaymentStatus(ctx context.Context, tenantIDStr, invoiceIDStr, status string) (*InvoiceResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	invoiceUUID, err := utils.StringToUUID(invoiceIDStr)
	if err != nil {
		return nil, errors.New("invalid invoice ID format")
	}

	if status != "unpaid" && status != "partial" && status != "paid" {
		return nil, errors.New("invalid payment_status: must be 'unpaid', 'partial', or 'paid'")
	}

	invoice, err := s.queries.UpdateInvoicePaymentStatus(ctx, sqlc.UpdateInvoicePaymentStatusParams{
		ID:            invoiceUUID,
		TenantID:      tenantUUID,
		PaymentStatus: utils.StringToText(status),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("invoice not found")
		}
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	res := toInvoiceResponse(invoice)
	return &res, nil
}

// DeleteInvoice xóa hóa đơn
func (s *InvoiceService) DeleteInvoice(ctx context.Context, tenantIDStr, invoiceIDStr string) error {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return errors.New("invalid tenant ID format")
	}

	invoiceUUID, err := utils.StringToUUID(invoiceIDStr)
	if err != nil {
		return errors.New("invalid invoice ID format")
	}

	_, err = s.queries.GetInvoiceByID(ctx, sqlc.GetInvoiceByIDParams{
		ID:       invoiceUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("invoice not found")
		}
		return err
	}

	if err := s.queries.DeleteInvoice(ctx, sqlc.DeleteInvoiceParams{
		ID:       invoiceUUID,
		TenantID: tenantUUID,
	}); err != nil {
		return fmt.Errorf("failed to delete invoice: %w", err)
	}

	return nil
}
