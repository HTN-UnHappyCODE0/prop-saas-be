# Hướng dẫn Đọc & Tracing Code: Module Authentication từ Đầu đến Cuối

**Mục tiêu**: Nắm trọn vẹn luồng di chuyển của dữ liệu từ khi một Request được gửi tới máy chủ cho đến khi Database lưu dữ liệu và trả kết quả về cho người dùng.

---

## 🗺️ Bản đồ Đọc Code theo Luồng Request (Top-Down Approach)

Để đọc hiểu một dự án Go Backend, cách tiếp cận chuẩn và tự nhiên nhất là **đi theo hành trình của 1 HTTP Request** (Top-Down):

```mermaid
flowchart TD
    Step1["1. cmd/api/main.go\n(Điểm xuất phát: Khởi chạy Server & Gắn Route)"]
    --> Step2["2. internal/handler/auth.go\n(Cửa ngõ HTTP: Parse JSON, Validate dữ liệu)"]
    --> Step3["3. internal/service/auth_service.go\n(Trái tim Nghiệp vụ: Transaction, Bcrypt, Sinh Token)"]
    --> Step4["4. sqlc/ & migrations/\n(Lưu trữ Dữ liệu: Truy vấn PostgreSQL Type-safe)"]
    --> Step5["5. internal/utils/\n(Công cụ bổ trợ: Password, Token, Response, UUID)"]
    --> Step6["6. internal/middleware/auth.go\n(Bảo vệ API: Kiểm tra JWT cho các Route bí mật)"]
```

---

## 📖 Chi tiết Thứ tự Đọc từng File và Mục đích

### 📍 Bước 1: Đọc [cmd/api/main.go](file:///d:/project/bad-idea/prop-saas-be/cmd/api/main.go#L47-L74) (Tổng quan kiến trúc)
- **Đọc từ dòng 47 đến 74**:
  1. `authService := service.NewAuthService(pool, cfg)` ➔ Tạo tầng nghiệp vụ Service, cấp cho nó connection pool của DB và config.
  2. `authHandler := handler.NewAuthHandler(authService)` ➔ Tạo tầng Handler, tiêm (inject) `authService` vào cho nó dùng.
  3. `r.Post("/api/v1/auth/register", authHandler.Register)` ➔ Gắn đường dẫn URL vào hàm xử lý tương ứng.
  4. `r.Group(...)` kèm `r.Use(middleware.AuthMiddleware(...))` ➔ Gom các route cần bảo vệ bằng JWT token.

---

### 📍 Bước 2: Đọc [internal/handler/auth.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/auth.go) (Tầng giao tiếp HTTP)
- **Xem hàm `Register` (Dòng 33)**:
  - `json.NewDecoder(r.Body).Decode(&req)`: Đọc chuỗi JSON người dùng gửi lên.
  - Các lệnh `if req.CompanyName == ""`: Kiểm tra dữ liệu hợp lệ (Validation).
  - `h.authService.Register(...)`: Chuyển dữ liệu đã sạch xuống cho tầng Service xử lý.
  - `utils.WriteJSON(w, http.StatusCreated, result)`: Nhận kết quả từ Service và trả về JSON cho client với mã HTTP 201 Created.

---

### 📍 Bước 3: Đọc [internal/service/auth_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/auth_service.go) (Tầng Nghiệp vụ cốt lõi)
- **Xem hàm `Register` (Dòng 64)**:
  1. `s.queries.GetUserByEmail(ctx, input.Email)`: Kiểm tra email đã có ai dùng chưa.
  2. `tx, err := s.pool.Begin(ctx)`: Mở Database Transaction.
  3. `qtx.CreateTenant(...)`: Tạo tổ chức/nhà trọ mới trong bảng `tenants`.
  4. `utils.HashPassword(...)`: Băm mật khẩu ra chuỗi bcrypt an toàn.
  5. `qtx.CreateUser(...)`: Tạo tài khoản user đầu tiên với quyền `owner`.
  6. `tx.Commit(ctx)`: Lưu vĩnh viễn cả 2 thao tác trên vào Database.
  7. `utils.GenerateToken(...)`: Sinh chuỗi JWT Token chứa `user_id`, `tenant_id`, `role`.
- **Xem hàm `Login` (Dòng 131)**:
  - Tìm user theo email ➔ So khớp mật khẩu với `utils.CheckPasswordHash` ➔ Sinh JWT token trả về.

---

### 📍 Bước 4: Đọc Tầng Dữ liệu (Database & SQLC)
- Đọc file định nghĩa bảng: [migrations/00001_create_tenants.sql](file:///d:/project/bad-idea/prop-saas-be/migrations/00001_create_tenants.sql) & [00002_create_users.sql](file:///d:/project/bad-idea/prop-saas-be/migrations/00002_create_users.sql).
- Đọc câu truy vấn thuần: [internal/query/tenants.sql](file:///d:/project/bad-idea/prop-saas-be/internal/query/tenants.sql) & [internal/query/users.sql](file:///d:/project/bad-idea/prop-saas-be/internal/query/users.sql).
- Đọc code Go do sqlc sinh ra: [sqlc/tenants.sql.go](file:///d:/project/bad-idea/prop-saas-be/sqlc/tenants.sql.go) & [sqlc/users.sql.go](file:///d:/project/bad-idea/prop-saas-be/sqlc/users.sql.go).

---

### 📍 Bước 5: Đọc các Công cụ Bổ trợ ([internal/utils/](file:///d:/project/bad-idea/prop-saas-be/internal/utils))
- [password.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/password.go): Cách dùng hàm băm `bcrypt`.
- [token.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/token.go): Cấu trúc tạo chuỗi JWT token.
- [response.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/response.go): Helper đóng gói response dạng `{ "success": true, "data": ... }`.
- [uuid.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/uuid.go): Helper chuyển đổi chuỗi `string` sang `pgtype.UUID`.

---

### 📍 Bước 6: Đọc [internal/middleware/auth.go](file:///d:/project/bad-idea/prop-saas-be/internal/middleware/auth.go) (Cơ chế Bảo vệ Token)
- Đọc hàm `AuthMiddleware`:
  - Lấy chuỗi header `Authorization: Bearer <token>`.
  - Dùng `jwt.ParseWithClaims` để giải mã và kiểm tra chữ ký với `JWTSecret`.
  - Lấy `UserID`, `TenantID`, `Role` nạp vào `r.Context()`.
  - Chuyển tiếp sang hàm `handler.Me` (ở [internal/handler/auth.go:L105](file:///d:/project/bad-idea/prop-saas-be/internal/handler/auth.go#L105)) để đọc thông tin này ra.
