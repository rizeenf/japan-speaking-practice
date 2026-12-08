// Package auth berisi hal-hal kriptografis untuk autentikasi:
// hash password (bcrypt), access token (JWT), dan refresh token acak.
// Package ini tidak tahu soal HTTP maupun database.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	AccessTTL  = 15 * time.Minute
	RefreshTTL = 30 * 24 * time.Hour
)

// ErrInvalidToken dikembalikan untuk semua token yang rusak/kedaluwarsa.
// Error "sentinel" seperti ini dicek pemanggil dengan errors.Is.
var ErrInvalidToken = errors.New("token tidak valid")

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword bernilai true kalau password cocok dengan hash.
func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// Tokens membuat dan memverifikasi JWT dengan kunci HMAC.
type Tokens struct {
	secret []byte
}

func NewTokens(secret string) *Tokens {
	return &Tokens{secret: []byte(secret)}
}

// NewAccess membuat JWT berumur pendek dengan subject = user ID.
func (t *Tokens) NewAccess(userID int64) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(AccessTTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
}

// ParseAccess memverifikasi tanda tangan + masa berlaku, lalu
// mengembalikan user ID.
func (t *Tokens) ParseAccess(s string) (int64, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(s, &claims, func(*jwt.Token) (any, error) {
		return t.secret, nil
	}, jwt.WithValidMethods([]string{"HS256"})) // tolak alg "none" dsb.
	if err != nil {
		// %w membungkus error asli: errors.Is(err, ErrInvalidToken) tetap true.
		return 0, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return 0, ErrInvalidToken
	}
	return id, nil
}

// NewRefresh membuat token acak 32 byte. Yang dikirim ke browser adalah
// token asli; yang disimpan di DB hanya hash-nya (HashRefresh), jadi
// bocornya DB tidak membocorkan sesi.
func NewRefresh() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func HashRefresh(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
