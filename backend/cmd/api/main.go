package main

import (
	"log"
	"os/exec"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/config"
	apihttp "github.com/rizeenf/japan-speaking-practice/backend/internal/http" // alias: bentrok nama dengan net/http
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

func main() {
	cfg := config.Load()

	// Gagal lebih awal kalau ffmpeg tidak ada, daripada error di setiap request.
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		log.Fatal("ffmpeg tidak ditemukan di PATH. Install ffmpeg lalu buka terminal baru.")
	}

	whisper := speech.NewWhisperClient(cfg.WhisperURL)
	router := apihttp.NewRouter(whisper, cfg.FrontendURL)

	log.Printf("API jalan di :%s (whisper: %s)", cfg.Port, cfg.WhisperURL)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
