# 🏢 Prop SaaS Backend

> **Hệ thống Backend RESTful API Quản lý Nhà trọ & Căn hộ cho thuê đa khách hàng (Multi-tenant SaaS) viết bằng Golang.**

[![Go Version](https://img.shields.io/badge/Go-1.25.6-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Router](https://img.shields.io/badge/Router-Chi%20v5-blue)](https://github.com/go-chi/chi)
[![Database](https://img.shields.io/badge/Database-PostgreSQL-336791?logo=postgresql)](https://www.postgresql.org/)
[![ORM/Query](https://img.shields.io/badge/Query-sqlc-black)](https://sqlc.dev/)
[![Auth](https://img.shields.io/badge/Auth-JWT%20%2B%20Bcrypt-orange)](https://jwt.io/)

---

## 🌟 Tổng quan Kiến trúc

Hệ thống được thiết kế theo mô hình **Multi-tenant: Shared Database, Shared Schema**:
* Tất cả dữ liệu của các chủ nhà (Tenant) dùng chung một cơ sở dữ liệu PostgreSQL nhưng được phân lập dữ liệu chặt chẽ thông qua cột `tenant_id` trên mọi bảng.
* **Bảo mật**: JWT Token chứa sẵn `tenant_id`, `user_id` và `role`. Middleware tự động bóc tách và nạp vào Go Context, giúp các câu truy vấn lọc dữ liệu ngay tại bộ nhớ RAM mà không cần query lại DB.
* **Database Transactions (`pgx.Tx`)**: Đảm bảo tính toàn vẹn dữ liệu cho các nghiệp vụ phức tạp (Đăng ký Tenant kèm Owner, Tạo hợp đồng tự động chuyển phòng sang `occupied`, Hủy hợp đồng tự động trả phòng về `vacant`).

```mermaid
flowchart TD
    Client[Client / Frontend / Postman] --> Router[Chi Router]
    Router --> AuthMW[Auth Middleware - Verify JWT]
    AuthMW --> Handler[Handler Layer - HTTP Parsing & Validation]
    Handler --> Service[Service Layer - Business Logic & Tx]
    Service --> SQLC[SQLC - Type-Safe Query Execution]
    SQLC --> DB[(PostgreSQL Database)]
```

---

## 🛠️ Tech Stack

| Thành phần | Công nghệ / Thư viện | Mục đích |
| :--- | :--- | :--- |
| **Ngôn ngữ** | Go 1.25+ | Hiệu năng cao, tiết kiệm tài nguyên |
| **HTTP Router** | `github.com/go-chi/chi/v5` | Lightweight, chuẩn `net/http` |
| **Database Driver** | `github.com/jackc/pgx/v5` + `pgxpool` | High-performance Connection Pooling |
| **SQL Type-safe Generator** | `sqlc` | Sinh mã nguồn Go type-safe từ raw SQL thuần |
| **Migration** | `goose` | Quản lý phiên bản Schema database |
| **Authentication** | `golang-jwt/jwt/v5` | JSON Web Token xác thực phân quyền |
| **Mã hóa mật khẩu** | `golang.org/x/crypto/bcrypt` | Băm mật khẩu an toàn với Salt ngẫu nhiên |
| **Cấu hình & Log** | `godotenv`, `log/slog` | Đọc `.env` và Structured JSON Logging |

---

## 📁 Cấu trúc Thư mục Dự án

```text
prop-saas-be/
├── cmd/
│   └── api/
│       └── main.go                 # Entry point: Khởi tạo pool, services, handlers & router
├── internal/
│   ├── config/
│   │   └── config.go               # Đọc và validate biến môi trường (.env)
│   ├── db/
│   │   └── db.go                   # Quản lý pgxpool kết nối PostgreSQL
│   ├── handler/                    # Tầng giao tiếp HTTP (Parsing, Validation)
│   │   ├── auth.go                 # Register, Login, Me
│   │   ├── building.go             # CRUD Tòa nhà
│   │   ├── contract.go             # CRUD & Terminate Hợp đồng
│   │   ├── health.go               # Healthcheck API
│   │   ├── invoice.go              # Generate & Quản lý Hóa đơn
│   │   ├── meter_reading.go        # Chốt số điện nước
│   │   └── room.go                 # CRUD Phòng trọ
│   ├── middleware/
│   │   └── auth.go                 # JWT Middleware xác thực và nạp context
│   ├── query/                      # Raw SQL queries cho sqlc
│   │   ├── buildings.sql
│   │   ├── contracts.sql
│   │   ├── invoices.sql
│   │   ├── meter_readings.sql
│   │   ├── rooms.sql
│   │   ├── tenants.sql
│   │   └── users.sql
│   ├── service/                    # Tầng xử lý nghiệp vụ cốt lõi (Business Logic & Transactions)
│   │   ├── auth_service.go
│   │   ├── building_service.go
│   │   ├── contract_service.go
│   │   ├── invoice_service.go
│   │   ├── meter_reading_service.go
│   │   └── room_service.go
│   └── utils/                      # Tiện ích dùng chung (Password, JWT, Response, Date, Numeric, UUID)
│       ├── date.go
│       ├── numeric.go
│       ├── password.go
│       ├── response.go
│       ├── token.go
│       └── uuid.go
├── migrations/                     # 7 file Migration chuẩn Goose
│   ├── 00001_create_tenants.sql
│   ├── 00002_create_users.sql
│   ├── 00003_create_buildings_rooms.sql
│   ├── 00004_create_contracts.sql
│   ├── 00005_create_meter_readings.sql
│   ├── 00006_create_invoices.sql
│   └── 00007_create_indexes.sql
├── plan_history/                   # Tài liệu thiết kế và lộ trình chi tiết từng phase
├── sqlc/                           # Code Go tự động sinh ra bởi sqlc (Do not edit directly)
├── .env.example                    # Mẫu cấu hình môi trường
├── Makefile                        # Phím tắt các lệnh build, run, migrate, sqlc
└── go.mod / go.sum
```

---

## 🚀 Hướng dẫn Cài đặt & Chạy ứng dụng

### 1. Yêu cầu Tiên quyết (Prerequisites)
* **Go**: Version 1.22 trở lên.
* **PostgreSQL**: Version 14 trở lên.
* **Goose**: Để chạy migrations (`go install github.com/pressly/goose/v3/cmd/goose@latest`).
* **SQLC** *(Tùy chọn khi sửa query)*: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`.

---

### 2. Cấu hình Môi trường
Tạo file `.env` từ `.env.example`:
```bash
cp .env.example .env
```

Chỉnh sửa thông tin trong file `.env`:
```env
SERVER_PORT=8080
ENVIRONMENT=development

# Kết nối cơ sở dữ liệu PostgreSQL
DATABASE_URL=postgres://postgres:password@localhost:5432/prop_saas_db?sslmode=disable
DB_MAX_CONNS=25
DB_MIN_CONNS=5

# Cấu hình JWT Token
JWT_SECRET=your-super-secret-key-change-it-in-production
JWT_EXPIRE_HOURS=24
```

---

### 3. Chạy Migration Database
```bash
# Chạy migration tạo 7 bảng và indexes trên PostgreSQL
make migrate-up

# Hoặc dùng trực tiếp goose:
goose -dir migrations postgres "postgres://postgres:password@localhost:5432/prop_saas_db?sslmode=disable" up
```

---

### 4. Khởi chạy Server (Chế độ Local)
```bash
# Chạy ở chế độ development
make dev

# Hoặc build binary:
make build
make run
```
Server sẽ chạy mặc định tại địa chỉ: `http://localhost:8080`

---

### 🐳 5. Khởi chạy trọn gói bằng Docker Compose (Khuyên dùng)
Toàn bộ CSDL PostgreSQL 16, công cụ Migration và Go Backend sẽ được tự động khởi tạo và chạy ngầm chỉ bằng 1 câu lệnh:
```bash
# Khởi động cụm 3 container (Postgres + Migration + Go API)
make docker-up

# Xem log server API
make docker-logs

# Dừng và gỡ cụm container
make docker-down
```

---

## 📚 Danh mục RESTful API Endpoints

Mọi API được bảo vệ yêu cầu Header:  
`Authorization: Bearer <JWT_TOKEN>`

### 1. Hệ thống & Xác thực (Authentication)
| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/health` | Public | Kiểm tra trạng thái máy chủ |
| `POST` | `/api/v1/auth/register` | Public | Đăng ký Tenant mới + Tài khoản Owner |
| `POST` | `/api/v1/auth/login` | Public | Đăng nhập tài khoản, nhận JWT Token |
| `GET` | `/api/v1/auth/me` | Protected | Lấy thông tin tài khoản & Tenant hiện tại |

---

### 2. Quản lý Tòa nhà (Buildings)
| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/buildings` | Protected | Tạo tòa nhà mới |
| `GET` | `/api/v1/buildings` | Protected | Lấy danh sách tất cả tòa nhà của chủ nhà |
| `GET` | `/api/v1/buildings/{id}` | Protected | Xem chi tiết 1 tòa nhà |
| `PUT` | `/api/v1/buildings/{id}` | Protected | Cập nhật thông tin tòa nhà (tên, địa chỉ, tọa độ) |
| `DELETE` | `/api/v1/buildings/{id}` | Protected | Xóa tòa nhà |

---

### 3. Quản lý Phòng trọ (Rooms)
| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/rooms` | Protected | Tạo phòng mới thuộc một tòa nhà |
| `GET` | `/api/v1/rooms` | Protected | Lấy danh sách phòng (hỗ trợ lọc `?building_id=...`) |
| `GET` | `/api/v1/rooms/{id}` | Protected | Xem chi tiết 1 phòng |
| `PUT` | `/api/v1/rooms/{id}` | Protected | Cập nhật thông tin phòng (số phòng, giá gốc, trạng thái) |
| `PATCH` | `/api/v1/rooms/{id}/status` | Protected | Cập nhật nhanh trạng thái (`vacant`, `occupied`, `maintenance`) |
| `DELETE` | `/api/v1/rooms/{id}` | Protected | Xóa phòng |

---

### 4. Quản lý Hợp đồng & Khách thuê (Contracts)
| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/contracts` | Protected | Ký hợp đồng mới (*Tự động đổi phòng sang `occupied`*) |
| `GET` | `/api/v1/contracts` | Protected | Danh sách hợp đồng (hỗ trợ lọc `?room_id=...`) |
| `GET` | `/api/v1/contracts/{id}` | Protected | Xem chi tiết 1 hợp đồng |
| `PUT` | `/api/v1/contracts/{id}` | Protected | Cập nhật thông tin khách thuê (CCCD, Zalo, cọc...) |
| `POST` | `/api/v1/contracts/{id}/terminate` | Protected | Chấm dứt hợp đồng (*Tự động trả phòng về `vacant`*) |
| `DELETE` | `/api/v1/contracts/{id}` | Protected | Xóa hợp đồng |

---

### 5. Chốt số Điện/Nước (Meter Readings)
| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/meter-readings` | Protected | Chốt số điện nước tháng mới (Validate `new >= old`) |
| `GET` | `/api/v1/meter-readings/latest` | Protected | Lấy chỉ số gần nhất của phòng để điền sẵn số cũ |
| `GET` | `/api/v1/meter-readings` | Protected | Danh sách phiếu chốt số (hỗ trợ lọc `?room_id=...`) |
| `GET` | `/api/v1/meter-readings/{id}` | Protected | Chi tiết 1 phiếu chốt số |
| `DELETE` | `/api/v1/meter-readings/{id}` | Protected | Xóa phiếu chốt số |

---

### 6. Động cơ Hóa đơn (Invoices Engine)
| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/invoices/generate` | Protected | **Tự động tính tiền điện + nước + dịch vụ và xuất hóa đơn** |
| `GET` | `/api/v1/invoices` | Protected | Danh sách hóa đơn (hỗ trợ lọc `?contract_id=...`) |
| `GET` | `/api/v1/invoices/{id}` | Protected | Chi tiết hóa đơn (kèm chi tiết điện, nước, dịch vụ JSONB) |
| `GET` | `/api/v1/invoices/{id}/qr` | Protected | **Lấy mã VietQR động & thông tin chuyển khoản chuẩn NAPAS247** |
| `PATCH` | `/api/v1/invoices/{id}/payment-status` | Protected | Cập nhật trạng thái thanh toán (`unpaid`, `partial`, `paid`) |
| `DELETE` | `/api/v1/invoices/{id}` | Protected | Xóa hóa đơn |

---

### 7. Thanh toán Tự động (Payment Webhooks)
| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/webhooks/payment` | Public / Webhook | Webhook tiếp nhận biến động số dư ngân hàng (SePay/PayOS) để tự động gạch nợ (`paid`) |

---

## 🧰 Makefile Commands

```bash
make dev           # Chạy server ở chế độ dev
make build         # Biên dịch mã nguồn ra thư mục bin/
make run           # Chạy file binary đã build
make test          # Chạy toàn bộ Unit/Integration tests
make sqlc          # Sinh lại code Go từ thư mục internal/query/
make migrate-up    # Chạy migrations lên Database
make migrate-down  # Rollback migration gần nhất
```

---

## 📜 Giấy phép & Tác giả
* **Tác giả**: [HTN-UnHappyCODE0](https://github.com/HTN-UnHappyCODE0)
* **Dự án**: Prop SaaS Backend
