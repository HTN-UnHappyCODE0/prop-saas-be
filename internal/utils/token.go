package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/middleware"
	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken sinh chuỗi Access Token (ngắn hạn)
func GenerateToken(userID, tenantID, role string, secret string, expireHours int) (string, error) {
	if expireHours <= 0 {
		expireHours = 72
	}
	claims := middleware.Claims{
		UserID:    userID,
		TenantID:  tenantID,
		Role:      role,
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// GenerateRefreshToken sinh chuỗi Refresh Token (dài hạn, mặc định 30 ngày)
func GenerateRefreshToken(userID, tenantID, role string, secret string, expireDays int) (string, error) {
	if expireDays <= 0 {
		expireDays = 30
	}
	claims := middleware.Claims{
		UserID:    userID,
		TenantID:  tenantID,
		Role:      role,
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireDays) * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateRefreshToken kiểm tra tính hợp lệ của Refresh Token
func ValidateRefreshToken(tokenString string, secret string) (*middleware.Claims, error) {
	claims := &middleware.Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired refresh token")
	}

	if claims.TokenType != "refresh" {
		return nil, errors.New("invalid token type, refresh token expected")
	}

	return claims, nil
}
