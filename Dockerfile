# ==========================================
# STAGE 1: Build Go Binary (Builder)
# ==========================================
FROM golang:alpine AS builder

WORKDIR /app

# Cho phép Go tự động tương thích toolchain version
ENV GOTOOLCHAIN=auto

# Cài đặt các công cụ cần thiết để build (ca-certificates, git, tzdata)
RUN apk add --no-cache git ca-certificates tzdata

# Tối ưu Docker Layer Caching cho dependencies
COPY go.mod go.sum ./
RUN go mod download

# Sao chép toàn bộ mã nguồn
COPY . .

# Biên dịch binary tĩnh (Static Binary), tắt CGO, loại bỏ debug symbol (-w -s) để giảm dung lượng
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/prop-saas-api ./cmd/api

# ==========================================
# STAGE 2: Final Minimal Runtime Image
# ==========================================
FROM alpine:3.21

WORKDIR /app

# Cài đặt chứng chỉ SSL CA và múi giờ Việt Nam
RUN apk add --no-cache ca-certificates tzdata && \
    cp /usr/share/zoneinfo/Asia/Ho_Chi_Minh /etc/localtime && \
    echo "Asia/Ho_Chi_Minh" > /etc/timezone

# Tạo user không có đặc quyền root để bảo mật hệ thống (Principle of Least Privilege)
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Sao chép binary từ builder stage
COPY --from=builder /app/bin/prop-saas-api /app/prop-saas-api
COPY --from=builder /app/migrations /app/migrations

# Phân quyền cho appuser
RUN chown -R appuser:appgroup /app

USER appuser

# Mở cổng mặc định của API
EXPOSE 8081

# Chạy ứng dụng
ENTRYPOINT ["/app/prop-saas-api"]
