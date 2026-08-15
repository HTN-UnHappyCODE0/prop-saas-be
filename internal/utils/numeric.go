package utils

import (
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"
)

// Float64ToNumeric chuyển float64 sang pgtype.Numeric để lưu vào database
func Float64ToNumeric(f float64) pgtype.Numeric {
	var num pgtype.Numeric
	_ = num.Scan(strconv.FormatFloat(f, 'f', -1, 64))
	return num
}

// NumericToFloat64 chuyển pgtype.Numeric sang float64 để serialize JSON
func NumericToFloat64(num pgtype.Numeric) float64 {
	if !num.Valid {
		return 0
	}
	f, err := num.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}
