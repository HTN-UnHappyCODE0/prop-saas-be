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

type BuildingService struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewBuildingService(pool *pgxpool.Pool) *BuildingService {
	return &BuildingService{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

// DTOs
type CreateBuildingInput struct {
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type UpdateBuildingInput struct {
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type BuildingResponse struct {
	ID        string  `json:"id"`
	TenantID  string  `json:"tenant_id"`
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	CreatedAt string  `json:"created_at"`
}

func toBuildingResponse(b sqlc.Building) BuildingResponse {
	return BuildingResponse{
		ID:        utils.UUIDToString(b.ID),
		TenantID:  utils.UUIDToString(b.TenantID),
		Name:      b.Name,
		Address:   b.Address.String,
		Latitude:  utils.NumericToFloat64(b.Latitude),
		Longitude: utils.NumericToFloat64(b.Longitude),
		CreatedAt: b.CreatedAt.Time.String(),
	}
}

// CreateBuilding tạo một tòa nhà mới thuộc về Tenant hiện tại
func (s *BuildingService) CreateBuilding(ctx context.Context, tenantIDStr string, input CreateBuildingInput) (*BuildingResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	building, err := s.queries.CreateBuilding(ctx, sqlc.CreateBuildingParams{
		TenantID:  tenantUUID,
		Name:      input.Name,
		Address:   utils.StringToText(input.Address),
		Latitude:  utils.Float64ToNumeric(input.Latitude),
		Longitude: utils.Float64ToNumeric(input.Longitude),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create building: %w", err)
	}

	res := toBuildingResponse(building)
	return &res, nil
}

// ListBuildings lấy danh sách tất cả các tòa nhà của Tenant hiện tại
func (s *BuildingService) ListBuildings(ctx context.Context, tenantIDStr string) ([]BuildingResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	buildings, err := s.queries.ListBuildingsByTenant(ctx, tenantUUID)
	if err != nil {
		return nil, fmt.Errorf("failed to list buildings: %w", err)
	}

	result := make([]BuildingResponse, 0, len(buildings))
	for _, b := range buildings {
		result = append(result, toBuildingResponse(b))
	}
	return result, nil
}

// GetBuildingByID lấy thông tin chi tiết một tòa nhà
func (s *BuildingService) GetBuildingByID(ctx context.Context, tenantIDStr, buildingIDStr string) (*BuildingResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	buildingUUID, err := utils.StringToUUID(buildingIDStr)
	if err != nil {
		return nil, errors.New("invalid building id format")
	}

	building, err := s.queries.GetBuildingByID(ctx, sqlc.GetBuildingByIDParams{
		ID:       buildingUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("building not found")
		}
		return nil, fmt.Errorf("failed to get building: %w", err)
	}

	res := toBuildingResponse(building)
	return &res, nil
}

// UpdateBuilding cập nhật thông tin tòa nhà
func (s *BuildingService) UpdateBuilding(ctx context.Context, tenantIDStr, buildingIDStr string, input UpdateBuildingInput) (*BuildingResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	buildingUUID, err := utils.StringToUUID(buildingIDStr)
	if err != nil {
		return nil, errors.New("invalid building id format")
	}

	building, err := s.queries.UpdateBuilding(ctx, sqlc.UpdateBuildingParams{
		ID:        buildingUUID,
		TenantID:  tenantUUID,
		Name:      input.Name,
		Address:   utils.StringToText(input.Address),
		Latitude:  utils.Float64ToNumeric(input.Latitude),
		Longitude: utils.Float64ToNumeric(input.Longitude),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("building not found")
		}
		return nil, fmt.Errorf("failed to update building: %w", err)
	}

	res := toBuildingResponse(building)
	return &res, nil
}

// DeleteBuilding xóa tòa nhà của Tenant hiện tại
func (s *BuildingService) DeleteBuilding(ctx context.Context, tenantIDStr, buildingIDStr string) error {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return errors.New("invalid tenant id format")
	}

	buildingUUID, err := utils.StringToUUID(buildingIDStr)
	if err != nil {
		return errors.New("invalid building id format")
	}

	// Kiểm tra tòa nhà có tồn tại và thuộc quyền sở hữu không
	_, err = s.queries.GetBuildingByID(ctx, sqlc.GetBuildingByIDParams{
		ID:       buildingUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("building not found")
		}
		return err
	}

	if err := s.queries.DeleteBuilding(ctx, sqlc.DeleteBuildingParams{
		ID:       buildingUUID,
		TenantID: tenantUUID,
	}); err != nil {
		return fmt.Errorf("failed to delete building: %w", err)
	}

	return nil
}
