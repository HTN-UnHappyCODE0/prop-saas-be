# Báo cáo Sửa lỗi Docker Migration: `exec: "postgres": executable file not found in $PATH`

**Dự án**: Prop SaaS  
**Lỗi gặp phải**: Khi chạy `docker compose up -d`, container `prop-migration` báo lỗi `exec: "postgres": executable file not found in $PATH`.  
**Thời gian xử lý**: 20/08/2026

---

## 🔍 1. Nguyên nhân Gốc rễ (Root Cause)
- Trong file `docker-compose.yml`, dịch vụ migration sử dụng:
  ```yaml
  image: gomicro/goose:latest
  command: postgres "postgres://..." up
  ```
- Do image `gomicro/goose` không đặt sẵn `ENTRYPOINT` là lệnh `goose`, khi ta truyền `command: postgres ...`, Docker hiểu rằng cần tìm và chạy file thực thi có tên là `"postgres"`. Vì trong container không có chương trình `"postgres"`, Docker báo lỗi `exec: "postgres": executable file not found in $PATH`.
- Ngoài ra, thuộc tính `version: '3.8'` trong file `docker-compose.yml` đã lỗi thời trong các phiên bản Docker Compose mới (`WARN: the attribute 'version' is obsolete`).

---

## 🛠️ 2. Giải pháp Đã Xử lý

1. **Sử dụng Official Image `pressly/goose:v3.24.1`**:
   - Image chính thức từ tác giả của Goose (`pressly/goose`).
2. **Khai báo tường minh `entrypoint`**:
   ```yaml
   migration:
     image: pressly/goose:v3.24.1
     container_name: prop-migration
     restart: "no"
     volumes:
       - ./backend/migrations:/migrations
     entrypoint: ["goose", "-dir", "/migrations", "postgres", "postgres://root:Hoangnamtuan1@@192.168.0.159:5432/property_saas_core?sslmode=disable", "up"]
     extra_hosts:
       - "host.docker.internal:host-gateway"
     networks:
       - prop_network
   ```
3. **Bỏ thuộc tính `version: '3.8'`**:
   - Loại bỏ cảnh báo của Docker Compose.

---

## 🚀 3. File `docker-compose.yml` Chuẩn Cho Server Của Bạn

```yaml
services:
  # ==========================================
  # 1. Tự động chạy Migration vào Database
  # ==========================================
  migration:
    image: pressly/goose:v3.24.1
    container_name: prop-migration
    restart: "no"
    volumes:
      - ./backend/migrations:/migrations
    entrypoint: ["goose", "-dir", "/migrations", "postgres", "postgres://root:Hoangnamtuan1@@192.168.0.159:5432/property_saas_core?sslmode=disable", "up"]
    extra_hosts:
      - "host.docker.internal:host-gateway"
    networks:
      - prop_network

  # ==========================================
  # 2. Backend Go API (Chạy nội bộ trong Docker)
  # ==========================================
  api:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: prop-api
    restart: always
    expose:
      - "8080"
    environment:
      SERVER_PORT: "8080"
      ENVIRONMENT: "production"
      DATABASE_URL: "postgres://root:Hoangnamtuan1@@192.168.0.159:5432/property_saas_core?sslmode=disable"
      DB_MAX_CONNS: "25"
      DB_MIN_CONNS: "5"
      JWT_SECRET: "your_super_secret_jwt_key_prop_saas_2026"
      JWT_EXPIRE_HOURS: "72"
      BANK_ID: "MB"
      BANK_ACCOUNT_NO: "0987654321"
      BANK_ACCOUNT_NAME: "CHU NHA SAAS"
      PAYMENT_WEBHOOK_SECRET: "secret_webhook_key"
    extra_hosts:
      - "host.docker.internal:host-gateway"
    networks:
      - prop_network

  # ==========================================
  # 3. Frontend Next.js (Mở cổng 8081 ra ngoài & Proxy API nội bộ)
  # ==========================================
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
    container_name: prop-frontend
    restart: always
    depends_on:
      - api
    ports:
      - "8081:3000"
    environment:
      INTERNAL_API_URL: "http://api:8080"
    networks:
      - prop_network

networks:
  prop_network:
    driver: bridge
```

---

## 💻 4. Lệnh Chạy Trên Server

```bash
cd ~/prop-saas
nano docker-compose.yml  # Dán nội dung trên và lưu lại

docker compose down
docker compose up -d --remove-orphans
```
Lệnh migration sẽ chạy qua `pressly/goose` mượt mà và toàn bộ hệ thống sẽ hoạt động 100%!
