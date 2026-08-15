# Hướng dẫn Chuyên sâu: Tư duy Thiết kế & Triển khai Module Authentication (Phase 2)

**Dự án**: Prop SaaS Backend  
**Mục tiêu**: Hiểu rõ bản chất kiến trúc phân tầng trong Golang, cơ chế bảo mật Multi-tenant, Transaction trong Database, và cách viết code sạch, chuẩn công nghiệp.

---

## 1. Tư duy Kiến trúc: Luồng đi của Dữ liệu (Layered Architecture)

Trong một ứng dụng Go Backend chuẩn công nghiệp, ta không bao giờ viết câu lệnh SQL hay xử lý logic nghiệp vụ ngay trong HTTP Handler. Thay vào đó, ta chia dự án thành 4 tầng rõ rệt:

```mermaid
sequenceDiagram
    autonumber
    actor Client as Client (Postman/Frontend)
    participant Router as Chi Router / Middleware
    participant Handler as Handler (HTTP Layer)
    participant Service as Service (Business Logic)
    participant DB as SQLC / PostgreSQL (Data Layer)

    Client->>Router: POST /api/v1/auth/register (JSON)
    Router->>Handler: Chuyển Request tới RegisterHandler
    Note over Handler: 1. Parse JSON body<br/>2. Validate dữ liệu (Email, độ dài pass)
    Handler->>Service: Gọi AuthService.Register(dto)
    Note over Service: 1. Mở Database Transaction (pgx.Tx)<br/>2. Tạo Tenant<br/>3. Băm mật khẩu (Bcrypt)<br/>4. Tạo User (Owner)<br/>5. Commit Transaction<br/>6. Sinh JWT Token
    Service->>DB: Thực thi Queries trong Transaction
    DB-->>Service: Trả về kết quả
    Service-->>Handler: Trả về Response DTO (Token + User + Tenant)
    Handler-->>Client: Trả về HTTP 201 Created + JSON Chuẩn
```

### Tại sao lại phân chia như vậy?
1. **Tầng Handler (HTTP)**: Chỉ quan tâm tới giao thức HTTP:
   - Đọc JSON gửi lên (`json.NewDecoder`).
   - Kiểm tra định dạng (Validate: email có rỗng không, password có đủ 6 ký tự không).
   - Gọi xuống Service và đóng gói JSON trả về cho Client (`w.WriteHeader`, `json.NewEncoder`).
2. **Tầng Service (Nghiệp vụ - Business Logic)**: Là "bộ não" của hệ thống:
   - Không quan tâm HTTP hay gRPC hay CLI.
   - Xử lý các quy tắc nghiệp vụ: băm mật khẩu, mở Transaction, kết hợp nhiều bảng, sinh Token.
3. **Tầng SQLC / Data (Lưu trữ)**:
   - Chỉ làm đúng một việc: Nhận tham số và truy vấn vào PostgreSQL.
4. **Tầng Utils (Tiện ích dùng chung)**:
   - Các hàm tính toán thuần túy (Pure Functions): mã hóa bcrypt, sinh JWT token, format response.

---

## 2. Các Bài toán Cốt lõi & Cách Giải quyết (Core Concepts)

### Bài toán 1: Tại sao BẮT BUỘC phải dùng Database Transaction (`pgx.Tx`) khi Register?
- **Tình huống thực tế**: Khi một chủ nhà đăng ký, hệ thống phải thực hiện 2 thao tác liên tiếp:
  1. Thêm 1 dòng vào bảng `tenants` (Tạo tổ chức / Nhà trọ).
  2. Thêm 1 dòng vào bảng `users` (Tạo tài khoản chủ nhà với `tenant_id` vừa tạo, `role = 'owner'`).
- **Rủi ro nếu không dùng Transaction**: Nếu bước 1 thành công nhưng bước 2 bị lỗi (ví dụ: email đã tồn tại, mất điện, lỗi server), DB sẽ bị **Tenant mồ côi (Orphan Tenant)** — một tổ chức được tạo ra nhưng không có bất kỳ người dùng nào quản lý.
- **Giải pháp**:
  ```go
  tx, err := pool.Begin(ctx) // Bắt đầu Transaction
  defer tx.Rollback(ctx)     // Nếu có lỗi ở bất kỳ bước nào, tự động hoàn tác toàn bộ

  // Bước 1: Tạo Tenant với tx
  // Bước 2: Tạo User với tx

  tx.Commit(ctx)             // Chỉ khi cả 2 bước thành công mới lưu vĩnh viễn vào DB
  ```

---

### Bài toán 2: Cơ chế Băm mật khẩu (Bcrypt Hashing)
- **Tuyệt đối KHÔNG BAO GIỜ** lưu mật khẩu dạng plain text hoặc băm bằng MD5/SHA256. MD5 và SHA256 được thiết kế để chạy cực nhanh, dẫn đến tin tặc có thể dùng GPU thử hàng tỷ mật khẩu/giây (Rainbow Table attack).
- **Bcrypt**:
  - Tự động sinh ra chuỗi muối ngẫu nhiên (**Salt**) cho mỗi lần băm (ngay cả 2 người dùng có cùng mật khẩu `123456` thì chuỗi hash lưu trong DB vẫn hoàn toàn khác nhau).
  - Có tham số **Cost Factor** (độ trễ có chủ đích) làm cho việc băm tốn thời gian tính toán hơn, vô hiệu hóa các cuộc tấn công Brute-force.

---

### Bài toán 3: Thiết kế JWT Claims cho Kiến trúc Multi-tenant
- Trong mô hình SaaS, mọi bảng dữ liệu đều lọc theo `tenant_id`.
- Nếu JWT chỉ chứa `user_id`: Mỗi request gửi lên, server sẽ phải query vào DB một lần để hỏi: *"User này thuộc Tenant nào?"* -> **Gây nghẽn cổ chai Database**.
- **Giải pháp tối ưu**: Nhét thẳng `tenant_id`, `user_id`, và `role` vào **JWT Payload (Claims)**:
  ```json
  {
    "user_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
    "tenant_id": "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d",
    "role": "owner",
    "exp": 1786780000
  }
  ```
  Khi client gửi request kèm Token, [AuthMiddleware](file:///d:/project/bad-idea/prop-saas-be/internal/middleware/auth.go#L27) chỉ cần giải mã token là lấy được ngay `tenant_id` và `role` để lọc dữ liệu trong bộ nhớ RAM mà **không tốn bất kỳ một truy vấn DB nào**!

---

## 3. Bản thiết kế Chi tiết từng Tệp Code

### 📁 Thư mục `internal/utils/`

1. [password.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/password.go):
   - `HashPassword(password string) (string, error)`: Dùng `bcrypt.GenerateFromPassword(..., bcrypt.DefaultCost)`
   - `CheckPasswordHash(password, hash string) bool`: Dùng `bcrypt.CompareHashAndPassword(...)`
2. [token.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/token.go):
   - `GenerateToken(userID, tenantID, role string, secret string, expireHours int) (string, error)`: Tạo chuỗi JWT có hạn sử dụng.
3. [response.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/response.go):
   - `WriteJSON(w, statusCode, data)`: Ghi mã HTTP status và serialize JSON chuẩn.
   - `WriteError(w, statusCode, message)`: Chuẩn hóa định dạng lỗi `{"error": "..."}`.
4. [uuid.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/uuid.go):
   - Chuyển đổi qua lại giữa `string` và `pgtype.UUID` của pgx/v5.

---

### 📁 Thư mục `internal/service/`

[auth_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/auth_service.go):
- Struct `AuthService` chứa dependency là `*pgxpool.Pool`, `*config.Config`.
- Hàm `Register(ctx, req RegisterRequest) (*AuthResponse, error)`:
  - Kiểm tra email đã tồn tại hay chưa.
  - Khởi tạo Transaction `pool.Begin(ctx)`.
  - Gọi `sqlc.New(tx).CreateTenant(...)`.
  - Băm mật khẩu.
  - Gọi `sqlc.New(tx).CreateUser(...)` với role `owner`.
  - `tx.Commit(ctx)`.
  - Sinh token và trả về DTO.
- Hàm `Login(ctx, req LoginRequest) (*AuthResponse, error)`:
  - Lấy user bằng `sqlc.New(pool).GetUserByEmail(...)`.
  - So sánh mật khẩu bằng `CheckPasswordHash`.
  - Sinh token và trả về DTO.
- Hàm `GetMe(ctx, userID, tenantID string) (*UserProfileResponse, error)`:
  - Truy vấn thông tin user & tenant theo ID.

---

### 📁 Thư mục `internal/handler/`

[auth.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/auth.go):
- `AuthHandler`: struct chứa dependency `*service.AuthService`.
- `Register(w http.ResponseWriter, r *http.Request)`:
  - Parse JSON body `RegisterRequest`.
  - Validate (báo lỗi 400 nếu thiếu trường hoặc pass < 6 ký tự).
  - Gọi `authService.Register`.
  - Trả về status 201 Created.
- `Login(w http.ResponseWriter, r *http.Request)`:
  - Parse JSON body `LoginRequest`.
  - Validate email & password.
  - Gọi `authService.Login`.
  - Trả về status 200 OK.
- `Me(w http.ResponseWriter, r *http.Request)`:
  - Lấy `user_id` và `tenant_id` từ Context (đã được nạp bởi AuthMiddleware).
  - Gọi `authService.GetMe`.
  - Trả về status 200 OK.

---

### 📁 Wire Router trong `cmd/api/main.go`

```go
// 1. Tạo Services
authService := service.NewAuthService(pool, cfg)

// 2. Tạo Handlers
authHandler := handler.NewAuthHandler(authService)

// 3. Đăng ký Routes
// Public Routes
r.Post("/api/v1/auth/register", authHandler.Register)
r.Post("/api/v1/auth/login", authHandler.Login)

// Protected Routes (Yêu cầu JWT Token)
r.Group(func(r chi.Router) {
    r.Use(middleware.AuthMiddleware(cfg.JWTSecret))
    r.Get("/api/v1/auth/me", authHandler.Me)
})
```
