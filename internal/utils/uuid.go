package utils

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// UUIDToString chuyển đổi pgtype.UUID sang chuỗi dạng standard UUID (8-4-4-4-12)
func UUIDToString(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	src := u.Bytes
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		src[0:4], src[4:6], src[6:8], src[8:10], src[10:16])
}

// StringToUUID chuyển đổi chuỗi UUID sang pgtype.UUID để query DB
func StringToUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	err := u.Scan(s)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("invalid UUID format: %w", err)
	}
	return u, nil
}

// StringToText chuyển string sang pgtype.Text (xử lý chuỗi rỗng thành Null nếu cần)
func StringToText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}
