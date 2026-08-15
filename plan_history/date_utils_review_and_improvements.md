# Đánh giá & Hoàn thiện `internal/utils/date.go`

**Dự án**: Prop SaaS Backend  
**File đánh giá**: `internal/utils/date.go`  
**So sánh với**: `plan_history/phase_4_contracts_implementation_plan.md`  
**Thời gian**: 15/08/2026

---

## 🔍 Đánh giá Chi tiết File `date.go`

### 1. Những điểm bạn đã làm rất tốt ✅
- **Chuẩn Layout của Go**: Bạn đã sử dụng đúng mốc thời gian chuẩn `"2006-01-02"` của Go để format ngày tháng (Go dùng ngày `02`, tháng `01`, năm `2006`).
- **Kiểu dữ liệu**: Dùng đúng `pgtype.Date` của driver `pgx/v5` để tương thích với PostgreSQL.

---

### 2. Hai điểm cần cải thiện để code an toàn & không lỗi ngầm ⚠️

#### Vấn đề 1: Xử lý chuỗi rỗng `""` và giá trị `NULL` (Cực kỳ quan trọng cho `end_date`)
- **Bản chất**: Trong cơ sở dữ liệu, cột `end_date` (ngày kết thúc hợp đồng) là **nullable** (khách có thể thuê dài hạn chưa xác định ngày kết thúc).
- **Lỗi ngầm hiện tại**:
  ```go
  func StringToDate(s string) pgtype.Date {
      t, _ := time.Parse("2006-01-02", s)
      return pgtype.Date{Time: t, Valid: true} // <-- Nếu s = "", time.Parse lỗi, nhưng Valid vẫn = true
  }
  ```
  Nếu client gửi `end_date = ""` (hoặc không gửi), hàm vẫn trả về `Valid: true` với mốc thời gian `0001-01-01`, dẫn đến Database lưu ngày `0001-01-01` thay vì lưu `NULL`!

#### Vấn đề 2: Đồng bộ tên hàm với `contract_service.go`
- Trong file [internal/service/contract_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/contract_service.go#L61), bạn đang gọi:
  `StartDate: utils.DateToTime(contract.StartDate)`
- Nhưng trong `date.go`, bạn đặt tên hàm là `DateToString(...)`.
- 👉 **Khuyên dùng**: Trong DTO `ContractResponse`, nên để `StartDate string` và `EndDate string` (ví dụ `"2026-08-15"`) và dùng `DateToString(...)`. Điều này giúp Frontend (React/Next.js) nhận JSON dạng chuỗi ngày chuẩn `YYYY-MM-DD` dễ hiển thị nhất.

---

## 🛠️ Code đề xuất hoàn chỉnh cho `internal/utils/date.go`

```go
package utils

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// StringToDate chuyển đổi chuỗi "YYYY-MM-DD" sang pgtype.Date.
// Nếu chuỗi rỗng hoặc parse lỗi, trả về pgtype.Date{Valid: false} (tương ứng với NULL trong Database).
func StringToDate(s string) (pgtype.Date, error) {
	if s == "" {
		return pgtype.Date{Valid: false}, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return pgtype.Date{Valid: false}, err
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

// DateToString chuyển đổi pgtype.Date sang chuỗi "YYYY-MM-DD".
// Nếu ngày trong DB là NULL (Valid = false), trả về chuỗi rỗng "".
func DateToString(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format("2006-01-02")
}
```
