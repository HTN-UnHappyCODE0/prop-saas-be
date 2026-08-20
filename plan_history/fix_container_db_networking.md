# Báo cáo Sửa lỗi Kết nối Database Container: Kết nối Trực tiếp qua Mạng Nội bộ Docker (Container-to-Container Network)

**Dự án**: Prop SaaS  
**Lỗi gặp phải**: `failed to connect to 172.17.0.1:5432 (host.docker.internal): connection refused`  
**Thời gian xử lý**: 20/08/2026

---

## 🔍 1. Vì Sao `host.docker.internal` (172.17.0.1) Bị Lỗi trên Linux?
- Trên hệ điều hành Linux (Ubuntu/Debian), các container trong mạng riêng (custom bridge network) không thể gọi ngược về cổng của máy chủ thông qua Docker Gateway `172.17.0.1` do cơ chế cô lập của `iptables`.
- **Giải pháp chuẩn xác và tối ưu nhất của Docker**: Cho 2 container (`prop-api` và `prop-saas-db`) đứng chung vào 1 mạng Docker (`prop_saas_network`) và kết nối trực tiếp với nhau bằng tên container `prop-saas-db:5432`.

---

## 🛠️ 2. File `docker-compose.yml` Chuẩn

```yaml
services:
  # ==========================================
  # 1. Backend Go API (Kết nối trực tiếp tới container prop-saas-db)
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
      DATABASE_URL: "postgres://root:Hoangnamtuan1@@prop-saas-db:5432/property_saas_core?sslmode=disable"
      DB_MAX_CONNS: "25"
      DB_MIN_CONNS: "5"
      JWT_SECRET: "your_super_secret_jwt_key_prop_saas_2026"
      JWT_EXPIRE_HOURS: "72"
      BANK_ID: "MB"
      BANK_ACCOUNT_NO: "0987654321"
      BANK_ACCOUNT_NAME: "CHU NHA SAAS"
      PAYMENT_WEBHOOK_SECRET: "secret_webhook_key"
    networks:
      - prop_network

  # ==========================================
  # 2. Frontend Next.js (Cổng 8081)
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
    name: prop_saas_network
    driver: bridge
```

---

## 🚀 3. Hai Lệnh Thao Tác Trên Server

Chạy 2 bước sau trên server:

```bash
# Bước 1: Khởi động hệ thống để tạo mạng prop_saas_network
cd ~/prop-saas
nano docker-compose.yml  # Dán cấu hình trên và lưu lại

docker compose down
docker compose up -d

# Bước 2: Nối container prop-saas-db vào chung mạng với prop-api
docker network connect prop_saas_network prop-saas-db

# Bước 3: Khởi động lại api để nhận diện database
docker compose restart api
```

Sau bước này, `prop-api` sẽ kết nối thẳng vào `prop-saas-db:5432` với tốc độ cao nhất và không bao giờ bị lỗi kết nối!
