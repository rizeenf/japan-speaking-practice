// Package config membaca konfigurasi aplikasi dari environment variable.
package config

import "os"

type Config struct {
	Port        string // port API, default 8080
	WhisperURL  string // base URL whisper.cpp server
	FrontendURL string // origin yang diizinkan CORS
}

// Load membaca env, dengan nilai default untuk development lokal.
func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		WhisperURL:  getEnv("WHISPER_URL", "http://localhost:8081"),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
