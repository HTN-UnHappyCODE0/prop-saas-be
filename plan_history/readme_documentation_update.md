# Báo cáo: Tạo Tài liệu Hướng dẫn Toàn diện `README.md`

**Dự án**: Prop SaaS Backend  
**File**: `README.md` (Thư mục gốc)  
**Thời gian hoàn thành**: 16/08/2026

---

## 📋 Nội dung đã được đúc kết vào `README.md`

1. **Tổng quan Dự án**:
   - Giới thiệu mục tiêu nền tảng SaaS Nhà trọ & Căn hộ cho thuê.
   - Sơ đồ kiến trúc Multi-tenant (Shared Database, Shared Schema, cách `tenant_id` và JWT bảo mật dữ liệu).
2. **Tech Stack & Thư viện**:
   - Bảng tổng hợp công nghệ: Go 1.25, Chi Router, PostgreSQL, pgx/v5, sqlc, goose, JWT, Bcrypt.
3. **Cấu trúc Thư mục Clean Architecture**:
   - Mô tả chi tiết chức năng của từng file/thư mục từ `cmd/`, `internal/` (`config`, `db`, `handler`, `service`, `query`, `utils`, `middleware`), `migrations/`, `sqlc/`, `plan_history/`.
4. **Hướng dẫn Cài đặt & Chạy ứng dụng**:
   - Cài đặt công cụ tiên quyết (Go, Postgres, Goose, Sqlc).
   - Thiết lập cấu hình môi trường `.env`.
   - Chạy lệnh migration cơ sở dữ liệu (`make migrate-up`).
   - Khởi chạy server development (`make dev`).
5. **Danh mục Toàn bộ 29 RESTful API Endpoints**:
   - Authentication (4 APIs)
   - Buildings (5 APIs)
   - Rooms (6 APIs)
   - Contracts (6 APIs)
   - Meter Readings (5 APIs)
   - Invoices Engine (5 APIs)
6. **Bảng tham chiếu lệnh Makefile**.
