// Package config membaca konfigurasi aplikasi dari environment variable.
package config

import "os"

type Config struct {
	Port        string // port API, default 8080
	STTEngine   string // engine speech-to-text: "whisper" (default) atau "reazon"
	WhisperURL  string // base URL whisper.cpp server
	ReazonURL   string // base URL server ReazonSpeech (services/reazon)
	FrontendURL string // origin yang diizinkan CORS
}

// Load membaca env, dengan nilai default untuk development lokal.
func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		STTEngine:   getEnv("STT_ENGINE", "whisper"),
		WhisperURL:  getEnv("WHISPER_URL", "http://localhost:8081"),
		ReazonURL:   getEnv("REAZON_URL", "http://localhost:8082"),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
