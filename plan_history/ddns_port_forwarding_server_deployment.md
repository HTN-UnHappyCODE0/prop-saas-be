# Hướng dẫn Cấu hình Server & Public Dự án ra Ngoài Internet (DDNS + Port Forwarding)

**Dự án**: Prop SaaS  
**Tên miền DDNS**: `aisharesafe.ddns.net`  
**Chuỗi kết nối DB**: `postgres://root:Hoangnamtuan1@@192.168.0.159:5432/property_saas_core?sslmode=disable`  
**Cổng Backend API đã mở**: `8081`  
**Thời gian hoàn thành**: 20/08/2026

---

## 🌐 1. Mô hình Mạng & Luồng Hoạt động (Network Architecture)

```mermaid
graph TD
    Client[Người dùng từ Internet / 4G / Ngoài nhà]
    
    subgraph Router [Router Nhà Mạng (NAT / Port Forwarding)]
        P8081["Port 8081 (Backend) ➔ 192.168.0.159:8081"]
        P3000["Port 3000 (Frontend) ➔ 192.168.0.159:3000"]
    end

    subgraph Server [Máy Chủ Local (192.168.0.159)]
        BE[prop-api Container\nListening: 8080 ➔ Host 8081]
        FE[prop-frontend Container\nListening: 3000 ➔ Host 3000]
        DB[(prop-saas-db Container\nPostgreSQL 15 - Port 5432\nDB: property_saas_core)]
    end

    Client -->|http://aisharesafe.ddns.net:3000| P3000 --> FE
    Client -->|http://aisharesafe.ddns.net:8081/api/v1| P8081 --> BE
    FE -.->|Gọi API| BE
    BE -->|192.168.0.159:5432| DB
```

---

## 📋 2. Các Bước Triển Khai Trực Tiếp trên Server của Bạn

### 🔹 BƯỚC 1: Tạo thư mục dự án & Clone mã nguồn
Mở terminal trên Server (hoặc SSH vào server `192.168.0.159`):
```bash
# Tạo thư mục quản lý dự án
mkdir -p ~/prop-saas && cd ~/prop-saas

# 1. Clone Backend Go
git clone https://github.com/HTN-UnHappyCODE0/prop-saas-be.git backend

# 2. Clone Frontend Next.js
git clone https://github.com/HTN-UnHappyCODE0/prop-sass-fe.git frontend
```

---

### 🔹 BƯỚC 2: Tạo file `docker-compose.yml`
Tại thư mục `~/prop-saas`, tạo file cấu hình:
```bash
nano docker-compose.yml
```

Dán toàn bộ nội dung đã được điền sẵn thông tin DB và DDNS của bạn:
```yaml
version: '3.8'

services:
  # ==========================================
  # 1. Tự động chạy Migration vào Database có sẵn
  # ==========================================
  migration:
    image: gomicro/goose:latest
    container_name: prop-migration
    volumes:
      - ./backend/migrations:/migrations
    command: postgres "postgres://root:Hoangnamtuan1@@192.168.0.159:5432/property_saas_core?sslmode=disable" up
    extra_hosts:
      - "host.docker.internal:host-gateway"

  # ==========================================
  # 2. Backend Go API (Cổng 8081)
  # ==========================================
  api:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: prop-api
    restart: always
    ports:
      - "8081:8080" # Cổng 8081 trên server -> Cổng 8080 trong container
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

  # ==========================================
  # 3. Frontend Next.js (Cổng 3000)
  # ==========================================
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
      args:
        # Client ở bất cứ đâu trên thế giới sẽ gọi về Backend qua DDNS cổng 8081
        NEXT_PUBLIC_API_URL: "http://aisharesafe.ddns.net:8081/api/v1"
    container_name: prop-frontend
    restart: always
    depends_on:
      - api
    ports:
      - "3000:3000" # Cổng 3000 trên server -> Cổng 3000 trong container
```

Nhấn `Ctrl + O` ➔ `Enter` để lưu, `Ctrl + X` để thoát.

---

### 🔹 BƯỚC 3: Khởi chạy Trọn gói Dự án
Tại thư mục `~/prop-saas`, chạy lệnh sau:
```bash
docker compose up -d --build
```

Kiểm tra log xem Migration và Server đã chạy thành công:
```bash
# Xem log Backend API
docker logs -f prop-api

# Xem log Frontend
docker logs -f prop-frontend
```

---

### 🔹 BƯỚC 4: Cấu hình Port Forwarding trên Router Nhà Mạng

Để người ngoài Internet có thể truy cập được:
1. Đăng nhập vào trang quản trị Router Wifi của bạn (thường là `192.168.0.1` hoặc `192.168.1.1`).
2. Vào mục **Port Forwarding / Virtual Server / NAT**:
   - **Luật 1 (Backend API - Bạn đã làm)**:
     - External Port: `8081` ➔ Internal Port: `8081` ➔ IP Server: `192.168.0.159` (Protocol: TCP)
   - **Luật 2 (Frontend Next.js - Cần thêm)**:
     - External Port: `3000` (hoặc cổng bạn thích ví dụ `8082`) ➔ Internal Port: `3000` ➔ IP Server: `192.168.0.159` (Protocol: TCP)

---

## 🚀 3. Địa chỉ Truy cập từ Ngoài Internet

Sau khi làm xong các bước trên:

* 🖥️ **Giao diện Web Quản lý (Frontend)**:  
  👉 `http://aisharesafe.ddns.net:3000`

* 🔌 **Backend API Healthcheck**:  
  👉 `http://aisharesafe.ddns.net:8081/api/v1/health`

* 🧾 **Tài liệu API**: Kết nối trực tiếp vào `http://aisharesafe.ddns.net:8081/api/v1/auth/login`
