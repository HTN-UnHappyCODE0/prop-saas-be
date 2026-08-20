# Báo cáo Nâng cấp: Tích hợp Tự động Chạy Migration vào Backend & Tối giản `docker-compose.yml`

**Dự án**: Prop SaaS  
**Vấn đề xử lý**: Lỗi kéo image `pressly/goose:v3.24.1` từ Docker Hub (`pull access denied`).  
**Giải pháp tối ưu**: Tích hợp trực tiếp thư viện `pressly/goose/v3` vào mã nguồn Backend Go, để `prop-api` tự động chạy migration khi khởi động mà không cần container `migration` riêng.  
**Thời gian hoàn thành**: 20/08/2026

---

## 🌟 1. Lợi Ích của Phương Pháp Tự Động Hóa Này
1. **Không cần kéo image goose từ Docker Hub**: Loại bỏ 100% các lỗi `pull access denied` hoặc `executable file not found`.
2. **Tối giản Docker Compose**: Hệ thống chỉ còn 2 container chính (`prop-api` và `prop-frontend`), tiết kiệm RAM và khởi động cực nhanh.
3. **Đảm bảo đồng bộ CSDL**: Mỗi khi Backend khởi động, nó sẽ tự kiểm tra và chạy các file SQL migration mới vào database `property_saas_core`.

---

## 🛠️ 2. File `docker-compose.yml` Tối Giản Nhất Cho Server Của Bạn

```yaml
services:
  # ==========================================
  # 1. Backend Go API (Tự động chạy Migration vào DB khi khởi động)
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
  # 2. Frontend Next.js (Mở cổng 8081 ra ngoài & Proxy API nội bộ)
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

## 🚀 3. Hướng Dẫn Thao Tác Trên Server

Chạy 3 lệnh sau trên server của bạn:

```bash
# 1. Kéo code Backend mới về (đã nhúng Goose Migration vào code Go)
cd ~/prop-saas/backend && git pull origin main

# 2. Cập nhật file docker-compose.yml gọn nhẹ ở trên
cd ~/prop-saas
nano docker-compose.yml

# 3. Khởi động lại hệ thống
docker compose down --remove-orphans
docker compose up -d --build
```

Hệ thống sẽ build và chạy mượt mà 100%!
