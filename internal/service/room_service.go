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

type RoomService struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewRoomService(pool *pgxpool.Pool) *RoomService {
	return &RoomService{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

// DTOs
type CreateRoomInput struct {
	BuildingID string  `json:"building_id"`
	RoomNumber string  `json:"room_number"`
	BasePrice  float64 `json:"base_price"`
	Status     string  `json:"status"`
}

type UpdateRoomInput struct {
	RoomNumber string  `json:"room_number"`
	BasePrice  float64 `json:"base_price"`
	Status     string  `json:"status"`
}

type RoomResponse struct {
	ID         string  `json:"id"`
	TenantID   string  `json:"tenant_id"`
	BuildingID string  `json:"building_id"`
	RoomNumber string  `json:"room_number"`
	BasePrice  float64 `json:"base_price"`
	Status     string  `json:"status"`
	CreatedAt  string  `json:"created_at"`
}

func toRoomResponse(r sqlc.Room) RoomResponse {
	return RoomResponse{
		ID:         utils.UUIDToString(r.ID),
		TenantID:   utils.UUIDToString(r.TenantID),
		BuildingID: utils.UUIDToString(r.BuildingID),
		RoomNumber: r.RoomNumber,
		BasePrice:  utils.NumericToFloat64(r.BasePrice),
		Status:     r.Status.String,
		CreatedAt:  r.CreatedAt.Time.String(),
	}
}

// CreateRoom tạo một phòng mới thuộc tòa nhà và tenant
func (s *RoomService) CreateRoom(ctx context.Context, tenantIDStr string, input CreateRoomInput) (*RoomResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	buildingUUID, err := utils.StringToUUID(input.BuildingID)
	if err != nil {
		return nil, errors.New("invalid building id format")
	}

	// 1. Kiểm tra Tòa nhà cha có tồn tại và thuộc Tenant này không
	_, err = s.queries.GetBuildingByID(ctx, sqlc.GetBuildingByIDParams{
		ID:       buildingUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("building not found or does not belong to this tenant")
		}
		return nil, fmt.Errorf("failed to verify building: %w", err)
	}

	// Trạng thái mặc định là 'vacant'
	status := input.Status
	if status == "" {
		status = "vacant"
	}
	if status != "vacant" && status != "occupied" && status != "maintenance" {
		return nil, errors.New("invalid status: must be 'vacant', 'occupied', or 'maintenance'")
	}

	// 2. Tạo phòng mới
	room, err := s.queries.CreateRoom(ctx, sqlc.CreateRoomParams{
		TenantID:   tenantUUID,
		BuildingID: buildingUUID,
		RoomNumber: input.RoomNumber,
		BasePrice:  utils.Float64ToNumeric(input.BasePrice),
		Status:     utils.StringToText(status),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create room (check if room number already exists in this building): %w", err)
	}

	res := toRoomResponse(room)
	return &res, nil
}

// ListRoomsByBuilding lấy danh sách các phòng trong 1 tòa nhà
func (s *RoomService) ListRoomsByBuilding(ctx context.Context, tenantIDStr, buildingIDStr string) ([]RoomResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	buildingUUID, err := utils.StringToUUID(buildingIDStr)
	if err != nil {
		return nil, errors.New("invalid building id format")
	}

	rooms, err := s.queries.ListRoomsByBuilding(ctx, sqlc.ListRoomsByBuildingParams{
		BuildingID: buildingUUID,
		TenantID:   tenantUUID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list rooms: %w", err)
	}

	result := make([]RoomResponse, 0, len(rooms))
	for _, r := range rooms {
		result = append(result, toRoomResponse(r))
	}
	return result, nil
}

// ListRoomsByTenant lấy danh sách tất cả các phòng của Tenant
func (s *RoomService) ListRoomsByTenant(ctx context.Context, tenantIDStr string) ([]RoomResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	rooms, err := s.queries.ListRoomsByTenant(ctx, tenantUUID)
	if err != nil {
		return nil, fmt.Errorf("failed to list rooms: %w", err)
	}

	result := make([]RoomResponse, 0, len(rooms))
	for _, r := range rooms {
		result = append(result, toRoomResponse(r))
	}
	return result, nil
}

// GetRoomByID lấy thông tin chi tiết của 1 phòng
func (s *RoomService) GetRoomByID(ctx context.Context, tenantIDStr, roomIDStr string) (*RoomResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	roomUUID, err := utils.StringToUUID(roomIDStr)
	if err != nil {
		return nil, errors.New("invalid room id format")
	}

	room, err := s.queries.GetRoomByID(ctx, sqlc.GetRoomByIDParams{
		ID:       roomUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("room not found")
		}
		return nil, fmt.Errorf("failed to get room: %w", err)
	}

	res := toRoomResponse(room)
	return &res, nil
}

// UpdateRoom cập nhật thông tin phòng
func (s *RoomService) UpdateRoom(ctx context.Context, tenantIDStr, roomIDStr string, input UpdateRoomInput) (*RoomResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	roomUUID, err := utils.StringToUUID(roomIDStr)
	if err != nil {
		return nil, errors.New("invalid room id format")
	}

	status := input.Status
	if status != "" && status != "vacant" && status != "occupied" && status != "maintenance" {
		return nil, errors.New("invalid status: must be 'vacant', 'occupied', or 'maintenance'")
	}

	room, err := s.queries.UpdateRoom(ctx, sqlc.UpdateRoomParams{
		ID:         roomUUID,
		TenantID:   tenantUUID,
		RoomNumber: input.RoomNumber,
		BasePrice:  utils.Float64ToNumeric(input.BasePrice),
		Status:     utils.StringToText(status),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("room not found")
		}
		return nil, fmt.Errorf("failed to update room: %w", err)
	}

	res := toRoomResponse(room)
	return &res, nil
}

// UpdateRoomStatus cập nhật trạng thái phòng nhanh
func (s *RoomService) UpdateRoomStatus(ctx context.Context, tenantIDStr, roomIDStr, status string) (*RoomResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	roomUUID, err := utils.StringToUUID(roomIDStr)
	if err != nil {
		return nil, errors.New("invalid room id format")
	}

	if status != "vacant" && status != "occupied" && status != "maintenance" {
		return nil, errors.New("invalid status: must be 'vacant', 'occupied', or 'maintenance'")
	}

	room, err := s.queries.UpdateRoomStatus(ctx, sqlc.UpdateRoomStatusParams{
		ID:       roomUUID,
		TenantID: tenantUUID,
		Status:   utils.StringToText(status),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("room not found")
		}
		return nil, fmt.Errorf("failed to update room status: %w", err)
	}

	res := toRoomResponse(room)
	return &res, nil
}

// DeleteRoom xóa phòng
func (s *RoomService) DeleteRoom(ctx context.Context, tenantIDStr, roomIDStr string) error {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return errors.New("invalid tenant id format")
	}

	roomUUID, err := utils.StringToUUID(roomIDStr)
	if err != nil {
		return errors.New("invalid room id format")
	}

	// Kiểm tra phòng có tồn tại và thuộc Tenant không
	_, err = s.queries.GetRoomByID(ctx, sqlc.GetRoomByIDParams{
		ID:       roomUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("room not found")
		}
		return err
	}

	if err := s.queries.DeleteRoom(ctx, sqlc.DeleteRoomParams{
		ID:       roomUUID,
		TenantID: tenantUUID,
	}); err != nil {
		return fmt.Errorf("failed to delete room: %w", err)
	}

	return nil
}
