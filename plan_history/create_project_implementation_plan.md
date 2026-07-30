# Kế hoạch Khởi tạo Backend Foundation (Golang)

Thiết lập nền tảng backend Golang cho hệ thống **Prop SaaS** – ứng dụng quản lý nhà trọ đa khách hàng (Multi-tenant). Kế hoạch này bao gồm toàn bộ việc cấu hình thư mục, cài đặt dependencies, khởi tạo database schema, và thiết lập môi trường phát triển.

---

## Thông tin Dự án & Môi trường

- **Go Module Name**: `github.com/HTN-UnHappyCODE0/prop-saas-be`
- **Git Remote Repository**: `https://github.com/HTN-UnHappyCODE0/prop-saas-be.git`
- **Database**: PostgreSQL kết nối tới Server riêng của chủ nhà.

---

## Tech Stack Lựa chọn

| Thành phần | Công nghệ | Lý do |
|---|---|---|
| **Router** | `chi` (`github.com/go-chi/chi/v5`) | Lightweight, idiomatic, tích hợp tốt với `net/http` tiêu chuẩn |
| **Database Driver** | `pgx/v5` + `pgxpool` | High-performance, connection pooling |
| **ORM / Query** | `sqlc` | Generate type-safe Go code từ raw SQL, giữ toàn quyền kiểm soát SQL |
| **Migration** | `goose` | Đơn giản, hỗ trợ SQL thuần, rollback dễ dàng |
| **Auth** | `golang-jwt/jwt/v5` | Chuẩn, không phụ thuộc framework |
| **Config** | `godotenv` + `os` | Load `.env` nhẹ nhàng, không over-engineer |
| **Logging** | `slog` (stdlib) | Built-in Go 1.21+, structured logging |
| **Password Hashing** | `bcrypt` | Chuẩn ngành |

---

## Cấu trúc Thư mục

```text
prop-saas-be/
├── cmd/
│   └── api/
│       └── main.go               # Entry point: wire dependencies & start server
├── internal/
│   ├── config/
│   │   └── config.go             # Đọc & validate biến môi trường
│   ├── db/
│   │   └── db.go                 # Khởi tạo pgxpool connection
│   ├── domain/                   # Business entities (structs)
│   ├── middleware/
│   │   ├── auth.go               # JWT validation, inject tenant_id vào context
│   │   └── tenant.go             # Tenant scoping middleware
│   ├── handler/                  # HTTP handlers
│   │   ├── auth_handler.go
│   │   ├── building_handler.go
│   │   ├── room_handler.go
│   │   ├── contract_handler.go
│   │   ├── meter_handler.go
│   │   ├── invoice_handler.go
│   │   └── health_handler.go
│   ├── service/                  # Business logic
│   └── query/                    # Raw SQL files cho sqlc
├── migrations/                   # SQL migration files (goose)
├── sqlc/                         # Auto-generated code từ sqlc
├── db.md                         # Tài liệu thiết kế database
├── sqlc.yaml                     # Cấu hình sqlc
├── .env.example                  # Mẫu biến môi trường
├── .env                          # Biến môi trường thực (gitignore)
├── .gitignore
├── Makefile                      # Shortcuts: make dev, make migrate-up, make sqlc
└── go.mod / go.sum
```

---

## Các bước Thực hiện Chi tiết

### Phase 1 — Git Setup, Go Module & Dependencies
1. Khởi tạo Git repository (nếu chưa có) và set remote `https://github.com/HTN-UnHappyCODE0/prop-saas-be.git`.
2. Khởi tạo `go mod init github.com/HTN-UnHappyCODE0/prop-saas-be`.
3. Tải các thư viện Go core: `chi/v5`, `pgx/v5`, `golang-jwt/v5`, `godotenv`, `crypto/bcrypt`.
4. Tạo `.gitignore`, `.env.example`, `.env`, `Makefile`, `sqlc.yaml`.

### Phase 2 — Database Migrations (Goose)
Tạo 7 file migration trong `migrations/`:
1. `00001_create_tenants.sql`
2. `00002_create_users.sql`
3. `00003_create_buildings_rooms.sql`
4. `00004_create_contracts.sql`
5. `00005_create_meter_readings.sql`
6. `00006_create_invoices.sql`
7. `00007_create_indexes.sql`

### Phase 3 — SQL Queries & sqlc Generation
1. Định nghĩa raw SQL queries cơ bản trong `internal/query/` cho các bảng.
2. Cấu hình `sqlc.yaml` trỏ vào `migrations/` & `internal/query/`.
3. Chạy `sqlc generate` (hoặc chuẩn bị sẵn lệnh).

### Phase 4 — Configuration & DB Connection Layer
1. Code `internal/config/config.go` đọc biến môi trường (`DATABASE_URL`, `SERVER_PORT`, `JWT_SECRET`).
2. Code `internal/db/db.go` tạo `pgxpool.Pool` kết nối tới PostgreSQL server.

### Phase 5 — Router & Health Check Server
1. Code `cmd/api/main.go` khởi chạy server `chi` router.
2. Route `GET /api/v1/health` trả về trạng thái server.
3. Code Skeleton Middlewares (`AuthMiddleware`, `TenantMiddleware`).

### Phase 6 — Verification & Git Commit/Push
1. `go build ./...` kiểm tra biên dịch.
2. Commit & push code lên GitHub `https://github.com/HTN-UnHappyCODE0/prop-saas-be.git`.

---

## Verification Plan

### Automated Checks
```bash
go build ./...          # Build thành công không có lỗi syntax/type
go vet ./...            # Kiểm tra code quality
```

### Manual Verification
- Chạy thử `cmd/api/main.go`
- `curl http://localhost:8080/api/v1/health` -> trả về JSON `{"status": "ok"}`
- Git commit & push verified trên repository `HTN-UnHappyCODE0/prop-saas-be`
