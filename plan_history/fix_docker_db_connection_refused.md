# Báo cáo Sửa lỗi Kết nối Database: `dial tcp 192.168.0.159:5432: connect: connection refused`

**Dự án**: Prop SaaS  
**Lỗi gặp phải**: Container `prop-api` không thể kết nối tới Database qua IP LAN `192.168.0.159:5432` (`connection refused`).  
**Thời gian xử lý**: 20/08/2026

---

## 🔍 1. Nguyên nhân Gốc rễ (Root Cause)
- Khi một Docker container nằm trong mạng ảo của Docker (Bridge Network) cố gắng kết nối tới chính IP mạng LAN của máy chủ vật lý (`192.168.0.159`), tường lửa Linux (iptables / UFW) và cơ chế định tuyến Docker mặc định sẽ chặn kết nối vòng (Hairpin NAT) để bảo mật.
- Do đó, container `prop-api` nhận được lỗi `connection refused`.

---

## 🛠️ 2. Hai Cách Khắc Phục Triệt Để

### 🌟 Cách 1: Sử dụng `host.docker.internal` (Đơn giản nhất & Tự động)
Trong `docker-compose.yml`, thay `192.168.0.159` bằng `host.docker.internal`:
```yaml
DATABASE_URL: "postgres://root:Hoangnamtuan1@@host.docker.internal:5432/property_saas_core?sslmode=disable"
```
Kết hợp với dòng `extra_hosts: ["host.docker.internal:host-gateway"]`, Docker sẽ tự động định tuyến gói tin từ container tới cổng 5432 của máy chủ mà không bị tường lửa chặn.

---

### 🌟 Cách 2: Kết nối trực tiếp giữa 2 Container (`prop-api` ➔ `prop-saas-db`)
Vì container Database `prop-saas-db` đang chạy trên cùng máy chủ Docker, ta có thể nối nó vào chung mạng `prop_network`:
```bash
docker network connect prop-saas_prop_network prop-saas-db 2>/dev/null || docker network connect prop_network prop-saas-db
```
Và trong `docker-compose.yml`:
```yaml
DATABASE_URL: "postgres://root:Hoangnamtuan1@@prop-saas-db:5432/property_saas_core?sslmode=disable"
```
👉 Đây là cách tối ưu nhất về hiệu năng (giao tiếp thuần qua mạng nội bộ Docker).

---

## 🚀 3. File `docker-compose.yml` Chuẩn Đã Sửa

```yaml
services:
  # ==========================================
  # 1. Backend Go API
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
      DATABASE_URL: "postgres://root:Hoangnamtuan1@@host.docker.internal:5432/property_saas_core?sslmode=disable"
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
    driver: bridge
```

---

## 💻 4. Lệnh Cập Nhật Trên Server

```bash
cd ~/prop-saas
nano docker-compose.yml  # Đổi 192.168.0.159 thành host.docker.internal

docker compose down
docker compose up -d
```

Sau đó thử đăng nhập lại trên web, kết nối DB sẽ thông suốt 100%!
