# Kế hoạch Triển khai Frontend Next.js cho Prop SaaS (`prop-sass-fe`)

**Dự án**: Prop SaaS Frontend  
**Repository**: `https://github.com/HTN-UnHappyCODE0/prop-sass-fe.git`  
**Công nghệ**: Next.js 15 (App Router), TypeScript, Lucide Icons, Glassmorphic Design System  
**Mục tiêu**: Xây dựng toàn bộ giao diện quản lý nhà trọ kết nối 31 RESTful APIs của Backend Go và đẩy lên GitHub.

---

## 1. Kiến trúc Giao diện & Design System

```mermaid
graph TD
    App[Next.js 15 App Router / TypeScript]
    
    subgraph Core [Tầng Cốt lõi]
        AuthCtx[AuthContext / Token Storage]
        ApiClient[API Client / Fetch Wrapper]
        DesignTokens[Modern Dark & Glassmorphism Design System]
    end

    subgraph Pages [Các Phân hệ Giao diện]
        AuthPage["🔐 Đăng nhập & Đăng ký Chủ nhà"]
        DashPage["📊 Dashboard Tổng quan (Tỷ lệ lấp đầy, Doanh thu, Cảnh báo nợ)"]
        BuildPage["🏢 Quản lý Tòa nhà (CRUD Tòa nhà)"]
        RoomPage["🚪 Quản lý Phòng trọ (Lọc tòa nhà, Trạng thái phòng)"]
        ContractPage["📝 Hợp đồng & Khách thuê (Ký hợp đồng, Trả phòng)"]
        MeterPage["⚡ Chốt số Điện/Nước (Tự điền số cũ, Tính số tiêu thụ)"]
        InvoicePage["🧾 Hóa đơn & VietQR (Tự tính tiền, Quét mã QR thanh toán)"]
    end

    App --> Core
    Core --> Pages
    Pages --> BackendGo["🚀 Go Backend API (localhost:8080)"]
```

---

## 2. Chi tiết các Màn hình Giao diện

### 🔹 1. Đăng nhập & Đăng ký (`/login`, `/register`)
- Giao diện Glassmorphic hiện đại, gradient tinh tế.
- Đăng ký đồng thời Tenant (Tên nhà trọ) và Tài khoản Chủ nhà (Owner).
- Lưu trữ JWT Token an toàn vào `localStorage` và tự động điều hướng sang `/dashboard`.

### 🔹 2. Dashboard Tổng quan (`/dashboard`)
- **KPI Cards**: Tổng số tòa nhà, Tổng số phòng, Số phòng đang thuê (`occupied`), Số phòng trống (`vacant`), Doanh thu tháng.
- **Biểu đồ tỷ lệ lấp đầy phòng** (Occupancy Rate).
- **Danh sách hóa đơn chưa thanh toán** cần thu tiền trong tháng.

### 🔹 3. Quản lý Tòa nhà (`/buildings`)
- Bảng danh sách các tòa nhà với địa chỉ, số tầng, số phòng.
- Modal Thêm mới / Chỉnh sửa / Xóa tòa nhà.

### 🔹 4. Quản lý Phòng trọ (`/rooms`)
- Bộ lọc theo từng Tòa nhà.
- Hiển thị dạng lưới thẻ phòng (Room Grid Cards) với Badge màu trực quan:
  - 🟢 `vacant` (Phòng trống)
  - 🔵 `occupied` (Đang thuê)
  - 🟡 `maintenance` (Đang sửa chữa)
- Cập nhật nhanh trạng thái và giá thuê gốc.

### 🔹 5. Quản lý Hợp đồng & Khách thuê (`/contracts`)
- Danh sách hợp đồng đang hiệu lực và đã chấm dứt.
- Form Ký hợp đồng mới (chọn phòng trống, nhập CCCD, SĐT, Zalo, Tiền cọc) ➔ Tự động chuyển phòng sang `occupied`.
- Nút "Chấm dứt hợp đồng" ➔ Tự động trả phòng về `vacant`.

### 🔹 6. Chốt số Điện / Nước (`/meter-readings`)
- Chọn phòng ➔ Hệ thống tự động gọi API `GET /meter-readings/latest` để điền sẵn chỉ số điện/nước cũ.
- Tự động tính số kWh điện và m³ nước tiêu thụ theo thời gian thực khi chủ nhà nhập số mới.
- Kiểm tra tính hợp lệ `số mới >= số cũ`.

### 🔹 7. Hóa đơn & VietQR Động (`/invoices`)
- Danh sách hóa đơn tháng, lọc theo trạng thái `unpaid` / `paid`.
- **Modal Xuất Hóa đơn Thông minh**:
  - Chọn phòng ➔ Tự động lấy tiền phòng, tiền điện, tiền nước từ phiếu chốt số.
  - Cho phép thêm phụ phí linh hoạt (Wifi, Rác, Gửi xe...).
- **Modal VietQR Thanh toán**:
  - Hiển thị mã QR ngân hàng chuẩn NAPAS 247 gắn đúng số tiền và cú pháp `TRO P101 T0826`.
  - Nút sao chép nội dung chuyển khoản và nút cập nhật trạng thái "Đã thanh toán".

---

## 3. Kế hoạch Triển khai Chi tiết

1. **Khởi tạo Next.js**:
   - Khởi tạo Next.js App Router TypeScript trong thư mục `d:\project\bad-idea\prop-sass-fe`.
   - Cài đặt `lucide-react` cho hệ thống icon cao cấp.
2. **Xây dựng Foundation**:
   - `src/lib/api.ts`: API Client giao tiếp với Backend `http://localhost:8080/api/v1`.
   - `src/context/AuthContext.tsx`: State quản lý đăng nhập và thông tin Tenant.
   - `src/app/globals.css`: Thiết lập Design System hiện đại (Modern Dark Mode, Gradients, Card Glassmorphism, Responsive Sidebar).
3. **Xây dựng Layout & Components**:
   - `Sidebar.tsx`, `Header.tsx`, `Modal.tsx`, `StatCard.tsx`, `Badge.tsx`.
4. **Xây dựng Toàn bộ 7 Phân hệ Trang**:
   - Login, Register, Dashboard, Buildings, Rooms, Contracts, Meter Readings, Invoices & VietQR.
5. **Kiểm thử & Build Production**:
   - Chạy `npm run build` để kiểm tra toàn bộ TypeScript và compile Next.js không lỗi.
6. **Git & Push GitHub**:
   - Khởi tạo Git repo, commit toàn bộ mã nguồn và push lên `https://github.com/HTN-UnHappyCODE0/prop-sass-fe.git`.
