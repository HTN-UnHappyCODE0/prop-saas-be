# Walkthrough: Hoàn thành Phase 3 — Module Quản lý Tòa nhà & Phòng trọ

**Dự án**: Prop SaaS Backend  
**Trạng thái**: ✅ Đã triển khai và xác thực thành công (Build & Vet Pass 100%)  
**Thời gian hoàn thành**: 14/08/2026

---

## 1. Các thành phần đã triển khai

### 🔹 Layer 1: Data Access (SQL Queries & SQLC)
- [internal/query/buildings.sql](file:///d:/project/bad-idea/prop-saas-be/internal/query/buildings.sql):
  - `CreateBuilding`: Thêm tòa nhà mới kèm `tenant_id`.
  - `GetBuildingByID`: Lấy chi tiết tòa nhà theo `id` và `tenant_id`.
  - `ListBuildingsByTenant`: Danh sách tòa nhà của `tenant_id`.
  - `UpdateBuilding`: Sửa tên, địa chỉ, tọa độ.
  - `DeleteBuilding`: Xóa tòa nhà.
- [internal/query/rooms.sql](file:///d:/project/bad-idea/prop-saas-be/internal/query/rooms.sql):
  - `CreateRoom`: Thêm phòng mới kèm `tenant_id`, `building_id`, `room_number`, `base_price`, `status`.
  - `GetRoomByID`: Lấy chi tiết phòng theo `id` và `tenant_id`.
  - `ListRoomsByBuilding`: Lấy danh sách phòng theo tòa nhà.
  - `ListRoomsByTenant`: Lấy toàn bộ phòng của chủ nhà.
  - `UpdateRoom`: Cập nhật thông tin phòng.
  - `UpdateRoomStatus`: Cập nhật trạng thái (`vacant`, `occupied`, `maintenance`).
  - `DeleteRoom`: Xóa phòng.
- [sqlc/](file:///d:/project/bad-idea/prop-saas-be/sqlc): Tự động sinh code Go type-safe qua `sqlc generate`.

---

### 🔹 Layer 2: Helper (Utils)
- [internal/utils/numeric.go](file:///d:/project/bad-idea/prop-saas-be/internal/utils/numeric.go):
  - `Float64ToNumeric`: Chuyển đổi `float64` sang `pgtype.Numeric`.
  - `NumericToFloat64`: Chuyển đổi `pgtype.Numeric` sang `float64`.

---

### 🔹 Layer 3: Service (Nghiệp vụ cốt lõi)
- [internal/service/building_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/building_service.go):
  - `CreateBuilding`, `ListBuildings`, `GetBuildingByID`, `UpdateBuilding`, `DeleteBuilding`.
- [internal/service/room_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/room_service.go):
  - `CreateRoom`: Kiểm tra tòa nhà cha có tồn tại và thuộc sở hữu của `tenant_id` trước khi tạo phòng.
  - `ListRoomsByBuilding`, `ListRoomsByTenant`, `GetRoomByID`, `UpdateRoom`, `UpdateRoomStatus`, `DeleteRoom`.

---

### 🔹 Layer 4: Handler (Tiếp nhận HTTP Request)
- [internal/handler/building.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/building.go): Xử lý các request cho Tòa nhà.
- [internal/handler/room.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/room.go): Xử lý các request cho Phòng trọ (hỗ trợ filter `?building_id=...`).

---

### 🔹 Layer 5: Main Router Wiring
- [cmd/api/main.go](file:///d:/project/bad-idea/prop-saas-be/cmd/api/main.go#L48-L88): Đăng ký toàn bộ 11 Endpoint của Tòa nhà & Phòng trọ vào nhóm Protected V1 (`AuthMiddleware`).

---

## 2. Danh sách 11 Endpoint mới của Phase 3

| Method | Endpoint | Quyền hạn | Mô tả |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/buildings` | Bearer Token | Tạo tòa nhà mới |
| `GET` | `/api/v1/buildings` | Bearer Token | Danh sách tất cả tòa nhà |
| `GET` | `/api/v1/buildings/{id}` | Bearer Token | Xem chi tiết 1 tòa nhà |
| `PUT` | `/api/v1/buildings/{id}` | Bearer Token | Cập nhật thông tin tòa nhà |
| `DELETE` | `/api/v1/buildings/{id}` | Bearer Token | Xóa tòa nhà |
| `POST` | `/api/v1/rooms` | Bearer Token | Tạo phòng trọ mới |
| `GET` | `/api/v1/rooms` | Bearer Token | Lấy tất cả phòng (hoặc lọc `?building_id=...`) |
| `GET` | `/api/v1/rooms/{id}` | Bearer Token | Xem chi tiết 1 phòng |
| `PUT` | `/api/v1/rooms/{id}` | Bearer Token | Cập nhật số phòng, giá thuê, trạng thái |
| `PATCH` | `/api/v1/rooms/{id}/status` | Bearer Token | Cập nhật nhanh trạng thái (`vacant`, `occupied`, `maintenance`) |
| `DELETE` | `/api/v1/rooms/{id}` | Bearer Token | Xóa phòng |
