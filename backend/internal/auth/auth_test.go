package auth

import (
	"errors"
	"testing"
)

func TestPassword(t *testing.T) {
	h, err := HashPassword("rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "rahasia123") {
		t.Error("password benar ditolak")
	}
	if CheckPassword(h, "salah") {
		t.Error("password salah diterima")
	}
}

func TestAccessToken(t *testing.T) {
	tok := NewTokens("secret-a")
	s, err := tok.NewAccess(42)
	if err != nil {
		t.Fatal(err)
	}
	id, err := tok.ParseAccess(s)
	if err != nil || id != 42 {
		t.Fatalf("ParseAccess = %d, %v; want 42, nil", id, err)
	}

	// Kunci berbeda harus ditolak.
	if _, err := NewTokens("secret-b").ParseAccess(s); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("kunci salah: err = %v, want ErrInvalidToken", err)
	}
	if _, err := tok.ParseAccess("bukan.jwt"); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("token rusak: err = %v", err)
	}
}

func TestRefresh(t *testing.T) {
	a, _ := NewRefresh()
	b, _ := NewRefresh()
	if a == b || len(a) < 40 {
		t.Errorf("refresh token tidak acak/terlalu pendek: %q %q", a, b)
	}
	if HashRefresh(a) == a || HashRefresh(a) != HashRefresh(a) {
		t.Error("hash tidak deterministik")
	}
}
