# Báo cáo Sửa lỗi 404: Khắc phục URL bị gán tiền tố `/ENV/` (`/ENV/auth/register`)

**Dự án**: Prop SaaS Frontend  
**Lỗi gặp phải**: Khi đăng ký hoặc gọi API từ trình duyệt, URL bị biến thành `http://aisharesafe.ddns.net:8081/ENV/auth/register` và trả về lỗi `404 Not Found`.  
**Thời gian xử lý**: 20/08/2026

---

## 🔍 1. Nguyên nhân Gốc rễ (Root Cause)
- Trong file `Dockerfile` của frontend trước đó có dòng cấu hình biến môi trường bị lỗi cú pháp:
  ```dockerfile
  ENV NEXT_PUBLIC_API_URL=\
  ENV NEXT_TELEMETRY_DISABLED=1
  ```
- Dấu gạch chéo ngược `\` đã nối chuỗi `ENV` vào giá trị của biến `NEXT_PUBLIC_API_URL`, khiến biến này mang giá trị chuỗi `\ENV`.
- Khi Next.js build ứng dụng, nó thay thế biến môi trường này vào code client ➔ dẫn tới các lệnh gọi API sinh ra đường dẫn `http://aisharesafe.ddns.net:8081/ENV/auth/register`.

---

## 🛠️ 2. Các Bước Đã Khắc phục

1. **Chuẩn hóa `api.ts`**:
   - Đặt cố định `const API_BASE_URL = '/api/v1';`.
   - Khi client gọi `/api/v1/auth/register`, trình duyệt sẽ gửi request trực tiếp về chính domain/port hiện tại (`http://aisharesafe.ddns.net:8081/api/v1/auth/register`).
   - Next.js Rewrites trong `next.config.ts` sẽ đón nhận và chuyển tiếp an toàn vào `http://api:8080/api/v1/auth/register`.

2. **Dọn dẹp `Dockerfile`**:
   - Xóa bỏ dòng gán biến `ENV NEXT_PUBLIC_API_URL` thừa trong `Dockerfile`.

3. **Kiểm tra và Đẩy lên GitHub**:
   - Chạy `npm run build` thành công 100%.
   - Đã push bản vá lên GitHub repository `prop-sass-fe`.

---

## 🚀 3. Hướng dẫn Cập nhật trên Server

Trên máy server của bạn, chỉ cần kéo bản vá về và build lại container frontend:
```bash
cd ~/prop-saas/frontend
git pull origin main

cd ~/prop-saas
docker compose build --no-cache frontend
docker compose up -d frontend
```

Sau khi chạy xong, bạn tải lại trang (F5 hoặc Ctrl + Shift + R) và tiến hành đăng ký tài khoản bình thường!
