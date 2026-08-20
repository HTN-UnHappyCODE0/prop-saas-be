# Báo cáo Triển khai: Cơ chế Refresh Token, Tự động Chuyển trang & Tự động Đăng xuất khi Hết hạn

**Dự án**: Prop SaaS  
**Yêu cầu xử lý**:
1. Khắc phục lỗi khi đăng nhập thành công không tự chuyển vào Dashboard.
2. Tự động đăng xuất (Auto-Logout) về trang Login khi Token hết hạn mà không làm mới được.
3. Bổ sung cơ chế **Refresh Token (Làm mới Token tự động ngầm)** cho toàn hệ thống.  
**Thời gian hoàn thành**: 20/08/2026

---

## 🏗️ 1. Kiến trúc Cơ chế Refresh Token & Token Lifecycle

```mermaid
sequenceDiagram
    autonumber
    actor User as Chủ Nhà (Browser)
    participant FE as Next.js Frontend (API Client)
    participant BE as Go Backend API (/api/v1)
    participant DB as PostgreSQL 15

    Note over User,DB: GIAI ĐOẠN 1: ĐĂNG NHẬP & NHẬN CẶP TOKEN
    User->>FE: Nhập Email & Mật khẩu
    FE->>BE: POST /api/v1/auth/login
    BE->>DB: Kiểm tra Email & Hash Mật khẩu
    BE-->>FE: Trả về { token (Access Token), refresh_token (Refresh Token 30 ngày), user, tenant }
    FE->>FE: Lưu token & refresh_token vào LocalStorage
    FE->>User: Tự động điều hướng tức thì vào /dashboard

    Note over User,DB: GIAI ĐOẠN 2: GỌI API & TỰ ĐỘNG REFRESH KHI HẾT HẠN
    User->>FE: Thao tác xem phòng, hóa đơn...
    FE->>BE: GET /api/v1/buildings (với Access Token cũ)
    BE-->>FE: 401 Unauthorized (Access Token đã hết hạn)
    FE->>BE: POST /api/v1/auth/refresh (với Refresh Token)
    alt Refresh Token hợp lệ
        BE-->>FE: 200 OK (Cấp cặp Access Token & Refresh Token mới)
        FE->>FE: Cập nhật LocalStorage
        FE->>BE: Tự động gửi lại request GET /api/v1/buildings (Retry với Token mới)
        BE-->>FE: 200 OK (Dữ liệu trả về bình thường, người dùng không bị gián đoạn)
    else Refresh Token hết hạn hoặc không hợp lệ
        BE-->>FE: 401 Unauthorized
        FE->>FE: Xóa sạch LocalStorage (Token, User, Tenant)
        FE->>User: Tự động chuyển hướng về trang /login (Auto Logout)
    end
```

---

## 🛠️ 2. Chi tiết Các Thành phần Đã Triển Khai

### 🔹 1. Phía Backend (`prop-saas-be`):
- **`internal/middleware/auth.go`**: Bổ sung trường `token_type` vào JWT Claims. Chỉ cho phép token có `token_type = "access"` truy cập vào các API nghiệp vụ; ngăn chặn việc dùng nhầm refresh token để gọi API.
- **`internal/utils/token.go`**:
  - `GenerateToken`: Cấp Access Token ngắn hạn (`token_type: "access"`).
  - `GenerateRefreshToken`: Cấp Refresh Token dài hạn (`token_type: "refresh"`, mặc định 30 ngày).
  - `ValidateRefreshToken`: Xác thực và kiểm tra tính hợp lệ của Refresh Token.
- **`internal/service/auth_service.go`**:
  - Cập nhật hàm `Login` & `Register` trả về cả `token` và `refresh_token`.
  - Bổ sung hàm `RefreshToken(ctx, refreshTokenStr)`: Xác thực token, kiểm tra user còn hoạt động trong DB và cấp phát cặp token mới.
- **`internal/handler/auth.go`**: Thêm handler `RefreshToken` nhận `{ "refresh_token": "..." }`.
- **`cmd/api/main.go`**: Mở endpoint công khai `POST /api/v1/auth/refresh`.

---

### 🔹 2. Phía Frontend (`prop-sass-fe`):
- **`src/lib/api.ts` (HTTP Interceptor Tự động)**:
  - Bắt mã lỗi `401 Unauthorized`.
  - Tự động gọi ngầm `POST /api/v1/auth/refresh` bằng `refresh_token` từ LocalStorage.
  - Hỗ trợ hàng đợi request (Queue Subscribers) khi có nhiều request đồng thời lúc token hết hạn.
  - Nếu refresh thành công: tự động cập nhật LocalStorage và gọi lại (retry) request ban đầu trong suốt mà người dùng không hề hay biết.
  - Nếu refresh thất bại: dọn dẹp LocalStorage và chuyển hướng tức thì về `/login` (Auto-Logout).
- **`src/context/AuthContext.tsx`**:
  - Quản lý đồng thời `token` và `refreshToken`.
  - Hàm `login(...)` tự động lưu cả 2 token và điều hướng vào `/dashboard`.
  - Hàm `logout(...)` xóa sạch state & LocalStorage và điều hướng về `/login`.
- **`src/app/login/page.tsx` & `src/app/register/page.tsx`**:
  - Đã khắc phục việc đứng yên ở trang login: Sử dụng `window.location.href = '/dashboard'` để đảm bảo điều hướng 100% sau khi đăng nhập/đăng ký thành công.
  - Tự động nhận diện nếu đã có token đăng nhập thì chuyển thẳng vào `/dashboard`.

---

## 🚀 3. Hướng dẫn Cập nhật trên Server

Trên máy server của bạn, chạy các lệnh sau để cập nhật cả Backend và Frontend:

```bash
# 1. Kéo code Backend mới
cd ~/prop-saas/backend && git pull origin main

# 2. Kéo code Frontend mới
cd ~/prop-saas/frontend && git pull origin main

# 3. Build lại và khởi động lại toàn bộ
cd ~/prop-saas
docker compose build --no-cache
docker compose up -d
```

Sau khi hoàn tất:
1. Bạn đăng nhập ➔ Hệ thống sẽ tự động chuyển thẳng vào Dashboard.
2. Khi Access Token hết hạn ➔ Hệ thống tự động làm mới ngầm (Refresh Token) mà không bắt đăng nhập lại.
3. Khi phiên đăng nhập hết hạn hoàn toàn ➔ Hệ thống tự động dọn dẹp và điều hướng về trang Login!
