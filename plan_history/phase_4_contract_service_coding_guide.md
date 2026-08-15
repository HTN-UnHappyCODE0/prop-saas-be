# Hướng dẫn Tự Code: Tầng Nghiệp vụ `contract_service.go` (Phase 4)

**Mục tiêu**: Tự tay viết file `internal/service/contract_service.go` xử lý logic Hợp đồng thuê và tính năng đồng bộ tự động trạng thái phòng (`vacant` <-> `occupied`) bằng Database Transaction.

---

## 🏗️ Cấu trúc Tổng thể của `contract_service.go`

File này sẽ gồm 4 phần chính theo thứ tự từ trên xuống:
1. **Khai báo Struct & Hàm khởi tạo (`NewContractService`)**
2. **Khai báo các DTO (Data Transfer Objects)**: Input, Response và hàm chuyển đổi helper `toContractResponse`.
3. **Hai hàm quan trọng nhất (Dùng Transaction `pgx.Tx`)**: `CreateContract` và `TerminateContract`.
4. **Các hàm CRUD cơ bản**: `ListContracts`, `GetContractByID`, `UpdateContract`, `DeleteContract`.

---

## 📝 Chi tiết Từng Phần Cần Code

---

### Phần 1: Khai báo Struct & Constructor
```go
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
	pool    *pgxpool.Pool    // Bắt buộc có pool để mở Transaction (tx)
	queries *sqlc.Queries
}

func NewContractService(pool *pgxpool.Pool) *ContractService {
	return &ContractService{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}
```

---

### Phần 2: Khai báo DTOs & Helper chuyển đổi
```go
type CreateContractInput struct {
	RoomID        string  `json:"room_id"`
	RenterName    string  `json:"renter_name"`
	RenterPhone   string  `json:"renter_phone"`
	RenterIDCard  string  `json:"renter_id_card"`
	RenterZalo    string  `json:"renter_zalo"`
	DepositAmount float64 `json:"deposit_amount"`
	StartDate     string  `json:"start_date"` // Định dạng: "YYYY-MM-DD"
	EndDate       string  `json:"end_date"`   // Định dạng: "YYYY-MM-DD"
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

func toContractResponse(c sqlc.Contract) ContractResponse {
	return ContractResponse{
		ID:            utils.UUIDToString(c.ID),
		TenantID:      utils.UUIDToString(c.TenantID),
		RoomID:        utils.UUIDToString(c.RoomID),
		RenterName:    c.RenterName,
		RenterPhone:   c.RenterPhone,
		RenterIDCard:  c.RenterIDCard.String,
		RenterZalo:    c.RenterZalo.String,
		DepositAmount: utils.NumericToFloat64(c.DepositAmount),
		StartDate:     utils.DateToString(c.StartDate),
		EndDate:       utils.DateToString(c.EndDate),
		Status:        c.Status.String,
		CreatedAt:     c.CreatedAt.Time.String(),
	}
}
```

---

### Phần 3: Hai Hàm Nghiệp vụ Cốt lõi (Dùng Transaction)

#### 1. Hàm `CreateContract` (Tạo hợp đồng ➔ Đổi phòng sang `occupied`)
**Các bước tư duy cần code**:
1. Chuyển đổi `tenantIDStr` và `input.RoomID` sang `pgtype.UUID` bằng `utils.StringToUUID(...)`.
2. Mở Transaction: `tx, err := s.pool.Begin(ctx)`. Thêm `defer tx.Rollback(ctx)`.
3. Gắn Transaction vào sqlc queries: `qtx := s.queries.WithTx(tx)`.
4. **Kiểm tra phòng**:
   - Gọi `room, err := qtx.GetRoomByID(ctx, sqlc.GetRoomByIDParams{ID: roomUUID, TenantID: tenantUUID})`.
   - Nếu lỗi hoặc không tìm thấy ➔ Báo lỗi `room not found`.
   - Nếu `room.Status.String != "vacant"` ➔ Báo lỗi `phòng không ở trạng thái trống, không thể tạo hợp đồng mới`.
5. **Tạo hợp đồng**:
   - Gọi `contract, err := qtx.CreateContract(ctx, sqlc.CreateContractParams{ ... })`.
   - Lưu ý: Dùng `utils.Float64ToNumeric` cho `DepositAmount`, `utils.StringToDate` cho ngày tháng, và `Status: utils.StringToText("active")`.
6. **Đổi trạng thái phòng**:
   - Gọi `_, err = qtx.UpdateRoomStatus(ctx, sqlc.UpdateRoomStatusParams{ ID: roomUUID, TenantID: tenantUUID, Status: utils.StringToText("occupied") })`.
7. **Commit Transaction**:
   - `if err := tx.Commit(ctx); err != nil { return nil, err }`.
8. Chuyển sang Response: `res := toContractResponse(contract)` và trả về `&res, nil`.

---

#### 2. Hàm `TerminateContract` (Chấm dứt hợp đồng ➔ Trả phòng về `vacant`)
**Các bước tư duy cần code**:
1. Chuyển `tenantIDStr` và `contractIDStr` sang `pgtype.UUID`.
2. Mở Transaction: `tx, err := s.pool.Begin(ctx)`. Thêm `defer tx.Rollback(ctx)`.
3. Gắn Transaction vào sqlc queries: `qtx := s.queries.WithTx(tx)`.
4. **Lấy hợp đồng hiện tại**:
   - `contract, err := qtx.GetContractByID(ctx, sqlc.GetContractByIDParams{ID: contractUUID, TenantID: tenantUUID})`.
   - Nếu `contract.Status.String == "terminated"` ➔ Báo lỗi `hợp đồng đã được chấm dứt trước đó`.
5. **Cập nhật status hợp đồng**:
   - Gọi `updatedContract, err := qtx.TerminateContract(ctx, sqlc.TerminateContractParams{ ID: contractUUID, TenantID: tenantUUID, Status: utils.StringToText("terminated") })`.
6. **Trả phòng về trạng thái trống (`vacant`)**:
   - Gọi `_, err = qtx.UpdateRoomStatus(ctx, sqlc.UpdateRoomStatusParams{ ID: contract.RoomID, TenantID: tenantUUID, Status: utils.StringToText("vacant") })`.
7. **Commit Transaction**:
   - `if err := tx.Commit(ctx); err != nil { return nil, err }`.
8. Return `toContractResponse(updatedContract)`.

---

### Phần 4: Các Hàm CRUD Thông Thường

1. **`ListContracts(ctx, tenantIDStr, roomIDStr string) ([]ContractResponse, error)`**:
   - Nếu `roomIDStr != ""` ➔ Gọi `s.queries.ListContractsByRoom(...)`.
   - Nếu không có `roomIDStr` ➔ Gọi `s.queries.ListContractsByTenant(...)`.
   - Dùng vòng lặp `for _, c := range contracts` chuyển sang slice `[]ContractResponse`.
2. **`GetContractByID(ctx, tenantIDStr, contractIDStr string) (*ContractResponse, error)`**:
   - Gọi `s.queries.GetContractByID(...)`.
3. **`UpdateContract(ctx, tenantIDStr, contractIDStr string, input UpdateContractInput) (*ContractResponse, error)`**:
   - Gọi `s.queries.UpdateContract(...)`.
4. **`DeleteContract(ctx, tenantIDStr, contractIDStr string) error`**:
   - Kiểm tra hợp đồng có tồn tại trước khi gọi `s.queries.DeleteContract(...)`.
