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

type MeterReadingService struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewMeterReadingService(pool *pgxpool.Pool) *MeterReadingService {
	return &MeterReadingService{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

type CreateMeterReadingInput struct {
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

type MeterReadingResponse struct {
	ID                  string  `json:"id"`
	TenantID            string  `json:"tenant_id"`
	RoomID              string  `json:"room_id"`
	ReadingMonth        int32   `json:"reading_month"`
	ReadingYear         int32   `json:"reading_year"`
	ElectricOld         int32   `json:"electric_old"`
	ElectricNew         int32   `json:"electric_new"`
	ElectricUsage       int32   `json:"electric_usage"`
	ElectricPricePerKwh float64 `json:"electric_price_per_kwh"`
	WaterOld            int32   `json:"water_old"`
	WaterNew            int32   `json:"water_new"`
	WaterUsage          int32   `json:"water_usage"`
	WaterPricePerM3     float64 `json:"water_price_per_m3"`
	CreatedAt           string  `json:"created_at"`
}

func toMeterReadingResponse(m sqlc.MeterReading) MeterReadingResponse {
	return MeterReadingResponse{
		ID:                  utils.UUIDToString(m.ID),
		TenantID:            utils.UUIDToString(m.TenantID),
		RoomID:              utils.UUIDToString(m.RoomID),
		ReadingMonth:        m.ReadingMonth,
		ReadingYear:         m.ReadingYear,
		ElectricOld:         m.ElectricOld,
		ElectricNew:         m.ElectricNew,
		ElectricUsage:       m.ElectricUsage.Int32,
		ElectricPricePerKwh: utils.NumericToFloat64(m.ElectricPricePerKwh),
		WaterOld:            m.WaterOld,
		WaterNew:            m.WaterNew,
		WaterUsage:          m.WaterUsage.Int32,
		WaterPricePerM3:     utils.NumericToFloat64(m.WaterPricePerM3),
		CreatedAt:           m.CreatedAt.Time.String(),
	}
}

// CreateMeterReading ghi nhận chỉ số điện nước tháng mới
func (s *MeterReadingService) CreateMeterReading(ctx context.Context, tenantIDStr string, input CreateMeterReadingInput) (*MeterReadingResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	roomUUID, err := utils.StringToUUID(input.RoomID)
	if err != nil {
		return nil, errors.New("invalid room ID format")
	}

	// 1. Validate logic chỉ số
	if input.ReadingMonth < 1 || input.ReadingMonth > 12 {
		return nil, errors.New("reading_month must be between 1 and 12")
	}
	if input.ReadingYear < 2024 {
		return nil, errors.New("reading_year must be >= 2024")
	}
	if input.ElectricNew < input.ElectricOld {
		return nil, fmt.Errorf("electric_new (%d) must be greater than or equal to electric_old (%d)", input.ElectricNew, input.ElectricOld)
	}
	if input.WaterNew < input.WaterOld {
		return nil, fmt.Errorf("water_new (%d) must be greater than or equal to water_old (%d)", input.WaterNew, input.WaterOld)
	}
	if input.ElectricPricePerKwh < 0 || input.WaterPricePerM3 < 0 {
		return nil, errors.New("unit price must be >= 0")
	}

	// 2. Kiểm tra phòng có thuộc sở hữu của tenant không
	_, err = s.queries.GetRoomByID(ctx, sqlc.GetRoomByIDParams{
		ID:       roomUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("room not found or does not belong to this tenant")
		}
		return nil, fmt.Errorf("failed to verify room: %w", err)
	}

	// 3. Kiểm tra xem phòng trong tháng/năm này đã được chốt số chưa
	existing, err := s.queries.GetMeterReadingByRoomAndMonth(ctx, sqlc.GetMeterReadingByRoomAndMonthParams{
		RoomID:       roomUUID,
		ReadingMonth: input.ReadingMonth,
		ReadingYear:  input.ReadingYear,
		TenantID:     tenantUUID,
	})
	if err == nil && existing.ID.Valid {
		return nil, fmt.Errorf("meter reading for room in month %d/%d already exists", input.ReadingMonth, input.ReadingYear)
	}

	// 4. Lưu vào Database
	reading, err := s.queries.CreateMeterReading(ctx, sqlc.CreateMeterReadingParams{
		TenantID:            tenantUUID,
		RoomID:              roomUUID,
		ReadingMonth:        input.ReadingMonth,
		ReadingYear:         input.ReadingYear,
		ElectricOld:         input.ElectricOld,
		ElectricNew:         input.ElectricNew,
		ElectricPricePerKwh: utils.Float64ToNumeric(input.ElectricPricePerKwh),
		WaterOld:            input.WaterOld,
		WaterNew:            input.WaterNew,
		WaterPricePerM3:     utils.Float64ToNumeric(input.WaterPricePerM3),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create meter reading: %w", err)
	}

	res := toMeterReadingResponse(reading)
	return &res, nil
}

// GetLatestReadingByRoom lấy chỉ số chốt gần nhất của 1 phòng (để điền sẵn số cũ cho chủ nhà)
func (s *MeterReadingService) GetLatestReadingByRoom(ctx context.Context, tenantIDStr, roomIDStr string) (*MeterReadingResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	roomUUID, err := utils.StringToUUID(roomIDStr)
	if err != nil {
		return nil, errors.New("invalid room ID format")
	}

	reading, err := s.queries.GetLatestMeterReadingByRoom(ctx, sqlc.GetLatestMeterReadingByRoomParams{
		RoomID:   roomUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("no previous meter reading found for this room")
		}
		return nil, fmt.Errorf("failed to get latest reading: %w", err)
	}

	res := toMeterReadingResponse(reading)
	return &res, nil
}

// ListMeterReadings lấy danh sách các phiếu chốt số
func (s *MeterReadingService) ListMeterReadings(ctx context.Context, tenantIDStr, roomIDStr string) ([]MeterReadingResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	var readings []sqlc.MeterReading

	if roomIDStr != "" {
		roomUUID, err := utils.StringToUUID(roomIDStr)
		if err != nil {
			return nil, errors.New("invalid room ID format")
		}
		readings, err = s.queries.ListMeterReadingsByRoom(ctx, sqlc.ListMeterReadingsByRoomParams{
			RoomID:   roomUUID,
			TenantID: tenantUUID,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to list readings by room: %w", err)
		}
	} else {
		readings, err = s.queries.ListMeterReadingsByTenant(ctx, tenantUUID)
		if err != nil {
			return nil, fmt.Errorf("failed to list readings: %w", err)
		}
	}

	result := make([]MeterReadingResponse, 0, len(readings))
	for _, r := range readings {
		result = append(result, toMeterReadingResponse(r))
	}
	return result, nil
}

// GetMeterReadingByID xem chi tiết một phiếu chốt số
func (s *MeterReadingService) GetMeterReadingByID(ctx context.Context, tenantIDStr, readingIDStr string) (*MeterReadingResponse, error) {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	readingUUID, err := utils.StringToUUID(readingIDStr)
	if err != nil {
		return nil, errors.New("invalid reading ID format")
	}

	reading, err := s.queries.GetMeterReadingByID(ctx, sqlc.GetMeterReadingByIDParams{
		ID:       readingUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("meter reading not found")
		}
		return nil, fmt.Errorf("failed to get meter reading: %w", err)
	}

	res := toMeterReadingResponse(reading)
	return &res, nil
}

// DeleteMeterReading xóa phiếu chốt số
func (s *MeterReadingService) DeleteMeterReading(ctx context.Context, tenantIDStr, readingIDStr string) error {
	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return errors.New("invalid tenant ID format")
	}

	readingUUID, err := utils.StringToUUID(readingIDStr)
	if err != nil {
		return errors.New("invalid reading ID format")
	}

	_, err = s.queries.GetMeterReadingByID(ctx, sqlc.GetMeterReadingByIDParams{
		ID:       readingUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("meter reading not found")
		}
		return err
	}

	if err := s.queries.DeleteMeterReading(ctx, sqlc.DeleteMeterReadingParams{
		ID:       readingUUID,
		TenantID: tenantUUID,
	}); err != nil {
		return fmt.Errorf("failed to delete meter reading: %w", err)
	}

	return nil
}
