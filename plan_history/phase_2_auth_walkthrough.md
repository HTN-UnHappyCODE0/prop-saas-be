# Walkthrough: Hoàn thành Phase 2 — Module Authentication & User Management

**Dự án**: Prop SaaS Backend  
**Trạng thái**: ✅ Đã triển khai và xác thực thành công (Build & Lint Pass 100%)  
**Thời gian hoàn thành**: 14/08/2026

---

## 1. Các thành phần đã triển khai

### 🔹 Layer 1: Utils (Tiện ích dùng chung)
- [internal/utils/password.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/password.go):
  - `HashPassword`: Mã hóa mật khẩu người dùng bằng `bcrypt` (DefaultCost).
  - `CheckPasswordHash`: So khớp mật khẩu đăng nhập với hash trong database.
- [internal/utils/token.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/token.go):
  - `GenerateToken`: Sinh JWT token với claims (`user_id`, `tenant_id`, `role`) có hạn sử dụng.
- [internal/utils/uuid.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/uuid.go):
  - `UUIDToString`: Chuyển `pgtype.UUID` sang định dạng `8-4-4-4-12`.
  - `StringToUUID`: Chuyển `string` sang `pgtype.UUID`.
  - `StringToText`: Chuyển `string` sang `pgtype.Text`.
- [internal/utils/response.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/response.go):
  - `WriteJSON`: Chuẩn hóa response thành công `{"success": true, "data": ...}`.
  - `WriteError`: Chuẩn hóa response lỗi `{"success": false, "error": ...}`.

---

### 🔹 Layer 2: Service (Nghiệp vụ cốt lõi)
- [internal/service/auth_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/auth_service.go):
  - `Register`: Mở **Database Transaction (`pgx.Tx`)** -> Tạo bản ghi `tenants` -> Băm mật khẩu `bcrypt` -> Tạo bản ghi `users` với `role = 'owner'` -> `tx.Commit()` -> Sinh JWT Token.
  - `Login`: Tìm kiếm user bằng email -> Kiểm tra hash mật khẩu -> Lấy thông tin tenant -> Sinh JWT Token.
  - `GetMe`: Lấy thông tin chi tiết user và tenant hiện tại từ Context.

---

### 🔹 Layer 3: Handler (Giao tiếp HTTP)
- [internal/handler/auth.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/auth.go):
  - `Register`: Handler `POST /api/v1/auth/register` (Validation đầu vào, trả về status 201 Created).
  - `Login`: Handler `POST /api/v1/auth/login` (Validation đầu vào, trả về status 200 OK).
  - `Me`: Handler `GET /api/v1/auth/me` (Lấy `user_id` và `tenant_id` từ Context qua middleware, trả về status 200 OK).

---

### 🔹 Layer 4: Main Router Wiring
- [cmd/api/main.go](file:///d:/project/bad-idea/prop-saas-be/cmd/api/main.go):
  - Khởi tạo `AuthService` và `AuthHandler`.
  - Đăng ký Public Routes: `/api/v1/auth/register`, `/api/v1/auth/login`.
  - Đăng ký Protected Route: `/api/v1/auth/me` dưới `middleware.AuthMiddleware`.

---

## 2. Kết quả Kiểm thử Mã nguồn (Verification Results)

1. **Compiler Check**: `go build ./...` -> **Passed** (Mã nguồn biên dịch thành công, không có lỗi kiểu dữ liệu).
2. **Linter / Vet Check**: `go vet ./...` -> **Passed** (Không có cảnh báo vi phạm chuẩn code Go).

---

## 3. Danh sách Endpoint Hiện tại

| Method | Endpoint | Quyền truy cập | Mô tả |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/health` | Public | Kiểm tra trạng thái server |
| `POST` | `/api/v1/auth/register` | Public | Đăng ký chủ nhà mới (Tạo Tenant + User Owner) |
| `POST` | `/api/v1/auth/login` | Public | Đăng nhập tài khoản, lấy JWT Token |
| `GET` | `/api/v1/auth/me` | Protected (`Bearer <Token>`) | Lấy thông tin hồ sơ người dùng & Tenant hiện tại |
