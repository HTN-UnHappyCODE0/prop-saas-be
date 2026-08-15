# Hướng dẫn Xử lý Kiểu Dữ liệu Ngày tháng trong DTO và Database

**File liên quan**: `internal/service/contract_service.go` & `internal/utils/date.go`  
**Chủ đề**: Phân biệt 2 chiều chuyển đổi dữ liệu (Request -> DB và DB -> Response)

---

## 🔄 Bản chất 2 Chiều Chuyển đổi Ngày tháng

Trong Go Backend, kiểu Ngày tháng (`DATE`) luôn đi qua 2 chiều ngược nhau:

```mermaid
flowchart LR
    subgraph ChieuVao [1. Chiều VÀO: Khi Tạo Hợp đồng]
        A["Client gửi JSON (string)\n'2026-08-15'"] -->|utils.StringToDate| B["Database (pgtype.Date)"]
    end

    subgraph ChieuRa [2. Chiều RA: Khi Trả về Response]
        C["Database (pgtype.Date)\ncontract.StartDate"] -->|utils.DateToString| D["JSON trả về Client (string)\n'2026-08-15'"]
    end
```

---

## ❌ Lỗi gặp phải ở code hiện tại

1. `contract.StartDate` trong `sqlc.Contract` vốn dĩ **đã là kiểu `pgtype.Date`** rồi.
2. Hàm `utils.StringToDate` nhận đầu vào là `string` để biến thành `pgtype.Date` (dùng cho Chiều Vào).
3. Khi bạn viết `utils.StringToDate(contract.StartDate)` trong hàm `toContractResponse`, Go sẽ báo lỗi vì bạn đang truyền `pgtype.Date` vào một hàm đòi nhận `string`.
4. Ở Chiều Ra (trong `toContractResponse`), hàm đúng cần dùng là **`utils.DateToString(contract.StartDate)`**.

---

## ✅ Code chuẩn cho Structs và Hàm `toContractResponse`

### 1. Sửa DTO: Dùng kiểu `string` thay vì `time.Time`
JSON không có kiểu dữ liệu `Date` thuần túy, nên trong các struct DTO nhận/trả về của Go, ta luôn dùng kiểu `string` (chuỗi dạng `"YYYY-MM-DD"`) để Frontend dễ hiển thị và không bị lỗi múi giờ:

```go
type CreateContractInput struct {
	RoomID        string  `json:"room_id"`
	RenterName    string  `json:"renter_name"`
	RenterPhone   string  `json:"renter_phone"`
	RenterIDCard  string  `json:"renter_id_card"`
	RenterZalo    string  `json:"renter_zalo"`
	DepositAmount float64 `json:"deposit_amount"`
	StartDate     string  `json:"start_date"` // Dùng string ("2026-08-15")
	EndDate       string  `json:"end_date"`   // Dùng string ("2026-08-15")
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
	StartDate     string  `json:"start_date"` // Dùng string
	EndDate       string  `json:"end_date"`   // Dùng string
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
}
```

### 2. Hàm `toContractResponse` viết chuẩn:
```go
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
		StartDate:     utils.DateToString(contract.StartDate), // Chuyển pgtype.Date -> string "YYYY-MM-DD"
		EndDate:       utils.DateToString(contract.EndDate),   // Chuyển pgtype.Date -> string "YYYY-MM-DD"
		Status:        contract.Status.String,
		CreatedAt:     contract.CreatedAt.Time.String(),
	}
}
```
