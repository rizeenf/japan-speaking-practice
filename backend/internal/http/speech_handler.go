package http

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

// speechHandler melayani transkripsi dan latihan (lihat practice_handler.go).
type speechHandler struct {
	stt    speech.Transcriber // interface: whisper atau reazon
	engine string             // "whisper" / "reazon", dicatat di attempt
	reader *scoring.Reader
	pool   *pgxpool.Pool // untuk transaksi (lihat saveAttempt)
	q      *db.Queries
}

// transcribe: POST /api/speech/transcribe
// Body multipart dengan field "audio" (webm/opus dari MediaRecorder, atau wav).
func (h *speechHandler) transcribe(c *gin.Context) {
	t, ok := h.transcribeUpload(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, t)
}

// transcribeUpload membaca field "audio", mengonversi ke WAV, lalu
// mengirim ke Whisper. Kalau gagal, response error sudah ditulis dan
// ok = false, jadi pemanggil cukup `return`.
func (h *speechHandler) transcribeUpload(c *gin.Context) (t speech.Transcript, ok bool) {
	file, err := c.FormFile("audio")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "field 'audio' wajib diisi"})
		return t, false
	}
	if file.Size > maxUploadBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file terlalu besar (maks 10 MB)"})
		return t, false
	}

	// Folder sementara khusus request ini; dihapus semua saat selesai.
	dir, err := os.MkdirTemp("", "speech-*")
	if err != nil {
		internalError(c, err)
		return t, false
	}
	defer os.RemoveAll(dir)

	inPath := filepath.Join(dir, "input"+filepath.Ext(file.Filename))
	wavPath := filepath.Join(dir, "audio.wav")

	if err := c.SaveUploadedFile(file, inPath); err != nil {
		internalError(c, err)
		return t, false
	}

	// context.WithTimeout: ffmpeg + whisper harus selesai dalam 60 detik.
	// Kalau client memutus koneksi, ctx juga batal karena diturunkan
	// dari c.Request.Context().
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	if err := speech.ConvertToWAV(ctx, inPath, wavPath); err != nil {
		log.Printf("convert: %v", err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "audio tidak bisa diproses"})
		return t, false
	}

	t, err = h.stt.Transcribe(ctx, wavPath)
	if err != nil {
		log.Printf("transcribe: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "layanan transkripsi gagal"})
		return t, false
	}
	return t, true
}

// internalError mencatat detail error di log, tapi ke client hanya
// mengirim pesan umum (jangan bocorkan path/detail internal).
func internalError(c *gin.Context, err error) {
	log.Printf("internal error: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan di server"})
}

// timing mengubah rentang waktu dari engine ke tipe milik package scoring.
// Dua package sengaja tidak saling import, jadi konversinya di sini.
func timing(t speech.Transcript) []scoring.Segment {
	spans := t.Spans()
	segs := make([]scoring.Segment, len(spans))
	for i, s := range spans {
		segs[i] = scoring.Segment{Start: s.Start, End: s.End}
	}
	return segs
}
