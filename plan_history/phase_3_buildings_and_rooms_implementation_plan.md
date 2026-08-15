# Kế hoạch Triển khai Phase 3: Quản lý Tòa nhà (Buildings) & Phòng trọ (Rooms)

**Dự án**: Prop SaaS Backend  
**Giai đoạn**: Phase 3 — Quản lý Bất động sản & Cơ sở vật chất  
**Mục tiêu**: Xây dựng toàn bộ hệ thống API CRUD (Tạo, Đọc, Sửa, Xóa) cho Tòa nhà và Phòng trọ, đảm bảo phân lập dữ liệu tuyệt đối theo `tenant_id`.

---

## 1. Bản thiết kế Nghiệp vụ & Quyền dữ liệu (Multi-tenant Scoping)

Trong mô hình SaaS:
- Một Chủ nhà (`Tenant`) có thể sở hữu nhiều **Tòa nhà (`Buildings`)**.
- Mỗi **Tòa nhà** có thể chứa nhiều **Phòng trọ (`Rooms`)**.
- ⚠️ **Nguyên tắc bảo mật**: Mọi câu lệnh `SELECT`, `UPDATE`, `DELETE` phòng hay tòa nhà BẮT BUỘC phải kiểm tra `tenant_id = $tenant_id_from_token` để ngăn chặn chủ nhà A thao tác lên dữ liệu của chủ nhà B.

```mermaid
erDiagram
    TENANTS ||--o{ BUILDINGS : "sở hữu (1-N)"
    BUILDINGS ||--o{ ROOMS : "chứa (1-N)"
    TENANTS ||--o{ ROOMS : "phân quyền trực tiếp (tenant_id)"

    BUILDINGS {
        uuid id PK
        uuid tenant_id FK
        string name
        text address
        decimal latitude
        decimal longitude
    }

    ROOMS {
        uuid id PK
        uuid tenant_id FK
        uuid building_id FK
        string room_number
        decimal base_price
        string status "vacant | occupied | maintenance"
    }
```

---

## 2. Các API cần xây dựng trong Phase 3

### 🏢 Module Tòa nhà (Buildings)
| Method | Endpoint | Mục đích |
| :--- | :--- | :--- |
| `POST` | `/api/v1/buildings` | Tạo tòa nhà mới |
| `GET` | `/api/v1/buildings` | Danh sách tất cả tòa nhà của chủ nhà hiện tại |
| `GET` | `/api/v1/buildings/{id}` | Xem chi tiết 1 tòa nhà |
| `PUT` | `/api/v1/buildings/{id}` | Sửa tên, địa chỉ, tọa độ tòa nhà |
| `DELETE` | `/api/v1/buildings/{id}` | Xóa tòa nhà (Cascade xóa các phòng bên trong) |

### 🚪 Module Phòng trọ (Rooms)
| Method | Endpoint | Mục đích |
| :--- | :--- | :--- |
| `POST` | `/api/v1/rooms` | Tạo phòng mới thuộc một tòa nhà |
| `GET` | `/api/v1/rooms` | Lấy toàn bộ phòng (hỗ trợ query param `?building_id=...`) |
| `GET` | `/api/v1/rooms/{id}` | Xem chi tiết 1 phòng |
| `PUT` | `/api/v1/rooms/{id}` | Cập nhật số phòng, giá thuê gốc, trạng thái |
| `PATCH` | `/api/v1/rooms/{id}/status` | Cập nhật nhanh trạng thái (`vacant`, `occupied`, `maintenance`) |
| `DELETE` | `/api/v1/rooms/{id}` | Xóa phòng (chỉ xóa khi chưa có hợp đồng ràng buộc) |

---

## 3. Các bước Triển khai Tuần tự (Step-by-Step)

1. **Bước 1 (Data Layer)**: Bổ sung câu lệnh SQL CRUD đầy đủ trong `internal/query/buildings.sql` và `internal/query/rooms.sql`, sau đó chạy `sqlc generate`.
2. **Bước 2 (Utils Layer)**: Viết helper `internal/utils/numeric.go` để chuyển đổi kiểu tiền tệ/tọa độ (`pgtype.Numeric` <-> `float64`).
3. **Bước 3 (Service Layer)**:
   - `BuildingService`: Xử lý logic tạo, lấy danh sách, kiểm tra tòa nhà thuộc tenant.
   - `RoomService`: Xử lý logic tạo phòng (kiểm tra tòa nhà cha có tồn tại và thuộc tenant không, kiểm tra trùng số phòng).
4. **Bước 4 (Handler Layer)**:
   - `BuildingHandler`: Nhận HTTP request, validate, gọi BuildingService.
   - `RoomHandler`: Nhận HTTP request, validate, gọi RoomService.
5. **Bước 5 (Router Wiring)**: Gắn toàn bộ route mới vào nhóm Protected V1 trong `cmd/api/main.go`.
6. **Bước 6 (Verification)**: Chạy `go build ./...` và `go vet ./...` kiểm tra toàn bộ hệ thống.
