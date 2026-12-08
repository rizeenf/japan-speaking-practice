package http

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

const maxTargetRunes = 200 // kalimat latihan tidak akan sepanjang ini

type speechHandler struct {
	stt    speech.Transcriber // interface: whisper atau reazon
	engine string             // "whisper" / "reazon", dicatat di attempt
	reader *scoring.Reader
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

// scoreResponse = transkrip mentah + hasil skor, supaya UI bisa
// menampilkan apa yang "didengar" sistem.
type scoreResponse struct {
	Transcript string  `json:"transcript"`
	Duration   float64 `json:"duration"`
	AttemptID  int64   `json:"attempt_id,omitempty"` // 0 (tidak dikirim) untuk tamu
	scoring.Result
	// Embedding struct: field Result (accuracy, total, morae, ...) ikut
	// "naik" ke level atas JSON, tidak bersarang di bawah key "Result".
}

// score: POST /api/practice/score
// Multipart: "audio" + salah satu dari:
//   - "material_id": target diambil dari tabel materials (dipakai UI), atau
//   - "target": kalimat bebas, boleh kanji.
//
// Kalau user login (lihat optionalAuth), hasilnya disimpan ke tabel attempts.
func (h *speechHandler) score(c *gin.Context) {
	target := strings.TrimSpace(c.PostForm("target"))
	var materialID pgtype.Int8
	if s := c.PostForm("material_id"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "material_id tidak valid"})
			return
		}
		m, err := h.q.GetMaterial(c.Request.Context(), id)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "materi tidak ditemukan"})
			return
		}
		if err != nil {
			internalError(c, err)
			return
		}
		// Target dari DB, bukan dari client: client tidak bisa mengaku
		// mengerjakan materi X padahal membaca kalimat lain.
		target = m.Text
		materialID = pgtype.Int8{Int64: m.ID, Valid: true}
	}
	if target == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "field 'target' atau 'material_id' wajib diisi"})
		return
	}
	if utf8.RuneCountInString(target) > maxTargetRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "target terlalu panjang"})
		return
	}

	t, ok := h.transcribeUpload(c)
	if !ok {
		return
	}

	res, err := h.reader.Evaluate(target, t.Text, timing(t))
	if err != nil { // satu-satunya error: target tanpa kana yang bisa dibaca
		c.JSON(http.StatusBadRequest, gin.H{"error": "target tidak bisa dibaca sebagai bahasa Jepang"})
		return
	}

	resp := scoreResponse{Transcript: t.Text, Duration: t.Duration, Result: res}

	// c.Get mengembalikan (nilai, ada?). Tamu tidak punya userID.
	if v, ok := c.Get(ctxUserID); ok {
		a, err := h.q.CreateAttempt(c.Request.Context(), db.CreateAttemptParams{
			UserID:         v.(int64),  // type assertion: nilai di context bertipe any
			MaterialID:     materialID, // NULL untuk kalimat bebas
			Target:         target,
			Transcript:     t.Text,
			TranscriptKana: res.HeardKana,
			Accuracy:       float32(res.Accuracy),
			Completeness:   float32(res.Completeness),
			Fluency:        float32(res.Fluency),
			Total:          float32(res.Total),
			SttEngine:      h.engine,
			// XpEarned menyusul (fase game).
		})
		if err != nil {
			internalError(c, err)
			return
		}
		resp.AttemptID = a.ID
	}

	c.JSON(http.StatusOK, resp)
}

// listAttempts: GET /api/practice/attempts (wajib login), 20 terbaru.
func (h *speechHandler) listAttempts(c *gin.Context) {
	rows, err := h.q.ListAttemptsByUser(c.Request.Context(), db.ListAttemptsByUserParams{
		UserID: c.GetInt64(ctxUserID),
		Limit:  20,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	if rows == nil { // slice nil di-encode JSON jadi null; frontend butuh []
		rows = []db.Attempt{}
	}
	c.JSON(http.StatusOK, gin.H{"attempts": rows})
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
