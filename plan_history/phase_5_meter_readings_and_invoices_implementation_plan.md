# Kế hoạch Triển khai Phase 5: Chốt số Điện/Nước & Tự động Tính Hóa đơn (Invoices Engine)

**Dự án**: Prop SaaS Backend  
**Giai đoạn**: Phase 5 — Chốt số Công tơ & Động cơ Tự động Tính Tiền Hóa đơn  
**Mục tiêu**: Xây dựng quy trình chốt số điện/nước định kỳ (`meter_readings`) và Động cơ tính hóa đơn tháng (`invoices`) kèm dịch vụ linh hoạt `JSONB`.

---

## 1. Bản thiết kế Nghiệp vụ & Luồng Dữ liệu (Business Flow)

Quy trình chốt số và xuất hóa đơn cuối tháng của chủ nhà gồm 2 bước:

```mermaid
sequenceDiagram
    autonumber
    actor Landlord as Chủ nhà (Next.js Admin)
    participant API as Prop SaaS API
    participant DB as PostgreSQL

    Note over Landlord,API: BƯỚC 1: CHỐT SỐ ĐIỆN / NƯỚC
    Landlord->>API: GET /api/v1/meter-readings/latest?room_id=...
    API->>DB: Lấy chỉ số mới tháng trước (làm số cũ tháng này)
    DB-->>API: Trả về {electric_old, water_old}
    API-->>Landlord: Tự động điền số cũ vào Form
    Landlord->>API: POST /api/v1/meter-readings (Nhập số mới)
    API->>DB: Kiểm tra (new >= old) & Lưu vào meter_readings

    Note over Landlord,API: BƯỚC 2: TỰ ĐỘNG XUẤT HÓA ĐƠN
    Landlord->>API: POST /api/v1/invoices/generate (room_id, month, year, other_services)
    Note over API: 1. Lấy hợp đồng active của phòng<br/>2. Lấy phiếu chốt số tháng đó<br/>3. Tính: Tiền điện = Usage * Đơn giá<br/>4. Tính: Tiền nước = Usage * Đơn giá<br/>5. Tính: Tiền dịch vụ khác (Wifi, Rác...) từ JSONB<br/>6. Lưu hóa đơn vào DB
    API->>DB: INSERT INTO invoices
    DB-->>API: Trả về hóa đơn kèm total_amount (Generated Column)
    API-->>Landlord: Trả về Hóa đơn hoàn chỉnh (Sẵn sàng tạo VietQR)
```

---

## 2. Danh sách API dự kiến trong Phase 5

### ⚡ Module Chốt số Điện/Nước (Meter Readings)
| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/meter-readings` | Bearer Token | Ghi nhận chỉ số điện nước tháng mới (Validate `new >= old`) |
| `GET` | `/api/v1/meter-readings` | Bearer Token | Danh sách phiếu chốt số (Lọc theo `?room_id=...`, `?month=...`, `?year=...`) |
| `GET` | `/api/v1/meter-readings/latest` | Bearer Token | Lấy chỉ số chốt gần nhất của 1 phòng (để điền sẵn số cũ) |
| `GET` | `/api/v1/meter-readings/{id}` | Bearer Token | Xem chi tiết 1 phiếu chốt số |
| `DELETE` | `/api/v1/meter-readings/{id}` | Bearer Token | Xóa phiếu chốt số |

### 🧾 Module Hóa đơn (Invoices Engine)
| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/invoices/generate` | Bearer Token | **Động cơ tự động tính tiền & xuất hóa đơn tháng** |
| `GET` | `/api/v1/invoices` | Bearer Token | Danh sách hóa đơn (Lọc `?contract_id=...`, `?month=...`, `?year=...`, `?status=...`) |
| `GET` | `/api/v1/invoices/{id}` | Bearer Token | Chi tiết hóa đơn (kèm chi tiết điện, nước, dịch vụ JSONB) |
| `PATCH` | `/api/v1/invoices/{id}/payment-status` | Bearer Token | Cập nhật trạng thái thanh toán (`unpaid`, `partial`, `paid`) |
| `DELETE` | `/api/v1/invoices/{id}` | Bearer Token | Xóa hóa đơn |

---

## 3. Các bước Triển khai Chi tiết

### 🔹 Bước 1: SQL Queries & sqlc Generation
- Bổ sung các câu truy vấn đầy đủ vào:
  - [internal/query/meter_readings.sql](file:///d:/project/bad-idea/prop-saas-be/internal/query/meter_readings.sql)
  - [internal/query/invoices.sql](file:///d:/project/bad-idea/prop-saas-be/internal/query/invoices.sql)
- Chạy `sqlc generate` để cập nhật [sqlc/](file:///d:/project/bad-idea/prop-saas-be/sqlc).

### 🔹 Bước 2: Tầng Nghiệp vụ (Service Layer)
- Tạo [internal/service/meter_reading_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/meter_reading_service.go):
  - Kiểm tra `electric_new >= electric_old`, `water_new >= water_old`.
  - `GetLatestReadingByRoom`: Lấy chỉ số gần nhất.
- Tạo [internal/service/invoice_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/invoice_service.go):
  - `GenerateInvoice`: Tìm hợp đồng đang thuê ➔ Tìm phiếu chốt số ➔ Tính tiền điện/nước ➔ Tổng hợp dịch vụ khác (JSONB) ➔ Tạo hóa đơn tổng.
  - `UpdatePaymentStatus`: Cập nhật trạng thái thanh toán.

### 🔹 Bước 3: Tầng Giao tiếp HTTP (Handler Layer)
- Tạo [internal/handler/meter_reading.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/meter_reading.go).
- Tạo [internal/handler/invoice.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/invoice.go).

### 🔹 Bước 4: Main Router Wiring & Testing
- Đăng ký các service, handler và routes vào [cmd/api/main.go](file:///d:/project/bad-idea/prop-saas-be/cmd/api/main.go).
- Biên dịch và kiểm thử với `go build ./...` và `go vet ./...`.
