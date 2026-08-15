# Hoàn thiện Tầng Nghiệp vụ `contract_service.go` (Phase 4)

**Dự án**: Prop SaaS Backend  
**File**: `internal/service/contract_service.go`  
**Trạng thái**: ✅ Đã code hoàn chỉnh và xác thực thành công (`go build ./...` Pass 100%)  
**Thời gian**: 15/08/2026

---

## 🛠️ Tóm tắt các Hàm Nghiệp vụ Đã Xây Dựng

### 1. `CreateContract` (Tạo Hợp đồng & Tự động Đổi phòng sang `occupied`)
- **Luồng xử lý với Database Transaction (`pgx.Tx`)**:
  1. Parse `tenantIDStr` và `input.RoomID` sang UUID.
  2. Parse `StartDate` và `EndDate` bằng `utils.StringToDate`.
  3. Mở Transaction: `tx, err := s.pool.Begin(ctx)`.
  4. **Kiểm tra phòng**: Truy vấn phòng bằng `qtx.GetRoomByID`. Nếu phòng không tồn tại hoặc `room.Status != "vacant"`, từ chối tạo hợp đồng ngay lập tức.
  5. **Tạo hợp đồng**: Gọi `qtx.CreateContract` với `status = 'active'`.
  6. **Đổi trạng thái phòng**: Gọi `qtx.UpdateRoomStatus` đổi phòng sang `status = 'occupied'`.
  7. **Commit Transaction**: `tx.Commit(ctx)`.

---

### 2. `TerminateContract` (Chấm dứt Hợp đồng & Tự động Trả phòng về `vacant`)
- **Luồng xử lý với Database Transaction (`pgx.Tx`)**:
  1. Mở Transaction `tx`.
  2. Kiểm tra hợp đồng hiện tại. Nếu `status == "terminated"` thì báo lỗi hợp đồng đã kết thúc trước đó.
  3. Chấm dứt hợp đồng: Gọi `qtx.TerminateContract` đổi `status = 'terminated'`.
  4. **Trả phòng về trạng thái trống**: Gọi `qtx.UpdateRoomStatus` đổi phòng tương ứng về `status = 'vacant'` (sẵn sàng đón khách mới).
  5. **Commit Transaction**: `tx.Commit(ctx)`.

---

### 3. Các hàm CRUD khác
- `ListContracts`: Lấy danh sách hợp đồng (hỗ trợ lọc theo từng phòng qua `roomIDStr` hoặc lấy tất cả của tenant).
- `GetContractByID`: Lấy chi tiết 1 hợp đồng.
- `UpdateContract`: Cập nhật thông tin người thuê, CCCD, Zalo, tiền cọc, ngày hết hạn.
- `DeleteContract`: Xóa hợp đồng khỏi hệ thống.
