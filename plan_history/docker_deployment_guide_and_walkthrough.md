# Cẩm nang & Báo cáo: Đóng gói Docker & Hướng dẫn Triển khai (Docker Deployment Guide)

**Dự án**: Prop SaaS Backend  
**Trạng thái**: ✅ Đã thiết lập hoàn chỉnh `Dockerfile`, `docker-compose.yml`, `.dockerignore`, `Makefile`  
**Thời gian hoàn thành**: 17/08/2026

---

## 🐳 1. Kiến trúc Đóng gói Docker (Architecture)

Toàn bộ hệ thống Backend được đóng gói thành một cụm 3 container tự động điều phối:

```mermaid
graph TD
    Compose[docker compose up -d] --> DB[(1. postgres:16-alpine\nDatabase lưu trữ)]
    DB -- Healthcheck Pass --> Mig[2. migration - goose\nTự động chạy 7 files SQL]
    Mig -- Completed --> API[3. prop-saas-api - Go 1.24\nRESTful API Server]
    API --> Client[Người dùng / Frontend / App]
```

### 🔹 1.1 Tối ưu hóa `Dockerfile` (Multi-stage Build)
* **Stage 1 (Builder - `golang:1.24-alpine`)**:
  - Tải dependencies `go mod download` tận dụng cơ chế Docker layer cache.
  - Biên dịch Go binary dạng Static (`CGO_ENABLED=0`) và loại bỏ debug symbols (`-ldflags="-w -s"`).
* **Stage 2 (Runtime - `alpine:3.21`)**:
  - Dung lượng image siêu nhẹ (**chỉ ~15MB đến 20MB** so với ~800MB của image Go thông thường).
  - Cài đặt múi giờ Việt Nam `Asia/Ho_Chi_Minh` và chứng chỉ SSL CA.
  - Sử dụng tài khoản không đặc quyền (`appuser`) nhằm tăng cường an ninh máy chủ.

### 🔹 1.2 Điều phối Tự động qua `docker-compose.yml`
* **Postgres Container**: Khởi động PostgreSQL 16 và kiểm tra trạng thái hoạt động qua `pg_isready`.
* **Migration Container**: Tự động áp dụng tất cả các migration schema (`00001` -> `00007`) ngay khi Postgres sẵn sàng.
* **API Container**: Khởi động sau khi migration hoàn tất 100%, kết nối mạng nội bộ `prop_network` bảo mật.

---

## 🚀 2. Hướng dẫn Vận hành trên Máy chủ (Commands)

### Khởi động toàn bộ hệ thống (Chỉ 1 câu lệnh duy nhất):
```bash
docker compose up -d
# hoặc dùng make:
make docker-up
```

### Xem log hoạt động theo thời gian thực:
```bash
docker compose logs -f api
# hoặc:
make docker-logs
```

### Dừng và gỡ bỏ toàn bộ container:
```bash
docker compose down
# hoặc:
make docker-down
```

### Build lại image khi có thay đổi code:
```bash
docker compose build --no-cache
docker compose up -d
```

---

## 🌐 3. Kiểm tra Trạng thái sau khi Chạy Docker

Truy cập kiểm tra trạng thái sức khỏe của Server:
```bash
curl http://localhost:8080/api/v1/health
```

Kết quả phản hồi mong đợi:
```json
{
  "status": "UP",
  "service": "prop-saas-be",
  "timestamp": 1723886580
}
```
