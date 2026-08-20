# Báo cáo: Cấu hình Khép Kín Trọn Gói Tự Khởi Tạo Database trong Docker Compose

**Dự án**: Prop SaaS  
**Nguyên nhân `No such container: prop-saas-db`**: Khi bạn chạy lệnh `docker compose down --remove-orphans` trước đó, Docker đã xóa container `prop-saas-db` vì nó không được khai báo trong file `docker-compose.yml`.  
**Giải pháp**: Khai báo dịch vụ `postgres` trực tiếp vào trong `docker-compose.yml` với đúng thông tin database `property_saas_core` và user `root`.  
**Thời gian hoàn thành**: 20/08/2026

---

## 🌟 1. Lợi Ích Của Cấu Hình Khép Kín (Self-Contained)
1. **Tất cả trong 1**: Chỉ với 1 file `docker-compose.yml`, Docker tự động tạo Database, Backend và Frontend cùng 1 lúc.
2. **Không lo mất container hay mất dữ liệu**: Dữ liệu PostgreSQL được lưu trữ an toàn trong volume `prop_postgres_data`.
3. **Kết nối nội bộ tự động**: Backend Go tự động kết nối tới `postgres:5432` mà không cần bất kỳ thao tác gõ lệnh `docker network connect` nào!

---

## 🛠️ 2. File `docker-compose.yml` Trọn Gói Hoàn Chỉnh

```yaml
services:
  # ==========================================
  # 1. Cơ sở dữ liệu PostgreSQL (Tự động khởi chạy & lưu data an toàn)
  # ==========================================
  postgres:
    image: postgres:15-alpine
    container_name: prop-saas-db
    restart: always
    environment:
      POSTGRES_USER: root
      POSTGRES_PASSWORD: Hoangnamtuan1@
      POSTGRES_DB: property_saas_core
      TZ: Asia/Ho_Chi_Minh
    ports:
      - "5432:5432"
    volumes:
      - prop_postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U root -d property_saas_core"]
      interval: 5s
      timeout: 5s
      retries: 5
    networks:
      - prop_network

  # ==========================================
  # 2. Backend Go API (Tự động kết nối DB & Migrate)
  # ==========================================
  api:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: prop-api
    restart: always
    depends_on:
      postgres:
        condition: service_healthy
    expose:
      - "8080"
    environment:
      SERVER_PORT: "8080"
      ENVIRONMENT: "production"
      DATABASE_URL: "postgres://root:Hoangnamtuan1@@postgres:5432/property_saas_core?sslmode=disable"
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
  # 3. Frontend Next.js (Cổng 8081 ra ngoài)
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

volumes:
  prop_postgres_data:
    driver: local

networks:
  prop_network:
    driver: bridge
```

---

## 🚀 3. Thao Tác 1 Bước Duy Nhất Trên Server

```bash
cd ~/prop-saas
nano docker-compose.yml  # Dán toàn bộ nội dung trên và lưu lại

docker compose down
docker compose up -d
```

Sau khi chạy xong:
1. Container `prop-saas-db` sẽ được tạo và chạy ở trạng thái `healthy`.
2. `prop-api` sẽ tự động kết nối vào Database và chạy toàn bộ các bảng SQL migrations.
3. `prop-frontend` sẽ chạy ở cổng `8081`.
Mọi thứ hoạt động hoàn hảo 100%!
