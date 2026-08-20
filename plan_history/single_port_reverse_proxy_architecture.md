# Cấu hình Kiến trúc 1 Cổng Duy Nhất (Single-Port Reverse Proxy Architecture)

**Dự án**: Prop SaaS  
**Mục tiêu**: Chỉ cần mở (NAT) duy nhất 1 cổng `8081` trên Router mà vẫn chạy đầy đủ cả Frontend Next.js và Backend Go (giống hệt kiến trúc dự án `ai-share-safe` của bạn).  
**Thời gian hoàn thành**: 20/08/2026

---

## 🏗️ 1. Sơ đồ Luồng Hoạt động (1 Cổng Duy Nhất)

```mermaid
graph TD
    Client[Người dùng ngoài Internet] -->|http://aisharesafe.ddns.net:8081| Router[Router NAT Port 8081 ➔ 192.168.0.159:8081]
    
    subgraph Docker Network [Docker Bridge Network: prop_network]
        Router -->|Port 8081:3000| FE[Frontend Next.js Container\nCổng 3000\nCó Next.js Rewrites]
        
        FE -->|1. Truy cập Web /| UI[Hiển thị Giao diện React]
        FE -->|2. Gọi /api/v1/*| BE[Backend Go API Container\nCổng 8080 Nội bộ\nKHÔNG mở ra ngoài host]
        
        BE -->|Kết nối CSDL| DB[(prop-saas-db Container\nPostgreSQL 15 - Port 5432)]
    end
```

---

## 🌟 2. Lợi ích của Kiến trúc Này
1. **Chỉ cần NAT 1 cổng duy nhất (`8081`)**: Không cần mở thêm cổng 3000 hay bất kỳ cổng nào khác trên Router.
2. **Không bao giờ bị lỗi CORS**: Vì Frontend và Backend được gọi chung trên cùng một domain và cổng (`aisharesafe.ddns.net:8081`).
3. **Bảo mật cao**: Backend Go được giấu kín hoàn toàn trong mạng nội bộ Docker (`expose: 8080`), chỉ giao tiếp thông qua Frontend.

---

## 🛠️ 3. File `docker-compose.yml` Hoàn Chỉnh (Áp dụng trên Server)

Tại thư mục `~/prop-saas/docker-compose.yml`, cập nhật nội dung:

```yaml
version: '3.8'

services:
  # ==========================================
  # 1. Tự động chạy Migration vào Database
  # ==========================================
  migration:
    image: gomicro/goose:latest
    container_name: prop-migration
    volumes:
      - ./backend/migrations:/migrations
    command: postgres "postgres://root:Hoangnamtuan1@@192.168.0.159:5432/property_saas_core?sslmode=disable" up
    extra_hosts:
      - "host.docker.internal:host-gateway"
    networks:
      - prop_network

  # ==========================================
  # 2. Backend Go API (Chạy nội bộ trong Docker, không mở ra host)
  # ==========================================
  api:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: prop-api
    restart: always
    expose:
      - "8080" # Chỉ mở trong mạng Docker nội bộ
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
      - "8081:3000" # Cổng 8081 trên máy chủ -> Cổng 3000 của Next.js
    environment:
      INTERNAL_API_URL: "http://api:8080" # Next.js sẽ chuyển tiếp /api/v1 sang container api
    networks:
      - prop_network

networks:
  prop_network:
    driver: bridge
```

---

## 🚀 4. Các Bước Thao Tác Trên Server

Chạy các lệnh sau trên Server:
```bash
# 1. Kéo code mới nhất của Frontend về (đã tích hợp proxy rewrites)
cd ~/prop-saas/frontend && git pull origin main

# 2. Cập nhật file docker-compose.yml theo mẫu ở trên
cd ~/prop-saas
nano docker-compose.yml

# 3. Build và khởi động lại toàn bộ
docker compose down
docker compose up -d --build
```

---

## 🎯 5. Kiểm tra Kết quả (Chỉ với 1 cổng 8081)

* 🖥️ **Mở giao diện Web quản lý**:  
  👉 **`http://aisharesafe.ddns.net:8081`**

* 🔌 **Kiểm tra API thông qua proxy Frontend**:  
  👉 **`http://aisharesafe.ddns.net:8081/api/v1/health`**
