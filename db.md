Để xây dựng một hệ thống SaaS, rào cản kỹ thuật lớn nhất chính là kiến trúc **Multi-tenant** (Đa khách hàng). Dữ liệu của Chủ nhà A (Tenant A) tuyệt đối không được rò rỉ sang Chủ nhà B (Tenant B).

Với PostgreSQL, có 3 cách để thiết kế Multi-tenant:

1. **Shared Database, Shared Schema (Dùng chung DB, chung Schema):** Mọi bảng đều có cột `tenant_id`. (Đề xuất cho MVP vì tiết kiệm và dễ code).
2. **Shared Database, Isolated Schema:** Mỗi chủ nhà một Schema riêng biệt (Ví dụ: `schema_tenant_a`, `schema_tenant_b`). (Bảo mật cao hơn, quản lý schema phức tạp).
3. **Isolated Database:** Mỗi chủ nhà một Database vật lý riêng. (Chi phí cao nhất, dùng cho khách hàng Enterprise).

Chúng ta sẽ đi theo hướng **Shared Database, Shared Schema** với khóa ngoại `tenant_id` cắm chặt vào mọi bảng. Đây là cấu trúc lý tưởng để backend Golang kiểm tra quyền truy cập ở cấp độ Middleware.

> **Key Insight (Quy tắc "Mạng nhện Tenant"):** Để ý rằng bảng nào cũng có cột `tenant_id`. Dù `Rooms` đã thuộc về `Buildings` (và `Buildings` có `tenant_id`), ta vẫn cắm trực tiếp `tenant_id` vào `Rooms`. Việc "chuẩn hóa dư thừa" này là bắt buộc trong SaaS để Golang có thể chặn dữ liệu ngay tại truy vấn: `SELECT * FROM rooms WHERE tenant_id = ?`, thay vì phải JOIN ngược lên `buildings` cực kỳ tốn hiệu năng.

---

## Phân tích Chi tiết Cấu trúc Bảng cốt lõi

### 1. Cấu trúc Multi-tenant & Tài khoản (Tenants, Users, Buildings, Rooms)

```sql
-- 1. Bảng Khách hàng SaaS (Đơn vị thuê SaaS / Chủ nhà)
--- Các gói
-- free: không có quyền truy cập vào api nào
-- basic: 1-3 - 5 phòng
-- super: không giới hạn phòng
CREATE TABLE tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_name VARCHAR(255) NOT NULL,
    subscription_plan VARCHAR(50) DEFAULT 'basic',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. Bảng Tài khoản Người dùng (Chủ nhà, Quản lý, Nhân viên)
-- Các vai trò: owner, manager, staff
-- owner: có quyền truy cập vào tất cả các bảng
-- manager: có quyền truy cập vào tất cả các bảng nhưng không thể xóa tenant, không thể thêm mới tenant, không thể thêm mới users, không thể xóa users
-- staff: có quyền truy cập vào tất cả các bảng nhưng không thể xóa tenant và không thể thêm mới tenant và không thể thêm mới users và không thể xóa users
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    role VARCHAR(20) DEFAULT 'owner' CHECK (role IN ('owner', 'manager', 'staff')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 3. Bảng Tòa nhà / Khu trọ
CREATE TABLE buildings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    address TEXT,
    -- Tọa độ để tích hợp lên bản đồ Leaflet sau này
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 4. Bảng Phòng
-- delete cascade: khi xóa building thì xóa tất cả các phòng thuộc building đó
-- delete restrict: khi xóa room mà room đó có trong bảng contracts thì không thể xóa
-- status: vacant, occupied, maintenance
-- vacant: trống
-- occupied: đã có người thuê
-- maintenance: đang bảo trì
CREATE TABLE rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE, -- BẮT BUỘC để check quyền
    building_id UUID NOT NULL REFERENCES buildings(id) ON DELETE CASCADE,
    room_number VARCHAR(50) NOT NULL,
    base_price DECIMAL(12, 2) NOT NULL CHECK (base_price >= 0), -- Giá thuê phòng gốc
    status VARCHAR(20) DEFAULT 'vacant' CHECK (status IN ('vacant', 'occupied', 'maintenance')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_building_room UNIQUE (building_id, room_number) -- đảm bảo trong 1 building không có 2 phòng cùng số
);
```

### 2. Quản lý Hợp đồng & Khách thuê (Contracts)

Gộp thông tin người thuê chính vào thẳng bảng `Contracts` kèm theo các thông tin định danh (CCCD/CMND) phục vụ đăng ký tạm trú. Khách thuê có thể truy cập thẳng vào hóa đơn qua mã QR / link rút gọn dựa trên ID hợp đồng.

```sql
-- status: active, expired, terminated
-- active: còn hạn
-- expired: đã hết hạn
-- terminated: đã chấm dứt hợp đồng

CREATE TABLE contracts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,
    renter_name VARCHAR(255) NOT NULL,
    renter_phone VARCHAR(20) NOT NULL,
    renter_id_card VARCHAR(20), -- Số CCCD/CMND (Bắt buộc phục vụ tạm trú)
    renter_zalo VARCHAR(50),
    deposit_amount DECIMAL(12, 2) NOT NULL DEFAULT 0 CHECK (deposit_amount >= 0), -- tiền cọc
    start_date DATE NOT NULL,
    end_date DATE,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'expired', 'terminated')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

### 3. "Trái tim" của hệ thống: Chốt số Điện/Nước & Ra Hóa đơn

Tách rời việc "Ghi chỉ số đồng hồ" và "Xuất hóa đơn" thành 2 bước riêng biệt, có bổ sung ràng buộc kiểm tra số điện/nước hợp lệ và cấu trúc chi phí linh hoạt với `JSONB`.

```sql
-- 1. Bảng chốt số Công tơ (Chủ nhà đi ghi số vào cuối tháng)
CREATE TABLE meter_readings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,
    reading_month INT NOT NULL CHECK (reading_month BETWEEN 1 AND 12), -- Tháng (1-12)
    reading_year INT NOT NULL CHECK (reading_year >= 2024),  -- Năm (vd: 2026)

    -- Chỉ số điện
    electric_old INT NOT NULL CHECK (electric_old >= 0),
    electric_new INT NOT NULL,
    electric_usage INT GENERATED ALWAYS AS (electric_new - electric_old) STORED,
    electric_price_per_kwh DECIMAL(10, 2) NOT NULL CHECK (electric_price_per_kwh >= 0), -- Giá điện tại thời điểm chốt (vd: 3500đ)

    -- Chỉ số nước
    water_old INT NOT NULL CHECK (water_old >= 0),
    water_new INT NOT NULL,
    water_usage INT GENERATED ALWAYS AS (water_new - water_old) STORED,
    water_price_per_m3 DECIMAL(10, 2) NOT NULL CHECK (water_price_per_m3 >= 0), -- Giá nước tại thời điểm chốt (vd: 25000đ)

    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Đảm bảo mỗi phòng chỉ chốt số 1 lần / tháng & số mới >= số cũ
    CONSTRAINT uk_room_reading_period UNIQUE (room_id, reading_month, reading_year),
    CONSTRAINT chk_electric_valid CHECK (electric_new >= electric_old),
    CONSTRAINT chk_water_valid CHECK (water_new >= water_old)
);

-- 2. Bảng Hóa đơn tổng (Invoices)
CREATE TABLE invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    contract_id UUID NOT NULL REFERENCES contracts(id) ON DELETE RESTRICT,
    meter_reading_id UUID REFERENCES meter_readings(id) ON DELETE SET NULL, -- Link tới phiếu chốt số

    invoice_month INT NOT NULL CHECK (invoice_month BETWEEN 1 AND 12),
    invoice_year INT NOT NULL CHECK (invoice_year >= 2024),

    -- Tách bạch các khoản thu để minh bạch cho khách
    room_charge DECIMAL(12, 2) NOT NULL CHECK (room_charge >= 0), -- Tiền phòng
    electric_charge DECIMAL(12, 2) NOT NULL CHECK (electric_charge >= 0), -- Tiền điện
    water_charge DECIMAL(12, 2) NOT NULL CHECK (water_charge >= 0), -- Tiền nước

    -- Danh sách chi phí dịch vụ khác (Wifi, Rác, Gửi xe...) lưu chi tiết dạng JSONB
    other_services JSONB DEFAULT '[]'::jsonb,
    other_charges DECIMAL(12, 2) DEFAULT 0 CHECK (other_charges >= 0), -- Tổng tiền các chi phí khác

    total_amount DECIMAL(12, 2) GENERATED ALWAYS AS (
        room_charge + electric_charge + water_charge + other_charges
    ) STORED,

    payment_status VARCHAR(20) DEFAULT 'unpaid' CHECK (payment_status IN ('unpaid', 'partial', 'paid')),
    due_date DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

### 4. Tối ưu Hiệu năng với Indexes (Bắt buộc cho Multi-tenant)

Do PostgreSQL không tự tạo index trên các cột Foreign Key, việc bổ sung Index cho `tenant_id` và các khóa ngoại là bắt buộc để tránh Table Scan khi dữ liệu lớn:

```sql
CREATE INDEX idx_users_tenant ON users(tenant_id);
CREATE INDEX idx_buildings_tenant ON buildings(tenant_id);
CREATE INDEX idx_rooms_tenant_building ON rooms(tenant_id, building_id);
CREATE INDEX idx_contracts_tenant_room ON contracts(tenant_id, room_id);
CREATE INDEX idx_meter_readings_tenant_room ON meter_readings(tenant_id, room_id);
CREATE INDEX idx_invoices_tenant_contract ON invoices(tenant_id, contract_id);
```

---

## Luồng xử lý dữ liệu với Golang (Phân tách Logic)

Cấu trúc Database này phục vụ hoàn hảo cho một API chốt hóa đơn trên Go:

1. **Submit Reading:** Chủ nhà nhập số điện/nước mới từ Next.js Admin.
2. **Go Middleware:** Go chặn lại, kiểm tra JWT, lấy `tenant_id` của chủ nhà.
3. **Go Logic & DB Validation:**
   - Đảm bảo `electric_new >= electric_old` (DB sẽ chủ động từ chối nếu dữ liệu sai nhờ `CHECK constraint`).
   - Tính `electric_new - electric_old` (hoặc phó mặc cho cột `GENERATED ALWAYS` của Postgres xử lý).
4. **Generate Invoice:** Go tự động tạo ra một Record trong bảng `invoices` với chi tiết dịch vụ (`other_services` JSONB) và tổng tiền.
5. **Khách thuê thanh toán:** Trả về cho Next.js một mã QR tĩnh (VietQR) dính chặt với số tiền `total_amount` và nội dung chuyển khoản là `ID phòng` để khách thuê quét và chuyển khoản.
