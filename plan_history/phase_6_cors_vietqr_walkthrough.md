# Walkthrough: Hoàn thành Phase 6 — CORS, VietQR & Webhook Tự động Gạch nợ

**Dự án**: Prop SaaS Backend  
**Trạng thái**: ✅ Đã triển khai và kiểm thử thành công (Build & Vet Pass 100%)  
**Thời gian hoàn thành**: 17/08/2026

---

## 1. Các thành phần đã triển khai trong Phase 6

### 🔹 Layer 1: CORS Middleware (Tương thích Frontend)
- Đã cài đặt thư viện `github.com/go-chi/cors`.
- Cấu hình global middleware trong [cmd/api/main.go](file:///d:/project/bad-idea/prop-saas-be/cmd/api/main.go#L76-L85):
  - Cho phép kết nối từ mọi frontend (`http://localhost:3000`, `http://localhost:5173`...).
  - Hỗ trợ toàn bộ phương thức HTTP: `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`.
  - Cho phép các header quan trọng: `Authorization`, `Content-Type`, `X-Webhook-Secret`...

---

### 🔹 Layer 2: VietQR Utilities
- [internal/utils/vietqr.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/vietqr.go):
  - `GenerateVietQRUrl`: Sinh URL ảnh mã QR chuẩn NAPAS247 qua VietQR.io với đầy đủ số tiền và cú pháp chuyển khoản.
  - `GenerateInvoiceMemo`: Sinh cú pháp chuyển khoản chuẩn cố định, ví dụ: `TRO P101 T0826` (Phòng 101 tháng 08/2026).

---

### 🔹 Layer 3: Cấu hình Ngân hàng (Config)
- [internal/config/config.go](file:///d:/project/bad-idea/prop-saas-be/internal/config/config.go):
  - `BANK_ID`: Mã ngân hàng (ví dụ `MB`, `VCB`, `TCB`).
  - `BANK_ACCOUNT_NO`: Số tài khoản ngân hàng của chủ nhà.
  - `BANK_ACCOUNT_NAME`: Tên chủ tài khoản thụ hưởng.
  - `PAYMENT_WEBHOOK_SECRET`: Khóa bí mật bảo vệ webhook.

---

### 🔹 Layer 4: Lấy thông tin VietQR của Hóa đơn (Invoice QR)
- [internal/service/invoice_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/invoice_service.go#L198-L255):
  - Thêm phương thức `GetInvoiceQR(ctx, tenantID, invoiceID)`.
  - Tự động lấy tiền phòng, hợp đồng, phòng trọ, tạo memo chuẩn `TRO P101 T0826` và sinh link ảnh QR.
- [internal/handler/invoice.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/invoice.go#L143-L167):
  - Thêm endpoint `GET /api/v1/invoices/{id}/qr`.

---

### 🔹 Layer 5: Webhook Tự động Gạch nợ (Payment Webhook)
- [internal/service/webhook_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/webhook_service.go):
  - `ProcessPaymentWebhook`: Trích xuất biểu thức chính quy `TRO <ROOM> T<MM><YY>` từ nội dung chuyển khoản.
  - Tự động tìm hóa đơn khớp với phòng và tháng/năm đó.
  - Kiểm tra `amount_paid >= total_amount`.
  - Tự động cập nhật `payment_status` từ `unpaid` sang `paid`.
- [internal/handler/webhook.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/webhook.go):
  - Tiếp nhận `POST /api/v1/webhooks/payment` từ các cổng SePay / PayOS / Casso.

---

## 2. Danh sách 2 Endpoint mới của Phase 6

| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/invoices/{id}/qr` | Bearer Token | Lấy thông tin tài khoản ngân hàng & Link ảnh VietQR động của hóa đơn |
| `POST` | `/api/v1/webhooks/payment` | Public / Webhook | Webhook tiếp nhận biến động số dư ngân hàng để tự động gạch nợ hóa đơn (`paid`) |

---

## 3. Kết quả Kiểm thử (Verification)
- `go build ./...` ➔ **PASSED (100%)**
- `go vet ./...` ➔ **PASSED (100%)**
