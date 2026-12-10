// Package config membaca konfigurasi aplikasi dari environment variable.
package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	Port        string // port API, default 8080
	STTEngine   string // engine speech-to-text: "whisper" (default) atau "reazon"
	WhisperURL  string // base URL whisper.cpp server
	ReazonURL   string // base URL server ReazonSpeech (services/reazon)
	FrontendURL string // origin yang diizinkan CORS

	VoicevoxURL     string // base URL VOICEVOX Engine (dipakai seeder)
	VoicevoxSpeaker int    // ID gaya suara VOICEVOX; 9 = 波音リツ (ノーマル)
	AudioDir        string // folder file audio materi, dilayani di /audio
	StaticDir       string // hasil build frontend (dist); kosong = tidak dilayani (dev pakai Vite)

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

		VoicevoxURL:     getEnv("VOICEVOX_URL", "http://localhost:50021"),
		VoicevoxSpeaker: getEnvInt("VOICEVOX_SPEAKER", 9),
		AudioDir:        getEnv("AUDIO_DIR", "storage/audio"),
		StaticDir:       os.Getenv("STATIC_DIR"),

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

// getEnvInt seperti getEnv, untuk angka. Nilai yang bukan angka diabaikan.
func getEnvInt(key string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return n
	}
	return fallback
}
