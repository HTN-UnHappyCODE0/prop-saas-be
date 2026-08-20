# Báo cáo Sửa lỗi Đăng ký: `company_name is required`

**Dự án**: Prop SaaS  
**Lỗi gặp phải**: Khi ấn tạo tài khoản ở trang `/register`, Backend trả về lỗi `company_name is required`.  
**Thời gian xử lý**: 20/08/2026

---

## 🔍 1. Nguyên nhân Gốc rễ (Root Cause)
- Phía **Backend** (`internal/handler/auth.go`): Model `RegisterRequest` yêu cầu trường JSON có tên là `company_name`.
- Phía **Frontend** (`src/app/register/page.tsx` & `src/lib/api.ts`): Gửi trường JSON có tên là `tenant_name` (Tên nhà trọ / Hệ thống).
- Do tên trường không khớp nhau, Backend đọc `req.CompanyName` nhận giá trị rỗng `""` và kích hoạt validation `company_name is required`.

---

## 🛠️ 2. Các Bước Đã Khắc phục

1. **Cập nhật Backend (`internal/handler/auth.go`)**:
   - Bổ sung trường `TenantName` vào `RegisterRequest`.
   - Thêm logic tự động gán: nếu `CompanyName` rỗng nhưng `TenantName` có giá trị thì lấy `TenantName` làm tên công ty/nhà trọ.
   - Hỗ trợ linh hoạt cả 2 tên trường `company_name` và `tenant_name`.

2. **Cập nhật Frontend (`src/lib/api.ts`)**:
   - Gửi đồng thời cả 2 trường `company_name` và `tenant_name` trong payload đăng ký.

3. **Kiểm tra và Đẩy lên GitHub**:
   - `go build ./...` ➔ Pass 100%.
   - `npm run build` ➔ Pass 100%.
   - Đã push lên GitHub cho cả 2 repository `prop-saas-be` và `prop-sass-fe`.

---

## 🚀 3. Hướng dẫn Cập nhật trên Server

Trên máy server của bạn, chỉ cần kéo code mới nhất về và khởi động lại:
```bash
# 1. Kéo code Backend
cd ~/prop-saas/backend && git pull origin main

# 2. Kéo code Frontend
cd ~/prop-saas/frontend && git pull origin main

# 3. Khởi động lại hệ thống
cd ~/prop-saas
docker compose build --no-cache
docker compose up -d
```

Sau khi chạy xong, bạn thử ấn Đăng ký lại tài khoản là sẽ tạo thành công ngay lập tức!
