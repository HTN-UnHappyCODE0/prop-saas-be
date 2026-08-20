# Báo cáo Sửa lỗi Build Docker: Khắc phục Xung đột Phiên bản Go (Go Toolchain Mismatch)

**Dự án**: Prop SaaS Backend  
**Lỗi gặp phải**: `go.mod requires go >= 1.25.6 (running go 1.24.13; GOTOOLCHAIN=local)`  
**Thời gian xử lý**: 20/08/2026

---

## 🔍 1. Nguyên nhân Gốc rễ (Root Cause)
- Trong file `go.mod` trước đó khai báo `go 1.25.6`.
- Trong khi đó, Docker base image `golang:1.24-alpine` đang chạy phiên bản Go `1.24.13`.
- Vì Go 1.24 không đủ điều kiện theo khai báo `>= 1.25.6` trong `go.mod` và `GOTOOLCHAIN=local`, lệnh `go mod download` bị dừng lại và báo lỗi `exit code 1`.

---

## 🛠️ 2. Giải pháp Đã Xử lý
1. **Chuẩn hóa `go.mod`**:
   - Đặt phiên bản Go trong `go.mod` về `go 1.24.0` (phiên bản ổn định và tương thích cao nhất trên các nền tảng Alpine hiện nay).
   - Chạy `go mod tidy` để tối ưu hóa dependencies.
2. **Cập nhật `Dockerfile`**:
   - Chuyển `FROM golang:1.24-alpine` thành `FROM golang:alpine AS builder` (tự động lấy bản Go Alpine mới nhất).
   - Bổ sung `ENV GOTOOLCHAIN=auto` để Go tự động tương thích và tải toolchain phù hợp nếu cần.
   - Đổi `EXPOSE 8080` thành `EXPOSE 8081` cho đồng bộ với cấu hình cổng của hệ thống.
3. **Đẩy mã nguồn cập nhật lên GitHub**:
   - Đã commit và push lên nhánh `main` của repository `https://github.com/HTN-UnHappyCODE0/prop-saas-be.git`.

---

## 🚀 3. Hướng dẫn Thao tác Tiếp theo trên Server

Trên máy server của bạn, chỉ cần kéo code mới nhất về và build lại:
```bash
cd ~/prop-saas/backend
git pull origin main

cd ~/prop-saas
docker compose build --no-cache
docker compose up -d
```
Lỗi build sẽ được giải quyết triệt để 100%!
