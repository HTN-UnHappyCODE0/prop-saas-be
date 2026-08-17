# Kế hoạch Triển khai Phase 6: Cấu hình CORS, Tích hợp VietQR & Webhook Tự động Gạch nợ

**Dự án**: Prop SaaS Backend  
**Giai đoạn**: Phase 6 — Cổng thanh toán VietQR & Mở rộng Tương thích Frontend  
**Mục tiêu**: 
1. Cấu hình **CORS Middleware** để Frontend (Next.js/React) kết nối không bị chặn.
2. Tích hợp **VietQR Động** sinh mã QR chuyển khoản chứa sẵn số tiền và mã phòng.
3. Xây dựng **Webhook Tự động Gạch nợ** khi khách chuyển khoản thành công.

---

## 1. Bản thiết kế Luồng Thanh toán Tự động (Payment Flow)

```mermaid
sequenceDiagram
    autonumber
    actor Tenant as Khách thuê phòng
    actor Landlord as Chủ nhà
    participant App as Frontend (Next.js)
    participant API as Prop SaaS Backend
    participant VietQR as VietQR.io
    participant Bank as Ngân hàng / SePay / PayOS

    Landlord->>App: Bấm "Xem Hóa đơn & QR"
    App->>API: GET /api/v1/invoices/{id}/qr
    API->>VietQR: Sinh Link mã QR chứa (STK Chủ nhà, Số tiền, Nội dung: TRO P101 T0826)
    API-->>App: Trả về {vietqr_url, total_amount, bank_info, transfer_memo}
    App-->>Tenant: Hiển thị Mã QR cho khách quét

    Tenant->>Bank: Dùng App Ngân hàng quét QR & Xác nhận Chuyển tiền
    Bank->>Bank: Tiền vào tài khoản Chủ nhà
    Bank->>API: POST /api/v1/webhooks/payment (Số tiền, Nội dung chuyển khoản)
    Note over API: 1. Khớp nội dung "TRO P101 T0826"<br/>2. Kiểm tra số tiền >= total_amount<br/>3. Tự động đổi payment_status sang 'paid'
    API-->>Bank: HTTP 200 OK (Đã gạch nợ thành công)
```

---

## 2. Các API Mới trong Phase 6

| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/invoices/{id}/qr` | Bearer Token | Lấy thông tin thanh toán & Link ảnh VietQR của hóa đơn |
| `POST` | `/api/v1/webhooks/payment` | Webhook Secret / Public | Webhook tiếp nhận biến động số dư ngân hàng để tự động đổi trạng thái hóa đơn sang `paid` |

---

## 3. Các bước Triển khai Chi tiết

1. **Bước 1 (Config)**: Bổ sung cấu hình thông tin ngân hàng (`BANK_ID`, `BANK_ACCOUNT_NO`, `BANK_ACCOUNT_NAME`, `WEBHOOK_SECRET`) vào `internal/config/config.go`.
2. **Bước 2 (Utils)**: Tạo `internal/utils/vietqr.go` sinh URL mã QR chuẩn NAPAS247.
3. **Bước 3 (Service Layer)**:
   - Thêm `GetInvoiceQR` vào `internal/service/invoice_service.go`.
   - Tạo `internal/service/webhook_service.go` xử lý đối soát và tự động gạch nợ.
4. **Bước 4 (Handler Layer)**:
   - Thêm `GetQR` vào `internal/handler/invoice.go`.
   - Tạo `internal/handler/webhook.go` nhận webhook từ cổng thanh toán.
5. **Bước 5 (Router & CORS)**:
   - Cấu hình middleware `cors.Handler` trong `cmd/api/main.go`.
   - Đăng ký route `GET /api/v1/invoices/{id}/qr` và `POST /api/v1/webhooks/payment`.
6. **Bước 6 (Verification)**: Chạy `go build ./...` và `go vet ./...`.
