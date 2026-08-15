# Walkthrough: Hoàn thành Phase 5 — Chốt số Điện/Nước & Tự động Tính Hóa đơn

**Dự án**: Prop SaaS Backend  
**Trạng thái**: ✅ Đã triển khai và xác thực thành công (Build & Vet Pass 100%)  
**Thời gian hoàn thành**: 15/08/2026

---

## 1. Các thành phần đã triển khai trong Phase 5

### 🔹 Layer 1: Data Access (SQL Queries & SQLC)
- [internal/query/meter_readings.sql](file:///d:/project/bad-idea/prop-saas-be/internal/query/meter_readings.sql):
  - `CreateMeterReading`: Ghi nhận chỉ số điện nước.
  - `GetLatestMeterReadingByRoom`: Lấy chỉ số gần nhất để tự động gợi ý số cũ cho chủ nhà.
  - `GetMeterReadingByRoomAndMonth`: Tra cứu phiếu chốt số của phòng theo tháng/năm.
  - `ListMeterReadingsByTenant`, `ListMeterReadingsByRoom`, `DeleteMeterReading`.
- [internal/query/invoices.sql](file:///d:/project/bad-idea/prop-saas-be/internal/query/invoices.sql):
  - `CreateInvoice`: Tạo hóa đơn mới.
  - `GetInvoiceByID`: Xem chi tiết hóa đơn.
  - `ListInvoicesByTenant`, `ListInvoicesByContract`.
  - `UpdateInvoicePaymentStatus`: Cập nhật trạng thái thanh toán (`unpaid`, `partial`, `paid`).
  - `DeleteInvoice`: Xóa hóa đơn.
- [sqlc/](file:///d:/project/bad-idea/prop-saas-be/sqlc): Tự động sinh code Go type-safe qua `sqlc generate`.

---

### 🔹 Layer 2: Service (Nghiệp vụ cốt lõi)
- [internal/service/meter_reading_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/meter_reading_service.go):
  - `CreateMeterReading`: Validate `electric_new >= electric_old`, `water_new >= water_old`, kiểm tra phòng thuộc tenant, chống chốt trùng tháng.
  - `GetLatestReadingByRoom`: Trả về chỉ số chốt gần nhất để frontend tự động điền số cũ.
  - `ListMeterReadings`, `GetMeterReadingByID`, `DeleteMeterReading`.
- [internal/service/invoice_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/invoice_service.go):
  - `GenerateInvoice` (**Động cơ tính tiền**):
    1. Tìm hợp đồng `active` của phòng ➔ Lấy tiền phòng `room_charge`.
    2. Tìm phiếu chốt số tháng đó ➔ Tính tiền điện `(electric_new - electric_old) * price` và tiền nước `(water_new - water_old) * price`.
    3. Tổng hợp chi phí dịch vụ khác (Wifi, Rác...) lưu vào cột `JSONB`.
    4. PostgreSQL tự động tính `total_amount` (`GENERATED ALWAYS AS`).
  - `ListInvoices`, `GetInvoiceByID`, `UpdatePaymentStatus`, `DeleteInvoice`.

---

### 🔹 Layer 3: Handler (Tiếp nhận HTTP Request)
- [internal/handler/meter_reading.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/meter_reading.go):
  - `Create`, `Latest` (`GET /api/v1/meter-readings/latest?room_id=...`), `List`, `GetByID`, `Delete`.
- [internal/handler/invoice.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/invoice.go):
  - `Generate` (`POST /api/v1/invoices/generate`), `List`, `GetByID`, `UpdatePaymentStatus`, `Delete`.

---

### 🔹 Layer 4: Main Router Wiring
- [cmd/api/main.go](file:///d:/project/bad-idea/prop-saas-be/cmd/api/main.go): Đăng ký 9 endpoints của Phase 5 vào nhóm Protected V1 (`AuthMiddleware`).

---

## 2. Danh sách 9 Endpoint mới của Phase 5

| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/meter-readings` | Bearer Token | Chốt số điện nước tháng mới (Validate `new >= old`) |
| `GET` | `/api/v1/meter-readings/latest` | Bearer Token | Lấy chỉ số gần nhất của phòng để điền sẵn số cũ |
| `GET` | `/api/v1/meter-readings` | Bearer Token | Danh sách phiếu chốt số (Lọc `?room_id=...`) |
| `GET` | `/api/v1/meter-readings/{id}` | Bearer Token | Chi tiết phiếu chốt số |
| `DELETE` | `/api/v1/meter-readings/{id}` | Bearer Token | Xóa phiếu chốt số |
| `POST` | `/api/v1/invoices/generate` | Bearer Token | **Động cơ tự động tính tiền & xuất hóa đơn tháng** |
| `GET` | `/api/v1/invoices` | Bearer Token | Danh sách hóa đơn (Lọc `?contract_id=...`) |
| `GET` | `/api/v1/invoices/{id}` | Bearer Token | Chi tiết hóa đơn (kèm chi tiết điện, nước, dịch vụ JSONB) |
| `PATCH` | `/api/v1/invoices/{id}/payment-status` | Bearer Token | Cập nhật trạng thái thanh toán (`unpaid`, `partial`, `paid`) |
| `DELETE` | `/api/v1/invoices/{id}` | Bearer Token | Xóa hóa đơn |

---

## 3. Kết quả Kiểm thử (Verification)
- `go build ./...` ➔ **PASSED (100%)**
- `go vet ./...` ➔ **PASSED (100%)**
