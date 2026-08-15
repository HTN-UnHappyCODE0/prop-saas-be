# Walkthrough: Khởi tạo Project & Backend Foundation (Golang)

Đã hoàn thành khởi tạo dự án **Prop SaaS Backend Foundation** với Go module chuẩn Git URL, cấu trúc thư mục Clean Architecture, hệ thống Migration, sqlc, JWT middleware và push trực tiếp lên repository GitHub.

---

## 🛠️ Công việc đã thực hiện

### 1. Khởi tạo Go Module & Repositories
- **Go Module**: `github.com/HTN-UnHappyCODE0/prop-saas-be`
- **Git Remote**: `https://github.com/HTN-UnHappyCODE0/prop-saas-be.git`
- Đã thêm các dependencies cốt lõi vào `go.mod`:
  - `github.com/go-chi/chi/v5` (HTTP Router)
  - `github.com/jackc/pgx/v5` (PostgreSQL Driver & Pool)
  - `github.com/golang-jwt/jwt/v5` (Authentication)
  - `github.com/joho/godotenv` (Environment config)
  - `golang.org/x/crypto` (Password hashing)

### 2. Thiết lập Schema Migrations (Goose Format)
Đã tạo 7 file SQL migrations chuẩn trong thư mục `migrations/`:
- `00001_create_tenants.sql`
- `00002_create_users.sql`
- `00003_create_buildings_rooms.sql`
- `00004_create_contracts.sql`
- `00005_create_meter_readings.sql`
- `00006_create_invoices.sql`
- `00007_create_indexes.sql`

### 3. Cấu hình `sqlc` & Query Definition
- Tạo `sqlc.yaml` với package output `pgx/v5`.
- Tạo các file query CRUD nền tảng trong `internal/query/`:
  - `tenants.sql`
  - `users.sql`
  - `buildings.sql`
  - `rooms.sql`
  - `contracts.sql`
  - `meter_readings.sql`
  - `invoices.sql`

### 4. Xây dựng Cấu trúc Source Code Core
- [config.go](file:///d:/project/bad-idea/prop-saas-be/internal/config/config.go): Đọc cấu hình từ `.env` / biến môi trường.
- [db.go](file:///d:/project/bad-idea/prop-saas-be/internal/db/db.go): Quản lý `pgxpool.Pool` kết nối tới PostgreSQL server.
- [auth.go](file:///d:/project/bad-idea/prop-saas-be/internal/middleware/auth.go): Middleware trích xuất JWT token, kiểm tra chữ ký & nạp `user_id`, `tenant_id`, `role` vào `context`.
- [health.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/health.go): Healthcheck handler.
- [main.go](file:///d:/project/bad-idea/prop-saas-be/cmd/api/main.go): Chi router setup, Middleware chaining, Graceful shutdown.

---

## 🧪 Kết quả Kiểm tra (Verification)

1. **Build Check**: `go build ./...` và `go vet ./...` chạy hoàn tất không có lỗi compile hay syntax error.
2. **Git Integration**: Đã commit và push toàn bộ source code lên [GitHub Repository](https://github.com/HTN-UnHappyCODE0/prop-saas-be.git) trên branch `main`.

---

## 📋 Bước tiếp theo

1. Nhập thông tin kết nối Database PostgreSQL server thực tế của bạn vào file `.env` (`DATABASE_URL`).
2. Chạy migration tạo bảng trên Server DB bằng lệnh `make migrate-up` (hoặc chạy trực tiếp các file SQL trong `migrations/`).
