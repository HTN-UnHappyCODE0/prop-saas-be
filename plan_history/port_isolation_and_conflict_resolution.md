# Giải thích Chi tiết về Cơ chế Cổng (Port Mapping) & Cấu hình Đổi Hoàn toàn sang Cổng 8081

**Dự án**: Prop SaaS  
**Vấn đề**: Cổng `8080` trên máy chủ đang được dùng cho dự án khác (`aisharesafe_frontend`).  
**Thời gian hoàn thành**: 20/08/2026

---

## 🔍 1. Cơ chế Cổng trong Docker (Host Port vs Container Port)

Khi cấu hình Docker:
```text
ports:
  - "8081:8080"
      │     │
      │     └─► Cổng MẠNG ẢO BÊN TRONG Container (Hoàn toàn biệt lập)
      └───────► Cổng THỰC TẾ TRÊN MÁY CHỦ (Server Host)
```

* **Dự án khác của bạn**: Đang dùng cổng `8080` trên máy chủ.
* **Dự án Prop SaaS**: Chúng ta mở và sử dụng cổng **`8081`** trên máy chủ.
* 👉 **Kết luận**: Dự án Prop SaaS **hoàn toàn KHÔNG chạm vào cổng 8080 của máy chủ**, nên 2 dự án chạy song song 100% độc lập và không bao giờ bị trùng cổng!

---

## 🛠️ 2. Cấu hình Chuyển Hoàn toàn 100% sang Cổng 8081 (Không dùng 8080 ở bất kỳ đâu)

Để bạn hoàn toàn yên tâm và không bị nhầm lẫn, chúng ta cấu hình cả bên trong lẫn bên ngoài container đều chạy cổng **`8081`**:

```yaml
version: '3.8'

services:
  # 1. Tự động chạy Migration vào Database có sẵn
  migration:
    image: gomicro/goose:latest
    container_name: prop-migration
    volumes:
      - ./backend/migrations:/migrations
    command: postgres "postgres://root:Hoangnamtuan1@@192.168.0.159:5432/property_saas_core?sslmode=disable" up
    extra_hosts:
      - "host.docker.internal:host-gateway"

  # 2. Backend Go API (Chạy thuần cổng 8081 cả trong lẫn ngoài)
  api:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: prop-api
    restart: always
    ports:
      - "8081:8081" # Cổng 8081 trên máy chủ -> Cổng 8081 trong container
    environment:
      SERVER_PORT: "8081" # Go Backend sẽ lắng nghe trực tiếp trên cổng 8081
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

  # 3. Frontend Next.js (Cổng 3000)
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
      args:
        NEXT_PUBLIC_API_URL: "http://aisharesafe.ddns.net:8081/api/v1"
    container_name: prop-frontend
    restart: always
    depends_on:
      - api
    ports:
      - "3000:3000" # Cổng 3000 trên máy chủ
```

---

## 🎯 3. Bảng Phân Bổ Cổng trên Server của Bạn

| Ứng dụng | Cổng trên Máy chủ (Host Port) | Trạng thái |
| :--- | :--- | :--- |
| `aisharesafe_frontend` (Dự án cũ) | `8080` | ✅ Đang chạy bình thường |
| `prop-api` (Backend Go SaaS) | **`8081`** | ✅ Không trùng với 8080 |
| `prop-frontend` (Frontend Next.js) | **`3000`** | ✅ Không trùng với bất kỳ ai |
| `prop-saas-db` (PostgreSQL 15) | `5432` | ✅ Đang chạy sẵn |
