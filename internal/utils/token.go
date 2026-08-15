package utils

import (
	"time"

	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/middleware"
	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken sinh chuỗi JWT chứa UserID, TenantID, Role có thời hạn xác định
func GenerateToken(userID, tenantID, role string, secret string, expireHours int) (string, error) {
	claims := middleware.Claims{
		UserID:   userID,
		TenantID: tenantID,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
