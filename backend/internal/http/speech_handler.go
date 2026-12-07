package http

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

type speechHandler struct {
	whisper *speech.WhisperClient
}

// transcribe: POST /api/speech/transcribe
// Body multipart dengan field "audio" (webm/opus dari MediaRecorder, atau wav).
func (h *speechHandler) transcribe(c *gin.Context) {
	file, err := c.FormFile("audio")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "field 'audio' wajib diisi"})
		return
	}
	if file.Size > maxUploadBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file terlalu besar (maks 10 MB)"})
		return
	}

	// Folder sementara khusus request ini; dihapus semua saat selesai.
	dir, err := os.MkdirTemp("", "speech-*")
	if err != nil {
		internalError(c, err)
		return
	}
	defer os.RemoveAll(dir)

	inPath := filepath.Join(dir, "input"+filepath.Ext(file.Filename))
	wavPath := filepath.Join(dir, "audio.wav")

	if err := c.SaveUploadedFile(file, inPath); err != nil {
		internalError(c, err)
		return
	}

	// context.WithTimeout: semua langkah di bawah (ffmpeg + whisper) harus
	// selesai dalam 60 detik. Kalau client memutus koneksi, ctx juga batal
	// karena diturunkan dari c.Request.Context().
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	if err := speech.ConvertToWAV(ctx, inPath, wavPath); err != nil {
		log.Printf("convert: %v", err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "audio tidak bisa diproses"})
		return
	}

	t, err := h.whisper.Transcribe(ctx, wavPath)
	if err != nil {
		log.Printf("transcribe: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "layanan transkripsi gagal"})
		return
	}

	c.JSON(http.StatusOK, t)
}

// internalError mencatat detail error di log, tapi ke client hanya
// mengirim pesan umum (jangan bocorkan path/detail internal).
func internalError(c *gin.Context, err error) {
	log.Printf("internal error: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan di server"})
}
