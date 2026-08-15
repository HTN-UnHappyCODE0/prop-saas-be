package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/utils"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ContractService struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewContractService(pool *pgxpool.Pool) *ContractService {
	return &ContractService{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

type CreateContractInput struct {
	RoomID        string  `json:"room_id"`
	RenterName    string  `json:"renter_name"`
	RenterPhone   string  `json:"renter_phone"`
	RenterIDCard  string  `json:"renter_id_card"`
	RenterZalo    string  `json:"renter_zalo"`
	DepositAmount float64 `json:"deposit_amount"`
	StartDate     string  `json:"start_date"` // YYYY-MM-DD
	EndDate       string  `json:"end_date"`   // YYYY-MM-DD (tùy chọn)
	Status        string  `json:"status"`
}

type UpdateContractInput struct {
	RenterName    string  `json:"renter_name"`
	RenterPhone   string  `json:"renter_phone"`
	RenterIDCard  string  `json:"renter_id_card"`
	RenterZalo    string  `json:"renter_zalo"`
	DepositAmount float64 `json:"deposit_amount"`
	StartDate     string  `json:"start_date"`
	EndDate       string  `json:"end_date"`
	Status        string  `json:"status"`
}

type ContractResponse struct {
	ID            string  `json:"id"`
	TenantID      string  `json:"tenant_id"`
	RoomID        string  `json:"room_id"`
	RenterName    string  `json:"renter_name"`
	RenterPhone   string  `json:"renter_phone"`
	RenterIDCard  string  `json:"renter_id_card"`
	RenterZalo    string  `json:"renter_zalo"`
	DepositAmount float64 `json:"deposit_amount"`
	StartDate     string  `json:"start_date"`
	EndDate       string  `json:"end_date"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
}

func toContractResponse(contract sqlc.Contract) ContractResponse {
	return ContractResponse{
		ID:            utils.UUIDToString(contract.ID),
		TenantID:      utils.UUIDToString(contract.TenantID),
		RoomID:        utils.UUIDToString(contract.RoomID),
		RenterName:    contract.RenterName,
		RenterPhone:   contract.RenterPhone,
		RenterIDCard:  contract.RenterIDCard.String,
		RenterZalo:    contract.RenterZalo.String,
		DepositAmount: utils.NumericToFloat64(contract.DepositAmount),
		StartDate:     utils.DateToString(contract.StartDate),
		EndDate:       utils.DateToString(contract.EndDate),
		Status:        contract.Status.String,
		CreatedAt:     contract.CreatedAt.Time.String(),
	}
}

// CreateContract tạo hợp đồng mới và tự động chuyển trạng thái phòng sang 'occupied'
func (s *ContractService) CreateContract(ctx context.Context, tenantIDStr string, input CreateContractInput) (*ContractResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	roomUUID, err := utils.StringToUUID(input.RoomID)
	if err != nil {
		return nil, errors.New("invalid room ID format")
	}

	startDate, err := utils.StringToDate(input.StartDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start_date format (expected YYYY-MM-DD): %w", err)
	}

	endDate, err := utils.StringToDate(input.EndDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end_date format (expected YYYY-MM-DD): %w", err)
	}

	// Mở Database Transaction
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx) // Rollback transaction nếu có lỗi
	}()

	qtx := s.queries.WithTx(tx) // Tạo context mới với transaction

	// 1. Kiểm tra phòng có tồn tại và đang 'vacant' (trống) không
	room, err := qtx.GetRoomByID(ctx, sqlc.GetRoomByIDParams{
		ID:       roomUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("room not found or does not belong to this tenant")
		}
		return nil, fmt.Errorf("failed to verify room: %w", err)
	}

	if room.Status.String != "vacant" {
		return nil, fmt.Errorf("room is not vacant (current status: %s)", room.Status.String)
	}

	// 2. Tạo hợp đồng thuê mới với status = 'active'
	status := input.Status
	if status == "" {
		status = "active"
	}

	contract, err := qtx.CreateContract(ctx, sqlc.CreateContractParams{
		TenantID:      tenantUUID,
		RoomID:        roomUUID,
		RenterName:    input.RenterName,
		RenterPhone:   input.RenterPhone,
		RenterIDCard:  utils.StringToText(input.RenterIDCard),
		RenterZalo:    utils.StringToText(input.RenterZalo),
		DepositAmount: utils.Float64ToNumeric(input.DepositAmount),
		StartDate:     startDate,
		EndDate:       endDate,
		Status:        utils.StringToText(status),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create contract: %w", err)
	}

	// 3. Tự động cập nhật trạng thái phòng sang 'occupied'
	_, err = qtx.UpdateRoomStatus(ctx, sqlc.UpdateRoomStatusParams{
		ID:       roomUUID,
		TenantID: tenantUUID,
		Status:   utils.StringToText("occupied"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update room status to occupied: %w", err)
	}

	// 4. Commit Transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	res := toContractResponse(contract)
	return &res, nil
}

// TerminateContract chấm dứt hợp đồng và tự động trả phòng về 'vacant'
func (s *ContractService) TerminateContract(ctx context.Context, tenantIDStr, contractIDStr string) (*ContractResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	contractUUID, err := utils.StringToUUID(contractIDStr)
	if err != nil {
		return nil, errors.New("invalid contract ID format")
	}

	// Mở Database Transaction
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	qtx := s.queries.WithTx(tx)

	// 1. Kiểm tra hợp đồng hiện tại
	contract, err := qtx.GetContractByID(ctx, sqlc.GetContractByIDParams{
		ID:       contractUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("contract not found")
		}
		return nil, fmt.Errorf("failed to get contract: %w", err)
	}

	if contract.Status.String == "terminated" {
		return nil, errors.New("contract is already terminated")
	}

	// 2. Chuyển status hợp đồng sang 'terminated'
	updatedContract, err := qtx.TerminateContract(ctx, sqlc.TerminateContractParams{
		ID:       contractUUID,
		TenantID: tenantUUID,
		Status:   utils.StringToText("terminated"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to terminate contract: %w", err)
	}

	// 3. Tự động trả phòng về trạng thái 'vacant'
	_, err = qtx.UpdateRoomStatus(ctx, sqlc.UpdateRoomStatusParams{
		ID:       contract.RoomID,
		TenantID: tenantUUID,
		Status:   utils.StringToText("vacant"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update room status to vacant: %w", err)
	}

	// 4. Commit Transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	res := toContractResponse(updatedContract)
	return &res, nil
}

// ListContracts lấy danh sách hợp đồng (hỗ trợ lọc theo phòng)
func (s *ContractService) ListContracts(ctx context.Context, tenantIDStr, roomIDStr string) ([]ContractResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	var contracts []sqlc.Contract

	if roomIDStr != "" {
		roomUUID, err := utils.StringToUUID(roomIDStr)
		if err != nil {
			return nil, errors.New("invalid room ID format")
		}
		contracts, err = s.queries.ListContractsByRoom(ctx, sqlc.ListContractsByRoomParams{
			RoomID:   roomUUID,
			TenantID: tenantUUID,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to list contracts by room: %w", err)
		}
	} else {
		contracts, err = s.queries.ListContractsByTenant(ctx, tenantUUID)
		if err != nil {
			return nil, fmt.Errorf("failed to list contracts: %w", err)
		}
	}

	result := make([]ContractResponse, 0, len(contracts))
	for _, c := range contracts {
		result = append(result, toContractResponse(c))
	}
	return result, nil
}

// GetContractByID lấy thông tin chi tiết một hợp đồng
func (s *ContractService) GetContractByID(ctx context.Context, tenantIDStr, contractIDStr string) (*ContractResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	contractUUID, err := utils.StringToUUID(contractIDStr)
	if err != nil {
		return nil, errors.New("invalid contract ID format")
	}

	contract, err := s.queries.GetContractByID(ctx, sqlc.GetContractByIDParams{
		ID:       contractUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("contract not found")
		}
		return nil, fmt.Errorf("failed to get contract: %w", err)
	}

	res := toContractResponse(contract)
	return &res, nil
}

// UpdateContract cập nhật thông tin hợp đồng
func (s *ContractService) UpdateContract(ctx context.Context, tenantIDStr, contractIDStr string, input UpdateContractInput) (*ContractResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	contractUUID, err := utils.StringToUUID(contractIDStr)
	if err != nil {
		return nil, errors.New("invalid contract ID format")
	}

	startDate, err := utils.StringToDate(input.StartDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start_date format: %w", err)
	}

	endDate, err := utils.StringToDate(input.EndDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end_date format: %w", err)
	}

	contract, err := s.queries.UpdateContract(ctx, sqlc.UpdateContractParams{
		ID:            contractUUID,
		RenterName:    input.RenterName,
		RenterPhone:   input.RenterPhone,
		RenterIDCard:  utils.StringToText(input.RenterIDCard),
		RenterZalo:    utils.StringToText(input.RenterZalo),
		DepositAmount: utils.Float64ToNumeric(input.DepositAmount),
		StartDate:     startDate,
		EndDate:       endDate,
		Status:        utils.StringToText(input.Status),
		TenantID:      tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("contract not found")
		}
		return nil, fmt.Errorf("failed to update contract: %w", err)
	}

	res := toContractResponse(contract)
	return &res, nil
}

// DeleteContract xóa hợp đồng
func (s *ContractService) DeleteContract(ctx context.Context, tenantIDStr, contractIDStr string) error {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return errors.New("invalid tenant ID format")
	}

	contractUUID, err := utils.StringToUUID(contractIDStr)
	if err != nil {
		return errors.New("invalid contract ID format")
	}

	// Kiểm tra tồn tại
	_, err = s.queries.GetContractByID(ctx, sqlc.GetContractByIDParams{
		ID:       contractUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("contract not found")
		}
		return err
	}

	if err := s.queries.DeleteContract(ctx, sqlc.DeleteContractParams{
		ID:       contractUUID,
		TenantID: tenantUUID,
	}); err != nil {
		return fmt.Errorf("failed to delete contract: %w", err)
	}

	return nil
}
