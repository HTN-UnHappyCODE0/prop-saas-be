# Tổng quan Dự án & Lộ trình Phát triển (Prop SaaS Backend)

**Dự án**: Prop SaaS Backend (`github.com/HTN-UnHappyCODE0/prop-saas-be`)  
**Mục đích**: Hệ thống API quản lý phòng trọ / căn hộ cho thuê đa khách hàng (Multi-tenant SaaS).  
**Thời gian cập nhật**: 14/08/2026

---

## 1. Kiến trúc & Công nghệ (Tech Stack)

- **Ngôn ngữ**: Go 1.25.6
- **Routing**: `go-chi/chi/v5`
- **Database Driver**: `pgx/v5` + `pgxpool` (PostgreSQL Connection Pooling)
- **Data Access Layer**: `sqlc` (Type-safe SQL query generator)
- **Database Migration**: `goose`
- **Xác thực**: JWT (`golang-jwt/jwt/v5`)
- **Kiến trúc Multi-tenant**: **Shared Database, Shared Schema** – Phân tách dữ liệu giữa các chủ nhà (tenant) bằng `tenant_id` trên mọi bảng nghiệp vụ.

---

## 2. Trạng thái Hiện tại (Current Status)

### ✅ Đã hoàn thành (Phase 1: Foundation & Database Layer)
1. **Migrations (7 files)**:
   - `00001_create_tenants.sql` (Bảng tenants - Gói dịch vụ)
   - `00002_create_users.sql` (Bảng users - Phân quyền owner/manager/staff)
   - `00003_create_buildings_rooms.sql` (Bảng buildings, rooms)
   - `00004_create_contracts.sql` (Bảng contracts - CCCD, cọc, thời hạn)
   - `00005_create_meter_readings.sql` (Bảng meter_readings - Chốt số điện/nước)
   - `00006_create_invoices.sql` (Bảng invoices - Chi phí phòng, điện, nước, dịch vụ JSONB)
   - `00007_create_indexes.sql` (Tối ưu index cho `tenant_id`)
2. **SQL Queries & sqlc code generation**:
   - Đã sinh các model struct và querier trong `sqlc/`.
3. **Core Backend Engine**:
   - `internal/config`: Đọc cấu hình từ `.env` / biến môi trường.
   - `internal/db`: Quản lý pool kết nối PostgreSQL.
   - `internal/middleware/auth.go`: Bóc tách và xác thực JWT token, đưa `user_id`, `tenant_id`, `role` vào Go Context.
   - `internal/handler/health.go`: API Health Check (`GET /api/v1/health`).
   - `cmd/api/main.go`: Chi router, middleware chain, graceful shutdown.

---

## 3. Lộ trình Triển khai Tiếp theo (Roadmap)

```mermaid
flowchart TD
    P2[Phase 2: Authentication & User Management] --> P3[Phase 3: Buildings & Rooms Management]
    P3 --> P4[Phase 4: Contracts & Renters Management]
    P4 --> P5[Phase 5: Meter Readings & Invoices Engine]
    P5 --> P6[Phase 6: VietQR Integration & Payment Tracking]
```

### 🔹 Phase 2: Authentication & Phân quyền (Ưu tiên số 1)
- [ ] Thư viện mã hóa mật khẩu (`golang.org/x/crypto/bcrypt`).
- [ ] Handler & Service: `POST /api/v1/auth/register` (Tạo Tenant mới + Tài khoản Owner đầu tiên trong 1 transaction).
- [ ] Handler & Service: `POST /api/v1/auth/login` (Xác thực email/password, tạo JWT chứa `user_id`, `tenant_id`, `role`).
- [ ] Handler: `GET /api/v1/auth/me` (Lấy thông tin profile người dùng đang đăng nhập).

### 🔹 Phase 3: Quản lý Tòa nhà (Buildings) & Phòng (Rooms)
- [ ] CRUD Tòa nhà: `POST/GET/PUT/DELETE /api/v1/buildings`.
- [ ] CRUD Phòng trọ: `POST/GET/PUT/DELETE /api/v1/rooms`.
- [ ] Kiểm tra ràng buộc gói cước (ví dụ gói `basic` giới hạn số phòng).
- [ ] Cập nhật trạng thái phòng (`vacant`, `occupied`, `maintenance`).

### 🔹 Phase 4: Quản lý Hợp đồng & Khách thuê (Contracts)
- [ ] Tạo hợp đồng thuê mới (`POST /api/v1/contracts`), tự động chuyển trạng thái phòng sang `occupied`.
- [ ] Quản lý thông tin tạm trú (CCCD, Zalo, SĐT người thuê).
- [ ] Kết thúc hợp đồng (`status = terminated`), tự động trả trạng thái phòng về `vacant`.

### 🔹 Phase 5: Chốt số Điện/Nước & Tự động Tính Hóa đơn (Invoices Engine)
- [ ] API Ghi chỉ số công tơ: `POST /api/v1/meter-readings` (Kiểm tra `electric_new >= electric_old`, `water_new >= water_old`).
- [ ] API Tạo hóa đơn tháng: `POST /api/v1/invoices` (Tự động tính: Tiền phòng + Tiền điện + Tiền nước + Dịch vụ khác trong JSONB).
- [ ] Cập nhật trạng thái thanh toán hóa đơn (`unpaid`, `partial`, `paid`).

### 🔹 Phase 6: Tích hợp VietQR & Triển khai
- [ ] API sinh chuỗi / ảnh VietQR động theo số tiền hóa đơn và nội dung chuyển khoản mã phòng.
- [ ] Dockerfile & Docker Compose cho backend + Postgres.
- [ ] CI/CD pipeline & triển khai production.
