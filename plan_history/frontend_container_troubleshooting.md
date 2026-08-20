# Hướng dẫn Khắc phục Lỗi Truy cập Frontend (Port 3000)

**Dự án**: Prop SaaS  
**Hiện trạng**:
- ✅ Backend API: `http://aisharesafe.ddns.net:8081/api/v1/health` ➔ **Đã chạy thành công!**
- ❌ Frontend UI: `http://aisharesafe.ddns.net:3000` ➔ **Chưa truy cập được.**

---

## 🔍 1. Phân tích Nguyên nhân từ `docker ps`

Trong danh sách `docker ps` của bạn:
```text
c968c8a4e90e   prop-saas-api    ...   Up 7 minutes   0.0.0.0:8081->8080/tcp   prop-api
```
👉 **Container `prop-frontend` hoàn toàn chưa có trong danh sách đang chạy!**

Có 2 khả năng chính:
1. Bạn chưa khởi động service `frontend` (hoặc mới chỉ chạy `docker compose up -d api`).
2. Container `prop-frontend` gặp lỗi khi build hoặc bị thoát (`Exited`) ngay sau khi chạy.
3. Cổng `3000` chưa được Port Forwarding trên Router nhà mạng.

---

## 🛠️ 2. Các Bước Khắc phục Nhanh trên Server

### 🔹 Bước 1: Kiểm tra container bị tắt (nếu có)
Trên server, chạy lệnh:
```bash
docker ps -a | grep prop
```
- Nếu thấy `prop-frontend` ở trạng thái `Exited`, xem log lỗi bằng:
  ```bash
  docker logs prop-frontend
  ```

---

### 🔹 Bước 2: Đảm bảo đã clone Frontend vào thư mục `frontend`
Kiểm tra xem thư mục `frontend` đã có mã nguồn chưa:
```bash
cd ~/prop-saas
ls -la
```
Nếu chưa có thư mục `frontend`, clone về:
```bash
git clone https://github.com/HTN-UnHappyCODE0/prop-sass-fe.git frontend
```
Nếu đã có, kéo bản mới nhất về:
```bash
cd ~/prop-saas/frontend
git pull origin main
```

---

### 🔹 Bước 3: Build và Khởi động Container Frontend
Quay lại thư mục `~/prop-saas` và chạy riêng Frontend:
```bash
cd ~/prop-saas
docker compose up -d --build frontend
```

Sau khi chạy xong, gõ `docker ps` kiểm tra. Bạn sẽ thấy:
```text
prop-frontend   ...   Up ...   0.0.0.0:3000->3000/tcp   prop-frontend
```

---

### 🔹 Bước 4: Kiểm tra Port Forwarding trên Router Wifi
Đảm bảo bạn đã thêm luật mở cổng cho Frontend trên Router:
- **Service Name**: Prop-Frontend
- **External Port**: `3000`
- **Internal Port**: `3000`
- **Internal IP**: `192.168.0.159`
- **Protocol**: `TCP` (hoặc `ALL`)

---

## 🚀 3. Thử Nghiệm Truy Cập
1. Thử truy cập từ trong mạng LAN: `http://192.168.0.159:3000`
2. Thử truy cập từ ngoài Internet (4G / mạng khác): `http://aisharesafe.ddns.net:3000`
