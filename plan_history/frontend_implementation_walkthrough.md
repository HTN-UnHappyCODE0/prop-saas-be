# Walkthrough: Hoàn thành Frontend Next.js (`prop-sass-fe`) & Đẩy lên GitHub

**Dự án**: Prop SaaS Frontend  
**Repository**: `https://github.com/HTN-UnHappyCODE0/prop-sass-fe.git`  
**Trạng thái**: ✅ Đã phát triển toàn bộ các màn hình, kiểm tra `npm run build` thành công và đẩy lên nhánh `main`  
**Thời gian hoàn thành**: 20/08/2026

---

## 1. Các thành phần & Màn hình đã Triển khai

### 🔹 1. Kiến trúc & Tầng Cốt lõi
- **Types** (`src/types/index.ts`): Định nghĩa type-safe cho User, Tenant, Building, Room, Contract, MeterReading, Invoice, InvoiceQR.
- **API Client** (`src/lib/api.ts`): Kết nối 31 endpoints của Go Backend (`http://localhost:8080/api/v1`), tự động nạp Bearer JWT Token từ `localStorage`.
- **Auth Context** (`src/context/AuthContext.tsx`): Quản lý trạng thái đăng nhập, profile chủ nhà, thông tin Tenant và tự động phân quyền.
- **Design System** (`src/app/globals.css`): Giao diện Dark Theme hiện đại, thẻ Glassmorphism, hiệu ứng chuyển động mượt mà, thanh cuộn tùy biến.

---

### 🔹 2. Hệ thống Giao diện & Components Tái sử dụng
- `Sidebar.tsx`: Thanh điều hướng cố định với các icon Lucide, hiển thị tên Tenant và tài khoản chủ nhà.
- `Header.tsx`: Thanh tiêu đề kèm huy hiệu gói cước (`subscription_plan`) và các nút thao tác nhanh.
- `Modal.tsx`: Hộp thoại popup hiện đại hỗ trợ hiệu ứng mờ nền (backdrop blur) và phím Escape.
- `StatCard.tsx`: Thẻ chỉ số KPI với hiệu ứng gradient viền và biểu tượng nổi bật.
- `Badge.tsx`: Huy hiệu màu trạng thái phòng (`vacant`, `occupied`, `maintenance`), hợp đồng (`active`, `terminated`) và hóa đơn (`unpaid`, `paid`).
- `ProtectedRoute.tsx`: Bảo vệ các trang yêu cầu đăng nhập, tự động điều hướng về `/login` nếu chưa có token.

---

### 🔹 3. Toàn bộ 7 Phân hệ Màn hình Hoàn chỉnh

| Màn hình | Đường dẫn | Chức năng chi tiết |
| :--- | :--- | :--- |
| **Đăng Nhập** | `/login` | Đăng nhập tài khoản chủ nhà, lưu JWT token |
| **Đăng Ký** | `/register` | Đăng ký đồng thời Tenant (Tên nhà trọ) và Tài khoản Chủ sở hữu (Owner) |
| **Dashboard** | `/dashboard` | Tổng quan số tòa nhà, tỷ lệ lấp đầy phòng, doanh thu đã thu, hóa đơn cần thu, bảng tiến độ lấp đầy phòng và danh sách hóa đơn chưa thanh toán |
| **Tòa Nhà** | `/buildings` | Danh sách tòa nhà/dãy trọ, modal tạo mới, chỉnh sửa, xóa tòa nhà |
| **Phòng Trọ** | `/rooms` | Lọc theo tòa nhà, lọc theo trạng thái, lưới thẻ phòng kèm nút đổi nhanh trạng thái phòng |
| **Hợp Đồng** | `/contracts` | Ký hợp đồng thuê phòng mới (tự động chuyển phòng sang `occupied`), chấm dứt hợp đồng (tự động trả phòng về `vacant`), xem thông tin CCCD & Zalo |
| **Chốt Số Điện Nước**| `/meter-readings`| Form chốt số tự động tải số cũ tháng trước, tính số kWh và m³ tiêu thụ theo thời gian thực, bảng lịch sử chốt số |
| **Hóa Đơn & VietQR** | `/invoices` | Động cơ xuất hóa đơn tháng tự động tính tiền phòng + điện nước + phụ phí (JSONB), modal hiển thị mã VietQR động chuẩn NAPAS 247 để khách quét chuyển khoản |

---

## 2. Kết quả Build & Triển khai

### 🔹 Kiểm tra Biên dịch Next.js (Production Build)
```bash
npm run build
```
- **Kết quả**: `Compiled successfully in 2.5s`
- **Tất cả 10 routes**: `✓ Generating static pages (12/12) - 0 errors`

### 🔹 Kết quả Đẩy lên GitHub
```bash
git remote add origin https://github.com/HTN-UnHappyCODE0/prop-sass-fe.git
git branch -M main
git add .
git commit -m "feat: complete modern Next.js frontend for Prop SaaS with full API integration and VietQR"
git push -u origin main
```
- **Kết quả**: `branch 'main' set up to track 'origin/main' -> Pushed successfully!`
