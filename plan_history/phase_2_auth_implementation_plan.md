# Kế hoạch Triển khai Phase 2: Authentication & User Management

**Dự án**: Prop SaaS Backend  
**Giai đoạn**: Phase 2 — Module Xác thực & Quản lý Người dùng  
**Mục tiêu**: Xây dựng luồng Đăng ký Tenant mới (kèm Owner), Đăng nhập (JWT + Bcrypt), và Lấy thông tin tài khoản hiện tại (`/me`).

---

## 1. Lý do vì sao Phase 2 là bước bắt buộc làm ngay

Trong kiến trúc **Multi-tenant SaaS**, mọi dữ liệu (tòa nhà, phòng, hợp đồng, hóa đơn) đều gắn chặt với `tenant_id`. 
Nếu chưa có Module Auth:
- Không thể tạo tài khoản hay tạo Tenant mới.
- Không thể có JWT Token chứa `tenant_id` và `user_id` để kiểm tra quyền ở các API tiếp theo.

---

## 2. Chi tiết các công việc cần thực hiện trong Phase 2

### 🔹 Bước 1: Tiện ích Mã hóa Mật khẩu & Xử lý Token
- **Bcrypt Helper** (`internal/utils/password.go`):
  - `HashPassword(password string) (string, error)`
  - `CheckPasswordHash(password, hash string) bool`
- **JWT Helper** (`internal/utils/token.go`):
  - `GenerateToken(userID, tenantID, role string, secret string, expireHours int) (string, error)`
- **Response Helper** (`internal/utils/response.go`):
  - Chuẩn hóa format JSON trả về: `{"success": true, "data": ...}` và `{"success": false, "error": ...}`.

---

### 🔹 Bước 2: API Đăng ký (`POST /api/v1/auth/register`)
- **Request Body**:
  ```json
  {
    "company_name": "Nhà trọ Hạnh Phúc",
    "full_name": "Nguyễn Văn A",
    "email": "chunha@gmail.com",
    "password": "password123",
    "phone": "0912345678"
  }
  ```
- **Xử lý (Database Transaction)**:
  1. Validate email, password (tối thiểu 6 ký tự).
  2. Bắt đầu Database Transaction (`pgx.Tx`).
  3. Tạo 1 bản ghi mới trong bảng `tenants` (gói mặc định `basic`).
  4. Hash password bằng `bcrypt`.
  5. Tạo 1 bản ghi mới trong bảng `users` với `tenant_id` vừa tạo, `role = 'owner'`.
  6. Commit Transaction.
  7. Sinh JWT Token và trả về thông tin đăng nhập thành công.

---

### 🔹 Bước 3: API Đăng nhập (`POST /api/v1/auth/login`)
- **Request Body**:
  ```json
  {
    "email": "chunha@gmail.com",
    "password": "password123"
  }
  ```
- **Xử lý**:
  1. Truy vấn user theo `email` qua sqlc query `GetUserByEmail`.
  2. So sánh mật khẩu bằng `CheckPasswordHash`.
  3. Sinh JWT Token chứa `user_id`, `tenant_id`, `role`.
  4. Trả về Token cùng thông tin User & Tenant.

---

### 🔹 Bước 4: API Thông tin cá nhân (`GET /api/v1/auth/me`)
- **Header**: `Authorization: Bearer <JWT_TOKEN>`
- **Xử lý**:
  1. [AuthMiddleware](file:///d:/project/bad-idea/prop-saas-be/internal/middleware/auth.go#L27) xác thực token và đưa `user_id`, `tenant_id` vào `r.Context()`.
  2. Handler đọc `user_id` và `tenant_id` từ Context.
  3. Truy vấn chi tiết thông tin User & Tenant trả về client.

---

## 3. Cấu trúc thư mục dự kiến sau khi hoàn thành Phase 2

```text
internal/
├── config/
├── db/
├── handler/
│   ├── auth.go          # [NEW] Register, Login, Me handlers
│   └── health.go
├── middleware/
│   └── auth.go
├── query/
├── service/
│   └── auth_service.go  # [NEW] Logic transaction, hash password, sinh token
├── utils/
│   ├── password.go      # [NEW] Bcrypt hash & verify
│   ├── response.go      # [NEW] JSON response standardizer
│   └── token.go         # [NEW] JWT generator
```

---

## 4. Kế hoạch Kiểm thử (Verification Plan)

1. **Unit/Build Check**: `go build ./...`
2. **Kiểm tra API Register**:
   - Gửi request đăng ký tenant + owner mới -> Kiểm tra status 201 và nhận về JWT token.
3. **Kiểm tra API Login**:
   - Đăng nhập đúng email/pass -> Nhận về JWT token.
   - Đăng nhập sai pass -> Nhận về lỗi 401 Unauthorized.
4. **Kiểm tra API Protected `/api/v1/auth/me`**:
   - Gửi kèm Bearer token -> Nhận về thông tin user/tenant.
   - Không có token -> Nhận về lỗi 401.
