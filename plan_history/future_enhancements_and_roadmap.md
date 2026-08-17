# Lộ trình Hoàn thiện & Nâng cấp Hệ thống (Prop SaaS Backend)

**Dự án**: Prop SaaS Backend  
**Thời gian đánh giá**: 17/08/2026  
**Mục tiêu**: Bảng tổng kết các tính năng đã hoàn thành và danh sách các hạng mục quan trọng cần làm tiếp theo để đưa hệ thống vào vận hành thực tế (Production-Ready).

---

## 📊 1. Tổng kết Những gì Đã Hoàn Thành (Current Milestones)

| Giai đoạn | Tính năng | Trạng thái |
| :--- | :--- | :--- |
| **Phase 1** | Foundation, CSDL Multi-tenant (7 migrations), Connection Pool, Chi Router, Logger | ✅ Hoàn thành |
| **Phase 2** | Authentication (Đăng ký Tenant + Owner với DB Transaction, Đăng nhập Bcrypt + JWT, `/me`) | ✅ Hoàn thành |
| **Phase 3** | Quản lý Bất động sản (CRUD Tòa nhà `buildings`, CRUD Phòng trọ `rooms`) | ✅ Hoàn thành |
| **Phase 4** | Quản lý Khách thuê & Hợp đồng (Đồng bộ tự động trạng thái phòng `vacant` ⇋ `occupied` qua Transaction) | ✅ Hoàn thành |
| **Phase 5** | Chốt số Điện/Nước & Động cơ Tự động Tính Hóa đơn tháng (`invoices` + `JSONB` chi phí khác) | ✅ Hoàn thành |
| **Docs** | Tài liệu `README.md` & Bộ cẩm nang học tập `plan_history/` | ✅ Hoàn thành |

---

## 🚀 2. Các Hạng mục Cần Làm Tiếp theo (Next Steps & Enhancements)

Các đầu việc được sắp xếp theo mức độ ưu tiên từ cao xuống thấp:

```mermaid
flowchart TD
    subgraph P1 [ƯU TIÊN 1: Kết nối Frontend & Thanh toán]
        A["1. Middleware CORS\n(Để Frontend Next.js gọi được API)"]
        B["2. Tích hợp VietQR\n(Sinh mã QR thanh toán theo từng hóa đơn)"]
        C["3. Webhook Tự động Gạch nợ\n(SePay / Casso / PayOS)"]
    end

    subgraph P2 [ƯU TIÊN 2: Nghiệp vụ SaaS & Phân quyền]
        D["4. Giới hạn Gói cước (Subscription Plan)\n(Gói Basic tối đa 5 phòng, Super không giới hạn)"]
        E["5. Phân quyền chi tiết (RBAC)\n(Owner, Manager, Staff)"]
    end

    subgraph P3 [ƯU TIÊN 3: Tiện ích & Nâng cao]
        F["6. Upload File / Ảnh (S3/Cloudinary)\n(Ảnh CCCD, ảnh phòng, ảnh công tơ)"]
        G["7. Xuất file PDF / Gửi Hóa đơn qua Zalo ZNS"]
    end

    subgraph P4 [ƯU TIÊN 4: Đóng gói & Triển khai Production]
        H["8. Dockerfile & Docker Compose"]
        I["9. Unit Tests & CI/CD Pipeline"]
    end

    P1 --> P2 --> P3 --> P4
```

---

### 🟢 NHÓM 1: KẾT NỐI FRONTEND & THANH TOÁN (Cần làm ngay)

#### 1. Cấu hình Middleware CORS (Cross-Origin Resource Sharing)
* **Vấn đề**: Khi bạn dựng giao diện Frontend (Next.js / React / Vue) chạy ở cổng `localhost:3000`, trình duyệt sẽ chặn không cho gọi vào Backend `localhost:8080` nếu chưa bật CORS.
* **Cần làm**: Thêm middleware `cors` của Chi router để cho phép Frontend gửi request và truyền Header `Authorization`.

#### 2. Tích hợp Chuẩn VietQR Động
* **Mục tiêu**: Khi xuất hóa đơn tháng, hệ thống tạo ra chuỗi / mã QR VietQR chuẩn NAPAS 247 chứa:
  - Ngân hàng & Số tài khoản của Chủ nhà.
  - Số tiền chính xác của hóa đơn (`total_amount`).
  - Nội dung chuyển khoản cố định (Ví dụ: `TRO P101 T0826`).
* **Lợi ích**: Khách thuê quét mã QR trên App ngân hàng là tiền và nội dung tự động điền đúng 100%, không lo chuyển nhầm số tiền.

#### 3. Webhook Tự động Gạch nợ (Auto Reconciliation)
* **Mục tiêu**: Tích hợp với dịch vụ lắng nghe biến động số dư ngân hàng (như SePay, Casso, hoặc PayOS).
* **Luồng xử lý**: Khi khách chuyển khoản thành công ➔ Webhook gửi tín hiệu về Backend ➔ Backend tự động chuyển `invoices.payment_status` từ `unpaid` sang `paid` ngay lập tức mà chủ nhà không cần kiểm tra tài khoản thủ công.

---

### 🟡 NHÓM 2: MÔ HÌNH KINH DOANH SAAS & PHÂN QUYỀN (RBAC)

#### 4. Kiểm soát Giới hạn Gói cước (`subscription_plan`)
* Theo thiết kế tại [db.md](file:///d:/project/bad-idea/prop-saas-be/db.md#L21):
  - Gói `basic`: Giới hạn tối đa 5 phòng trọ.
  - Gói `super`: Không giới hạn số phòng.
* **Cần làm**: Khi gọi API `POST /api/v1/rooms`, kiểm tra số lượng phòng hiện tại của Tenant. Nếu vượt quá gói thuê bao thì chặn lại và yêu cầu nâng cấp gói.

#### 5. Phân quyền theo Vai trò Người dùng (RBAC)
* Bảng `users` có 3 vai trò: `owner`, `manager`, `staff`.
* **Cần làm**: Viết middleware phân quyền:
  - `owner`: Toàn quyền.
  - `manager`: Được quản lý phòng, hợp đồng, hóa đơn nhưng không được xóa nhà trọ, không được thêm/xóa user.
  - `staff`: Chỉ được ghi chỉ số điện nước và xem danh sách phòng.

---

### 🔵 NHÓM 3: TIỆN ÍCH & TRẢI NGHIỆM NGƯỜI DÙNG

#### 6. Upload Ảnh Phòng & Ảnh CCCD Khách thuê
* Tích hợp lưu trữ đám mây (AWS S3, Cloudinary hoặc MinIO) để:
  - Tải ảnh CCCD 2 mặt của người thuê (phục vụ đăng ký tạm trú).
  - Tải ảnh thực tế của từng căn phòng.
  - Tải ảnh chụp đồng hồ điện/nước làm bằng chứng minh bạch cho khách.

#### 7. Xuất Hóa đơn PDF & Gửi Thông báo Zalo ZNS
* Tự động sinh file PDF hóa đơn tiền nhà đẹp mắt gửi cho khách.
* Tích hợp Zalo Notification Service (ZNS) gửi link hóa đơn thẳng vào Zalo số điện thoại người thuê khi chủ nhà bấm "Xuất hóa đơn".

---

### 🟣 NHÓM 4: ĐÓNG GÓI & DEVOPS PRODUCTION

#### 8. Dockerfile & Docker Compose
* Tạo `Dockerfile` Multi-stage build (biên dịch Go thành 1 file binary siêu nhẹ ~15MB trên nền Alpine/Scratch).
* Tạo `docker-compose.yml` gồm 2 container: `prop-saas-api` và `postgres-db` để ai cũng có thể kéo code về và chạy ngay bằng 1 lệnh:
  ```bash
  docker compose up -d
  ```

#### 9. Unit Testing & CI/CD
* Viết Unit Tests cho các Service logic quan trọng (`auth_service_test.go`, `invoice_service_test.go`).
* Thiết lập GitHub Actions để tự động kiểm tra `go test` và `go build` mỗi khi đẩy code lên repository.
