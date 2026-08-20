package migrations

import "embed"

// FS chứa toàn bộ 7 file SQL migration được nhúng trực tiếp vào binary Go
//
//go:embed *.sql
var FS embed.FS
