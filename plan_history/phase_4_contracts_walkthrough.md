# Walkthrough: Hoàn thành Phase 4 — Module Quản lý Hợp đồng & Khách thuê

**Dự án**: Prop SaaS Backend  
**Trạng thái**: ✅ Đã triển khai và xác thực thành công (Build & Vet Pass 100%)  
**Thời gian hoàn thành**: 15/08/2026

---

## 1. Các thành phần đã triển khai trong Phase 4

### 🔹 Layer 1: Data Access (SQL Queries & SQLC)
- [internal/query/contracts.sql](file:///d:/project/bad-idea/prop-saas-be/internal/query/contracts.sql):
  - `CreateContract`: Tạo hợp đồng mới.
  - `GetContractByID`: Xem chi tiết hợp đồng theo `id` và `tenant_id`.
  - `ListContractsByTenant`: Danh sách tất cả hợp đồng của chủ nhà.
  - `ListContractsByRoom`: Danh sách hợp đồng theo phòng.
  - `UpdateContract`: Cập nhật thông tin khách thuê, tiền cọc, ngày tháng.
  - `TerminateContract`: Chấm dứt hợp đồng (`status = 'terminated'`).
  - `DeleteContract`: Xóa hợp đồng.
- [sqlc/contracts.sql.go](file:///d:/project/bad-idea/prop-saas-be/sqlc/contracts.sql.go): Tự động sinh code Go type-safe qua `sqlc generate`.

---

### 🔹 Layer 2: Helper (Utils)
- [internal/utils/date.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/date.go):
  - `StringToDate`: Chuyển chuỗi `YYYY-MM-DD` sang `pgtype.Date` (xử lý chuỗi rỗng thành `NULL`).
  - `DateToString`: Chuyển `pgtype.Date` sang chuỗi `YYYY-MM-DD`.

---

### 🔹 Layer 3: Service (Nghiệp vụ cốt lõi)
- [internal/service/contract_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/contract_service.go):
  - `CreateContract`: Sử dụng **Database Transaction (`pgx.Tx`)** để kiểm tra phòng trống ➔ Tạo hợp đồng ➔ Tự động chuyển phòng sang `occupied` ➔ Commit.
  - `TerminateContract`: Sử dụng **Database Transaction (`pgx.Tx`)** để đổi status hợp đồng thành `terminated` ➔ Tự động trả phòng về `vacant` ➔ Commit.
  - `ListContracts`, `GetContractByID`, `UpdateContract`, `DeleteContract`.

---

### 🔹 Layer 4: Handler (Tiếp nhận HTTP Request)
- [internal/handler/contract.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/contract.go):
  - `Create`: Parse JSON body, validate ngày tháng `YYYY-MM-DD`, trả về HTTP 201 Created.
  - `List`: Hỗ trợ filter theo phòng `?room_id=...`.
  - `GetByID`: Lấy chi tiết hợp đồng qua `/contracts/{id}`.
  - `Update`: Cập nhật thông tin hợp đồng.
  - `Terminate`: Gọi endpoint `/contracts/{id}/terminate`.
  - `Delete`: Xóa hợp đồng.

---

### 🔹 Layer 5: Main Router Wiring
- [cmd/api/main.go](file:///d:/project/bad-idea/prop-saas-be/cmd/api/main.go#L57-L102): Khởi tạo `ContractService`, `ContractHandler` và đăng ký 6 routes mới vào nhóm Protected V1 (`AuthMiddleware`).

---

## 2. Danh sách 6 Endpoint mới của Phase 4

| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/contracts` | Bearer Token | Ký hợp đồng mới (Phòng tự động chuyển sang `occupied`) |
| `GET` | `/api/v1/contracts` | Bearer Token | Danh sách hợp đồng (Lọc theo `?room_id=...`) |
| `GET` | `/api/v1/contracts/{id}` | Bearer Token | Xem chi tiết 1 hợp đồng |
| `PUT` | `/api/v1/contracts/{id}` | Bearer Token | Cập nhật thông tin khách thuê (CCCD, Zalo, tiền cọc...) |
| `POST` | `/api/v1/contracts/{id}/terminate` | Bearer Token | Chấm dứt hợp đồng (Phòng tự động trả về `vacant`) |
| `DELETE` | `/api/v1/contracts/{id}` | Bearer Token | Xóa hợp đồng |

---

## 3. Kết quả Kiểm thử (Verification)
- `go build ./...` ➔ **PASSED (100%)**
- `go vet ./...` ➔ **PASSED (100%)**
