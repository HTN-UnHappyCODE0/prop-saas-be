package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword mã hóa mật khẩu người dùng dạng plain text sang chuỗi băm bcrypt an toàn
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPasswordHash so sánh mật khẩu plain text với chuỗi hash trong database
// Trả về true nếu khớp, false nếu sai
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
