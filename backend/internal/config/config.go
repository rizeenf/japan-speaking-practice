// Package config membaca konfigurasi aplikasi dari environment variable.
package config

import (
	"errors"
	"os"
)

type Config struct {
	Port        string // port API, default 8080
	STTEngine   string // engine speech-to-text: "whisper" (default) atau "reazon"
	WhisperURL  string // base URL whisper.cpp server
	ReazonURL   string // base URL server ReazonSpeech (services/reazon)
	FrontendURL string // origin yang diizinkan CORS

	DatabaseURL  string
	JWTSecret    string // kunci HMAC access token; wajib, min 32 karakter
	CookieSecure bool   // true kalau API dilayani lewat HTTPS
}

// Load membaca env, dengan nilai default untuk development lokal.
func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		STTEngine:   getEnv("STT_ENGINE", "reazon"),
		WhisperURL:  getEnv("WHISPER_URL", "http://localhost:8081"),
		ReazonURL:   getEnv("REAZON_URL", "http://localhost:8082"),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:5173"),

		DatabaseURL:  getEnv("DATABASE_URL", "postgres://app:app@localhost:5433/japanese_speaking?sslmode=disable"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		CookieSecure: os.Getenv("COOKIE_SECURE") == "true",
	}
}

// Validate memeriksa konfigurasi rahasia. JWT_SECRET kosong hanya
// diizinkan di development (COOKIE_SECURE=false); pemanggil lalu
// membuat secret acak sementara.
func (c Config) Validate() error {
	if c.JWTSecret == "" && !c.CookieSecure {
		return nil
	}
	if len(c.JWTSecret) < 32 {
		return errors.New("JWT_SECRET wajib diisi, minimal 32 karakter (lihat .env.example)")
	}
	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
