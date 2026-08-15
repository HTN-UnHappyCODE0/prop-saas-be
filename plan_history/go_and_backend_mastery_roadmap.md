# Cẩm nang Nhập môn: Làm chủ Ngôn ngữ Go & Tư duy Kiến trúc Backend

**Dành cho**: Lập trình viên mới bắt đầu học Backend và ngôn ngữ Go  
**Mục tiêu**: Giải mã toàn bộ cú pháp Go và tư duy hệ thống đang được dùng trong dự án `prop-saas-be`.

---

## 🏛️ PHẦN 1: TƯ DUY HỆ THỐNG — Ẩn dụ "Mô hình Nhà hàng"

Khi mới học Backend, bạn sẽ thấy choáng ngợp vì tại sao một việc đơn giản như "lưu người dùng" lại phải đi qua `main.go`, `middleware`, `handler`, `service`, `sqlc`... 
Hãy tưởng tượng hệ thống Backend này giống như một **Nhà hàng cao cấp**:

| Trong Nhà hàng | Trong Dự án Backend của bạn | File thực tế | Nhiệm vụ |
| :--- | :--- | :--- | :--- |
| **Cổng vào & Bảo vệ** | **Chi Router & Middleware** | [auth.go (middleware)](file:///d:/project/bad-idea/prop-saas-be/internal/middleware/auth.go) | Kiểm tra vé vào cửa (JWT Token). Không có vé ➔ Mời ra ngoài (401 Unauthorized). |
| **Bồi bàn (Phục vụ)** | **Handler Layer** | [auth.go (handler)](file:///d:/project/bad-idea/prop-saas-be/internal/handler/auth.go) | Nhận menu từ khách (Parse JSON), kiểm tra món có hợp lệ không, mang order vào bếp. |
| **Bếp trưởng** | **Service Layer** | [auth_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/auth_service.go) | Nấu món (Nghiệp vụ): Băm mật khẩu, mở Transaction, kết hợp các bảng, sinh Token. |
| **Thủ kho / Tủ đông** | **Database & SQLC** | [sqlc/](file:///d:/project/bad-idea/prop-saas-be/sqlc) & PostgreSQL | Nơi cất giữ nguyên liệu/dữ liệu thực tế. Chỉ Bếp trưởng mới được quyền yêu cầu lấy/ghi. |
| **Dụng cụ bếp** | **Utils** | [internal/utils/](file:///d:/project/bad-idea/prop-saas-be/internal/utils) | Dao, thớt, gia vị (Bcrypt, JWT, UUID helper) dùng lại ở mọi nơi. |

---

## 🧩 PHẦN 2: GIẢI MÃ 6 CÚ PHÁP GO CỐT LÕI XUẤT HIỆN TRONG DỰ ÁN

Nếu bạn nắm vững 6 đặc trưng cú pháp dưới đây, bạn sẽ **đọc hiểu 90% code Go** trong dự án này:

---

### 1. Con trỏ (Pointer `*`) và Truyền tham chiếu
- **Cú pháp trong dự án**: `func NewAuthService(pool *pgxpool.Pool, cfg *config.Config)`
- **Ý nghĩa**:
  - Dấu `*` trước kiểu dữ liệu nghĩa là: *"Tôi không copy nguyên cái bể kết nối database nặng hàng chục MB vào đây, tôi chỉ cầm **địa chỉ nhà** (con trỏ) của nó để dùng chung thôi."*
  - Nếu không có dấu `*`, Go sẽ nhân bản (copy) dữ liệu, gây tốn RAM và không đồng bộ trạng thái.

---

### 2. Xử lý lỗi đặc trưng của Go (`if err != nil`)
- Go không dùng `try-catch` như Java/JS/Python. Go coi **Lỗi (`error`) là một giá trị bình thường** được trả về cùng với dữ liệu:
```go
// Một hàm thường trả về 2 giá trị: (Kết quả, Lỗi)
user, err := s.queries.GetUserByEmail(ctx, input.Email)

// Kiểm tra: Nếu có lỗi (err khác nil/null) thì dừng lại xử lý ngay
if err != nil {
    return nil, fmt.Errorf("không tìm thấy user: %w", err)
}
// Nếu không có lỗi, code chạy tiếp bên dưới một cách mạch lạc
```
- **Tư duy**: Lỗi xảy ra ở đâu, chặn đứng và xử lý ngay tại đó (Fail-fast).

---

### 3. Từ khóa `defer` (Lệnh dọn dẹp chạy sau cùng)
- **Cú pháp trong dự án**:
```go
tx, err := s.pool.Begin(ctx)
defer func() {
    _ = tx.Rollback(ctx)
}()
```
- **Ý nghĩa**: `defer` nghĩa là *"Hãy ghi nhớ lệnh này, nhưng đừng chạy ngay. Đợi khi nào hàm này kết thúc (dù thành công hay bị lỗi return giữa chừng) thì hãy chạy nó"*.
- **Ứng dụng**: Dùng để đóng kết nối (`defer pool.Close()`), giải phóng bộ nhớ, hoặc tự động Rollback giao dịch nếu có lỗi.

---

### 4. Struct & Method Receiver (Cách Go làm Hướng đối tượng - OOP)
- Go không có từ khóa `class`. Thay vào đó Go dùng **`struct`** (chứa dữ liệu) và **Method Receiver** (gắn hàm vào struct):
```go
// 1. Định nghĩa khuôn mẫu dữ liệu
type AuthService struct {
    pool *pgxpool.Pool
}

// 2. Gắn hàm Register vào struct AuthService (thông qua receiver `(s *AuthService)`)
func (s *AuthService) Register(...) {
    // Trong này, `s.pool` chính là pool của AuthService đó
}
```

---

### 5. Quy tắc Đặt tên Public / Private (Exporting)
- Trong Go, không có từ khóa `public` hay `private`.
- Quy tắc cực kỳ đơn giản:
  - **Chữ cái đầu VIẾT HOA** (ví dụ `Register`, `AuthService`, `UserIDKey`) ➔ **Public** (các package/file khác có thể nhìn thấy và gọi được).
  - **Chữ cái đầu viết thường** (ví dụ `getEnv`, `contextKey`, `logger`) ➔ **Private** (chỉ dùng nội bộ trong file/package đó).

---

### 6. `context.Context` (Kẻ mang thông tin xuyên suốt)
- Tất cả các hàm trong Go backend chuẩn đều có tham số đầu tiên là `ctx context.Context`.
- **Mục đích**:
  1. **Hủy bỏ kịp thời (Timeout/Cancel)**: Nếu người dùng đóng trình duyệt hoặc tắt app, Context sẽ gửi tín hiệu hủy để database dừng query ngay, không tốn tài nguyên server.
  2. **Truyền dữ liệu ngầm**: Middleware lấy `user_id` từ Token nhét vào Context ➔ Handler đọc ra dùng.

---

## 🎯 PHẦN 3: LỘ TRÌNH 4 BƯỚC THỰC HÀNH ĐỂ NẮM CHẮC CODE

### Bước 1: Kỹ thuật "Truy vết 1 Request" (Trace the Flow)
1. Hãy tưởng tượng bạn gửi `POST /api/v1/auth/register`.
2. Mở [cmd/api/main.go](file:///d:/project/bad-idea/prop-saas-be/cmd/api/main.go#L65) ➔ Xem route trỏ vào `authHandler.Register`.
3. Mở [internal/handler/auth.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/auth.go#L33) ➔ Xem dòng `h.authService.Register`.
4. Mở [internal/service/auth_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/auth_service.go#L64) ➔ Xem quy trình băm mật khẩu và ghi DB.

### Bước 2: Kỹ thuật "Cố tình làm hỏng để học" (Break & Observe)
1. Thử vào [internal/handler/auth.go](file:///d:/project/bad-idea/prop-saas-be/internal/handler/auth.go) sửa chữ `Register` thành `register` (viết thường).
2. Chạy lệnh `go build ./...` trong terminal.
3. Quan sát thông báo lỗi của Go: Nó sẽ báo lỗi vì `main.go` không thể truy cập hàm private `register`. Bạn sẽ hiểu ngay quy tắc Public/Private!

### Bước 3: Đọc và giải thích lại bằng lời của chính bạn
- Mở file [internal/service/auth_service.go](file:///d:/project/bad-idea/prop-saas-be/internal/service/auth_service.go), đọc từng dòng từ trên xuống dưới và tự nhủ trong đầu:
  - *"Dòng 66 kiểm tra email trùng..."*
  - *"Dòng 72 bắt đầu mở transaction..."*
  - *"Dòng 92 băm mật khẩu..."*

### Bước 4: Viết thêm một tính năng nhỏ (Thực hành thực tế)
- Chúng ta sẽ cùng nhau thực hành viết **Phase 3: Module Quản lý Tòa nhà (Buildings)**. Bạn sẽ thấy cấu trúc lặp lại y hệt:
  `SQL query` ➔ `sqlc generate` ➔ `BuildingService` ➔ `BuildingHandler` ➔ `main.go route`.
