# Báo cáo Phân tích Trạng thái Server & Phương án Triển khai Phù hợp

**Dự án**: Prop SaaS  
**Thời gian phân tích**: 20/08/2026  
**Dữ liệu đầu vào**: Danh sách các container Docker đang chạy thực tế trên server của người dùng.

---

## 🔍 1. Phân tích Hiện trạng Máy chủ (Server Port & Container Audit)

Từ kết quả `docker ps`:
1. **Container PostgreSQL `prop-saas-db` đã có sẵn**:
   - Đang chạy `postgres:15-alpine` và chiếm cổng host `5432:5432`.
   - ✅ **Đánh giá**: Rất tốt! Chúng ta có thể tận dụng trực tiếp container Database này mà không cần tạo thêm container Postgres mới, tránh lãng phí RAM và xung đột cổng 5432.
2. **Xung đột Cổng `8080` (Port Conflict)**:
   - Cổng `8080` trên máy chủ đang bị container `aisharesafe_frontend` chiếm (`0.0.0.0:8080->3000/tcp`).
   - ⚠️ **Lưu ý**: Nếu chúng ta để Backend Go chạy ở cổng `8080:8080`, Docker sẽ báo lỗi `address already in use`.
   - 💡 **Giải pháp**: Chúng ta sẽ chuyển cổng Backend Go sang **`8081`** (hoặc `8088`), map `8081:8080`.
3. **Cổng Frontend Next.js `3000`**:
   - Cổng `3000` trên host hiện đang trống. Ta có thể map `3000:3000` (hoặc `3001:3000`).

---

## 🛠️ 2. File `docker-compose.yml` Được Tối Ưu Riêng cho Server của Bạn

```yaml
version: '3.8'

services:
  # 1. Tự động chạy Migration vào container prop-saas-db có sẵn
  migration:
    image: gomicro/goose:latest
    container_name: prop-migration
    volumes:
      - ./backend/migrations:/migrations
    command: postgres "postgres://postgres:PASSWORD_CỦA_BẠN@host.docker.internal:5432/prop_saas_db?sslmode=disable" up
    extra_hosts:
      - "host.docker.internal:host-gateway"

  # 2. Backend Go API (Cổng 8081 để tránh trùng 8080)
  api:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: prop-api
    restart: always
    ports:
      - "8081:8080"  # Cổng 8081 trên server -> Cổng 8080 trong container
    environment:
      SERVER_PORT: "8080"
      ENVIRONMENT: "production"
      DATABASE_URL: "postgres://postgres:PASSWORD_CỦA_BẠN@host.docker.internal:5432/prop_saas_db?sslmode=disable"
      DB_MAX_CONNS: "25"
      DB_MIN_CONNS: "5"
      JWT_SECRET: "your_ultra_secure_jwt_secret_key_2026"
      JWT_EXPIRE_HOURS: "72"
      BANK_ID: "MB"
      BANK_ACCOUNT_NO: "0987654321"
      BANK_ACCOUNT_NAME: "CHU NHA SAAS"
      PAYMENT_WEBHOOK_SECRET: "webhook_secret_key_2026"
    extra_hosts:
      - "host.docker.internal:host-gateway"

  # 3. Frontend Next.js (Cổng 3000)
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
      args:
        NEXT_PUBLIC_API_URL: "http://IP_SERVER_HOẶC_DOMAIN:8081/api/v1"
    container_name: prop-frontend
    restart: always
    depends_on:
      - api
    ports:
      - "3000:3000"
```

---

## ❓ 3. Các Thông tin Cần Xác nhận từ Bạn

1. **Mật khẩu (Password) của PostgreSQL `prop-saas-db`**:
   - Password bạn đặt cho container `prop-saas-db` đang chạy là gì?
2. **Bạn muốn truy cập qua Tên miền (Domain) hay IP Server**:
   - Truy cập trực tiếp qua IP: `http://<IP_SERVER>:3000` (Frontend) và `http://<IP_SERVER>:8081` (Backend API).
   - Hoặc qua Tên miền (Domain) có Nginx + SSL HTTPS (ví dụ `propsaas.vn` và `api.propsaas.vn`)?
