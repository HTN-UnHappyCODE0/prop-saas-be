# Kế hoạch Triển khai Phase 4: Quản lý Hợp đồng & Khách thuê (Contracts & Renters)

**Dự án**: Prop SaaS Backend  
**Giai đoạn**: Phase 4 — Quản lý Hợp đồng Thuê phòng & Khách thuê  
**Mục tiêu**: Xây dựng toàn bộ hệ thống API CRUD Hợp đồng thuê phòng, tích hợp cơ chế tự động đồng bộ trạng thái phòng (`vacant` <-> `occupied`) bằng Database Transaction.

---

## 1. Bản thiết kế Nghiệp vụ & Luồng Dữ liệu (Business Flow)

Trong quản lý nhà trọ, Hợp đồng thuê là "cầu nối" giữa **Khách thuê (Renter)** và **Phòng trọ (Room)**.

```mermaid
stateDiagram-v2
    [*] --> Vacant: Tạo phòng mới (Trống)
    Vacant --> Occupied: Tạo Hợp đồng thuê mới (Status = active)
    Occupied --> Vacant: Chấm dứt Hợp đồng (Status = terminated)
    Vacant --> Maintenance: Bảo trì phòng
    Maintenance --> Vacant: Hoàn tất bảo trì
```

### ⚠️ Hai bài toán nghiệp vụ cốt lõi:
1. **Ký hợp đồng mới (Tự động biến phòng thành `occupied`)**:
   - Khi ký hợp đồng, phòng phải đang ở trạng thái `vacant`.
   - Mở **Database Transaction (`pgx.Tx`)**:
     1. Tạo bản ghi `contracts` (`status = 'active'`).
     2. Cập nhật `rooms.status = 'occupied'`.
     3. Commit transaction.
2. **Chấm dứt hợp đồng (Tự động trả phòng về `vacant`)**:
   - Khi khách trả phòng / kết thúc hợp đồng:
   - Mở **Database Transaction (`pgx.Tx`)**:
     1. Cập nhật `contracts.status = 'terminated'`.
     2. Cập nhật `rooms.status = 'vacant'`.
     3. Commit transaction.

---

## 2. Danh sách API dự kiến trong Phase 4

| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/contracts` | Bearer Token | Tạo hợp đồng thuê mới (Phòng tự động chuyển sang `occupied`) |
| `GET` | `/api/v1/contracts` | Bearer Token | Danh sách hợp đồng (Hỗ trợ lọc `?room_id=...` hoặc `?status=...`) |
| `GET` | `/api/v1/contracts/{id}` | Bearer Token | Chi tiết 1 hợp đồng |
| `PUT` | `/api/v1/contracts/{id}` | Bearer Token | Cập nhật thông tin khách thuê (Tên, SĐT, CCCD, Zalo, tiền cọc, ngày kết thúc) |
| `POST` | `/api/v1/contracts/{id}/terminate` | Bearer Token | Chấm dứt hợp đồng (Phòng tự động trả về `vacant`) |
| `DELETE` | `/api/v1/contracts/{id}` | Bearer Token | Xóa hợp đồng |

---

## 3. Chi tiết các bước Thực hiện

### 🔹 Bước 1: SQL Queries & sqlc Generation
- Mở rộng [internal/query/contracts.sql](file:///d:/project/bad-idea/prop-saas-be/internal/query/contracts.sql) với các câu truy vấn:
  - `CreateContract`
  - `GetContractByID`
  - `ListContractsByTenant`
  - `ListContractsByRoom`
  - `UpdateContract`
  - `TerminateContract`
  - `DeleteContract`
- Chạy `sqlc generate` để cập nhật [sqlc/contracts.sql.go](file:///d:/project/bad-idea/prop-saas-be/sqlc/contracts.sql.go).

### 🔹 Bước 2: Tiện ích Ngày tháng (Utils Layer)
- Tạo [internal/utils/date.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/date.go):
  - `StringToDate(s string) (pgtype.Date, error)`: Chuyển chuỗi `YYYY-MM-DD` sang `pgtype.Date`.
  - `DateToString(d pgtype.Date) string`: Chuyển `pgtype.Date` sang chuỗi `YYYY-MM-DD`.

### 🔹 Bước 3: Tầng Nghiệp vụ (Service Layer)
- Tạo [internal/service/contract_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/contract_service.go):
  - `CreateContract`: Transaction tạo contract + cập nhật trạng thái phòng sang `occupied`.
  - `TerminateContract`: Transaction đổi status hợp đồng + trả phòng về `vacant`.
  - `ListContracts`, `GetContractByID`, `UpdateContract`, `DeleteContract`.

### 🔹 Bước 4: Tầng Giao tiếp HTTP (Handler Layer)
- Tạo [internal/handler/contract.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/contract.go):
  - Parse request, validate ngày tháng `YYYY-MM-DD`, validate tiền cọc >= 0.
  - Xử lý các HTTP Status (201 Created, 200 OK, 400 Bad Request, 404 Not Found, 409 Conflict).

### 🔹 Bước 5: Main Router Wiring
- Đăng ký `ContractService`, `ContractHandler` và các route vào nhóm Protected V1 trong [cmd/api/main.go](file:///d:/project/bad-idea/prop-saas-be/cmd/api/main.go).

### 🔹 Bước 6: Kiểm tra & Xác nhận (Verification)
- Chạy `go build ./...` và `go vet ./...`.
