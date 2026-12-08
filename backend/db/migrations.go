// Package dbfiles meng-embed file migrasi SQL ke dalam binary,
// supaya API bisa menjalankan migrasi saat start tanpa butuh folder ini.
package dbfiles

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
