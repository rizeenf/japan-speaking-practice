package main

import (
	"log"
	"os/exec"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/config"
	apihttp "github.com/rizeenf/japan-speaking-practice/backend/internal/http" // alias: bentrok nama dengan net/http
	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

func main() {
	cfg := config.Load()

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
	router := apihttp.NewRouter(stt, reader, cfg.FrontendURL)

	log.Printf("API jalan di :%s (stt: %s)", cfg.Port, cfg.STTEngine)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
