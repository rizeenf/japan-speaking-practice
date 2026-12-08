// Package postgres membuka koneksi pool ke PostgreSQL dan menjalankan migrasi.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // import "_": hanya untuk mendaftarkan driver
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"

	dbfiles "github.com/rizeenf/japan-speaking-practice/backend/db"
)

// Open membuat pool koneksi dan memastikan database bisa dihubungi.
// Pool aman dipakai bersama oleh banyak goroutine (tiap request Gin
// berjalan di goroutine sendiri).
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("buka pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

// Migrate menjalankan semua migrasi "up" yang belum diterapkan.
func Migrate(url string) error {
	src, err := iofs.New(dbfiles.Migrations, "migrations")
	if err != nil {
		return err
	}
	// Driver pgx/v5 milik golang-migrate memakai skema URL "pgx5://".
	m, err := migrate.NewWithSourceInstance("iofs", src, toPgx5URL(url))
	if err != nil {
		return fmt.Errorf("siapkan migrasi: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrasi: %w", err)
	}
	return nil
}

func toPgx5URL(url string) string {
	for _, p := range []string{"postgres://", "postgresql://"} {
		if strings.HasPrefix(url, p) {
			return "pgx5://" + strings.TrimPrefix(url, p)
		}
	}
	return url
}
