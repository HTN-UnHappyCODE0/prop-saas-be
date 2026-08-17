package utils

import (
	"fmt"
	"net/url"
	"strings"
)

// GenerateVietQRUrl tạo link ảnh QR VietQR chuẩn NAPAS247
// Template có thể là: "compact2" (gọn gàng kèm logo), "print" (đầy đủ để in), "qr_only" (chỉ mã QR)
func GenerateVietQRUrl(bankID, accountNo, accountName string, amount float64, memo, template string) string {
	if template == "" {
		template = "compact2"
	}
	encodedAccountName := url.QueryEscape(strings.ToUpper(accountName))
	encodedMemo := url.QueryEscape(memo)

	return fmt.Sprintf("https://img.vietqr.io/image/%s-%s-%s.png?amount=%.0f&addInfo=%s&accountName=%s",
		bankID, accountNo, template, amount, encodedMemo, encodedAccountName)
}

// GenerateInvoiceMemo tạo nội dung chuyển khoản mẫu cố định (Ví dụ: "TRO P101 T0826")
func GenerateInvoiceMemo(roomNumber string, month, year int32) string {
	shortYear := year % 100
	cleanRoom := strings.ReplaceAll(strings.ToUpper(roomNumber), " ", "")
	return fmt.Sprintf("TRO %s T%02d%02d", cleanRoom, month, shortYear)
}
