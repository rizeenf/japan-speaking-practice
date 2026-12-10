package main

import (
	"context"
	"log"
	"os/exec"
	"time"
	// Blank import (_): package di-load hanya untuk efek sampingnya. tzdata
	// meng-embed database zona waktu (~450 KB) ke binary, jadi
	// time.LoadLocation("Asia/Jakarta") jalan walau OS/container tidak
	// punya zoneinfo (misal image Docker minimal).
	_ "time/tzdata"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/auth"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/config"
	apihttp "github.com/rizeenf/japan-speaking-practice/backend/internal/http" // alias: bentrok nama dengan net/http
	"github.com/rizeenf/japan-speaking-practice/backend/internal/postgres"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
	if cfg.JWTSecret == "" {
		// Dev saja: access token lama jadi tidak valid setiap restart, tapi
		// frontend otomatis refresh (refresh token disimpan di DB).
		s, err := auth.NewRefresh() // 32 byte acak, cukup sebagai kunci HMAC
		if err != nil {
			log.Fatal(err)
		}
		cfg.JWTSecret = s
		log.Print("PERINGATAN: JWT_SECRET kosong, memakai secret acak sementara (dev)")
	}

	// Gagal lebih awal kalau ffmpeg tidak ada, daripada error di setiap request.
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		log.Fatal("ffmpeg tidak ditemukan di PATH. Install ffmpeg lalu buka terminal baru.")
	}

	// Variabel bertipe interface bisa menampung implementasi mana pun.
	var stt speech.Transcriber
	switch cfg.STTEngine {
	case "whisper":
		stt = speech.NewWhisperClient(cfg.WhisperURL)
	case "reazon":
		stt = speech.NewReazonClient(cfg.ReazonURL)
	default:
		log.Fatalf("STT_ENGINE tidak dikenal: %q (pilihan: whisper, reazon)", cfg.STTEngine)
	}

	reader, err := scoring.NewReader()
	if err != nil {
		log.Fatal(err)
	}
	if err := postgres.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		log.Fatalf("%v (sudah `docker compose up -d postgres`?)", err)
	}
	defer pool.Close()

	router := apihttp.NewRouter(apihttp.Deps{
		STT:          stt,
		STTEngine:    cfg.STTEngine,
		Reader:       reader,
		Pool:         pool,
		Tokens:       auth.NewTokens(cfg.JWTSecret),
		FrontendURL:  cfg.FrontendURL,
		CookieSecure: cfg.CookieSecure,
		AudioDir:     cfg.AudioDir,
		StaticDir:    cfg.StaticDir,
	})

	log.Printf("API jalan di :%s (stt: %s)", cfg.Port, cfg.STTEngine)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
