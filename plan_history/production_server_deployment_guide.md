# Cẩm nang Hướng dẫn Triển khai Hệ thống lên Server / VPS Cá nhân

**Dự án**: Prop SaaS (Full-Stack Go Backend + Next.js Frontend + PostgreSQL)  
**Thời gian hoàn thành**: 20/08/2026  
**Mục tiêu**: Hướng dẫn chi tiết từng bước (A-Z) để đưa toàn bộ hệ thống lên máy chủ cá nhân (VPS Ubuntu 22.04 / 24.04 LTS), cấu hình tên miền và cấp chứng chỉ SSL HTTPS miễn phí.

---

## 🏗️ 1. Sơ đồ Kiến trúc Triển khai trên Server (Production Architecture)

```mermaid
graph TD
    User([Khách hàng / Chủ nhà]) -->|HTTPS: 443| Nginx[Nginx Reverse Proxy + SSL Let's Encrypt]
    
    subgraph VPS [Máy Chủ Cá Nhân (VPS Ubuntu)]
        Nginx -->|propsaas.vn / Proxy Pass| FE[Frontend Next.js Container\nPort 3000]
        Nginx -->|api.propsaas.vn / Proxy Pass| BE[Backend Go API Container\nPort 8080]
        
        BE -->|prop_network| DB[(PostgreSQL 16 Container\nPort 5432)]
        Mig[Goose Migration Container] -->|Auto Migrate| DB
    end
```

---

## 📋 2. Các Bước Triển Khai Chi Tiết

### 🔹 BƯỚC 1: Cài đặt Docker & Docker Compose trên VPS
Đăng nhập vào VPS qua SSH:
```bash
ssh root@<IP_SERVER_CỦA_BẠN>
```

Cập nhật hệ thống và cài đặt Docker:
```bash
# 1. Cập nhật hệ thống
sudo apt update && sudo apt upgrade -y

# 2. Cài đặt các gói phụ trợ
sudo apt install -y curl git ufw nginx certbot python3-certbot-nginx

# 3. Cài đặt Docker tự động từ script chính thức
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# 4. Kiểm tra Docker
docker --version
docker compose version
```

---

### 🔹 BƯỚC 2: Cấu hình Tường lửa (Firewall UFW)
Mở các cổng cần thiết để đảm bảo an toàn:
```bash
sudo ufw allow OpenSSH
sudo ufw allow 'Nginx Full'    # Mở cổng 80 (HTTP) và 443 (HTTPS)
sudo ufw enable
```

---

### 🔹 BƯỚC 3: Tải Mã Nguồn lên VPS (Git Clone)
Tạo thư mục dự án trên VPS:
```bash
mkdir -p /var/www/prop-saas && cd /var/www/prop-saas

# Clone Backend
git clone https://github.com/HTN-UnHappyCODE0/prop-saas-be.git backend

# Clone Frontend
git clone https://github.com/HTN-UnHappyCODE0/prop-sass-fe.git frontend
```

---

### 🔹 BƯỚC 4: Tạo File Điều Phối Trọn Gói `docker-compose.prod.yml`
Tạo file tại thư mục `/var/www/prop-saas/docker-compose.yml`:
```bash
nano /var/www/prop-saas/docker-compose.yml
```

Dán nội dung sau vào:
```yaml
version: '3.8'

services:
  # 1. Cơ sở dữ liệu PostgreSQL 16
  postgres:
    image: postgres:16-alpine
    container_name: prop-postgres
    restart: always
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: YourSuperSecretDBPassword2026!
      POSTGRES_DB: prop_saas_db
      TZ: Asia/Ho_Chi_Minh
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres -d prop_saas_db"]
      interval: 5s
      timeout: 5s
      retries: 5
    networks:
      - prop_network

  # 2. Tự động chạy Migration
  migration:
    image: gomicro/goose:latest
    container_name: prop-migration
    depends_on:
      postgres:
        condition: service_healthy
    volumes:
      - ./backend/migrations:/migrations
    command: postgres "postgres://postgres:YourSuperSecretDBPassword2026!@postgres:5432/prop_saas_db?sslmode=disable" up
    networks:
      - prop_network

  # 3. Backend Go RESTful API
  api:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: prop-api
    restart: always
    depends_on:
      postgres:
        condition: service_healthy
      migration:
        condition: service_completed_successfully
    ports:
      - "8080:8080"
    environment:
      SERVER_PORT: "8080"
      ENVIRONMENT: "production"
      DATABASE_URL: "postgres://postgres:YourSuperSecretDBPassword2026!@postgres:5432/prop_saas_db?sslmode=disable"
      DB_MAX_CONNS: "25"
      DB_MIN_CONNS: "5"
      JWT_SECRET: "your_ultra_secure_jwt_secret_key_change_me_2026"
      JWT_EXPIRE_HOURS: "72"
      BANK_ID: "MB"
      BANK_ACCOUNT_NO: "0987654321"
      BANK_ACCOUNT_NAME: "CHU NHA SAAS"
      PAYMENT_WEBHOOK_SECRET: "webhook_secret_key_2026"
    networks:
      - prop_network

  # 4. Frontend Next.js (Standalone)
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
      args:
        NEXT_PUBLIC_API_URL: "https://api.yourdomain.com/api/v1" # Đổi thành domain API của bạn
    container_name: prop-frontend
    restart: always
    depends_on:
      - api
    ports:
      - "3000:3000"
    networks:
      - prop_network

volumes:
  postgres_data:
    driver: local

networks:
  prop_network:
    driver: bridge
```

---

### 🔹 BƯỚC 5: Khởi Động Toàn Bộ Hệ Thống
Chạy lệnh sau tại thư mục `/var/www/prop-saas`:
```bash
# Build và chạy ngầm toàn bộ 4 container
docker compose up -d --build

# Xem log kiểm tra:
docker compose logs -f
```

---

### 🔹 BƯỚC 6: Cấu hình Tên Miền & Nginx Reverse Proxy (SSL HTTPS)

#### 1. Cấu hình DNS (Tại nhà cung cấp tên miền của bạn):
- Bản ghi `A`: `@` ➔ Trỏ về `IP_SERVER` (Ví dụ: `propsaas.vn`)
- Bản ghi `A`: `api` ➔ Trỏ về `IP_SERVER` (Ví dụ: `api.propsaas.vn`)

#### 2. Tạo file cấu hình Nginx trên Server:
```bash
sudo nano /etc/nginx/sites-available/propsaas.conf
```

Dán nội dung cấu hình:
```nginx
# 1. Cấu hình Frontend Next.js
server {
    server_name propsaas.vn www.propsaas.vn; # Thay bằng tên miền của bạn

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}

# 2. Cấu hình Backend Go API
server {
    server_name api.propsaas.vn; # Thay bằng subdomain API của bạn

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Kích hoạt cấu hình Nginx:
```bash
sudo ln -s /etc/nginx/sites-available/propsaas.conf /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

#### 3. Cài đặt chứng chỉ SSL HTTPS miễn phí với Certbot:
```bash
sudo certbot --nginx -d propsaas.vn -d www.propsaas.vn -d api.propsaas.vn
```
Certbot sẽ tự động cài đặt SSL và cấu hình tự động gia hạn vĩnh viễn!

---

## 💾 3. Hướng dẫn Sao lưu Database Tự động (PostgreSQL Backup)

Tạo script tự động sao lưu CSDL mỗi đêm:
```bash
sudo nano /var/www/prop-saas/backup.sh
```

Dán nội dung:
```bash
#!/bin/bash
BACKUP_DIR="/var/backups/postgres"
mkdir -p $BACKUP_DIR
DATE=$(date +%Y%m%d_%H%M%S)
docker exec -t prop-postgres pg_dump -U postgres prop_saas_db > $BACKUP_DIR/db_$DATE.sql
# Xóa các bản sao lưu cũ hơn 30 ngày
find $BACKUP_DIR -type f -name "*.sql" -mtime +30 -exec rm {} \;
```

Cấp quyền thực thi và tạo Cronjob chạy lúc 2:00 AM hàng ngày:
```bash
chmod +x /var/www/prop-saas/backup.sh
(crontab -l 2>/dev/null; echo "0 2 * * * /var/www/prop-saas/backup.sh") | crontab -
```
