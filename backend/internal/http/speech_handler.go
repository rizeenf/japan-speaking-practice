package http

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

const maxTargetRunes = 200 // kalimat latihan tidak akan sepanjang ini

type speechHandler struct {
	stt    speech.Transcriber // interface: whisper atau reazon
	reader *scoring.Reader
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
	scoring.Result
	// Embedding struct: field Result (accuracy, total, morae, ...) ikut
	// "naik" ke level atas JSON, tidak bersarang di bawah key "Result".
}

// score: POST /api/practice/score
// Multipart: "audio" + "target" (kalimat target, boleh kanji).
// Belum menyimpan attempt ke DB; itu menyusul saat tabel attempts ada.
func (h *speechHandler) score(c *gin.Context) {
	target := strings.TrimSpace(c.PostForm("target"))
	if target == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "field 'target' wajib diisi"})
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

	c.JSON(http.StatusOK, scoreResponse{Transcript: t.Text, Duration: t.Duration, Result: res})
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

// timing mengubah timestamp engine menjadi potongan waktu untuk fluency.
// Kalau engine memberi timestamp per token (reazon), tiap token jadi satu
// potongan, sehingga jeda di tengah kalimat ikut terdeteksi. Kalau engine
// tidak memberi durasi token, End = Start dan "jeda" sedikit lebih panjang
// dari aslinya (termasuk durasi token ~0,1–0,2 dtk), masih di bawah ambang.
// Kalau tidak ada token, pakai segmen whisper seperti sebelumnya.
func timing(t speech.Transcript) []scoring.Segment {
	if len(t.Tokens) > 0 {
		segs := make([]scoring.Segment, len(t.Tokens))
		for i, tok := range t.Tokens {
			end := max(tok.End, tok.Start) // End bisa 0 kalau engine tidak memberi durasi
			segs[i] = scoring.Segment{Start: tok.Start, End: end}
		}
		return segs
	}
	segs := make([]scoring.Segment, len(t.Segments))
	for i, s := range t.Segments {
		segs[i] = scoring.Segment{Start: s.Start, End: s.End}
	}
	return segs
}
