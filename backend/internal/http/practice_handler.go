package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/drill"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/progress"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
)

const maxTargetRunes = 200 // kalimat latihan tidak akan sepanjang ini

// scoreResponse = transkrip mentah + hasil skor, supaya UI bisa
// menampilkan apa yang "didengar" sistem.
type scoreResponse struct {
	Transcript string  `json:"transcript"`
	Duration   float64 `json:"duration"`
	scoring.Result
	// Embedding struct: field Result (accuracy, total, morae, ...) ikut
	// "naik" ke level atas JSON, tidak bersarang di bawah key "Result".
}

// score: POST /api/practice/score — menilai saja, TIDAK menyimpan (tamu).
// User login memakai POST /api/practice/attempts.
// Multipart: "audio" + salah satu dari:
//   - "material_id": target diambil dari tabel materials, atau
//   - "target": kalimat bebas, boleh kanji.
func (h *speechHandler) score(c *gin.Context) {
	target, _, ok := h.resolveTarget(c)
	if !ok {
		return
	}
	resp, ok := h.evaluate(c, target)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, resp)
}

// attemptResponse = hasil skor + info penyimpanan.
type attemptResponse struct {
	scoreResponse
	AttemptID int64 `json:"attempt_id"`
	// PrevBest = skor terbaik materi ini sebelum attempt ini; null kalau
	// attempt pertama atau kalimat bebas. Pointer supaya bisa null di JSON.
	PrevBest *float64 `json:"prev_best"`
	NewBest  bool     `json:"new_best"`
	// Reward = XP, level, coin, streak, dan badge baru dari attempt ini.
	Reward progress.Reward `json:"reward"`
	// Drill = daily drill yang baru selesai karena attempt ini; null kalau tidak ada.
	Drill *drill.Completion `json:"drill"`
}

// createAttempt: POST /api/practice/attempts (wajib login).
// Form sama dengan /practice/score; hasilnya disimpan ke tabel attempts.
func (h *speechHandler) createAttempt(c *gin.Context) {
	target, materialID, ok := h.resolveTarget(c)
	if !ok {
		return
	}
	// Transkripsi (bisa beberapa detik) dilakukan SEBELUM transaksi dibuka,
	// supaya koneksi DB dan lock tidak tertahan selama menunggu engine.
	resp, ok := h.evaluate(c, target)
	if !ok {
		return
	}

	morae, err := json.Marshal(resp.Morae)
	if err != nil {
		internalError(c, err)
		return
	}
	saved, err := h.saveAttempt(c.Request.Context(), db.CreateAttemptParams{
		UserID:         c.GetInt64(ctxUserID),
		MaterialID:     materialID, // NULL untuk kalimat bebas
		Target:         target,
		Transcript:     resp.Transcript,
		TranscriptKana: resp.HeardKana,
		Accuracy:       float32(resp.Accuracy),
		Completeness:   float32(resp.Completeness),
		Fluency:        float32(resp.Fluency),
		Total:          float32(resp.Total),
		SttEngine:      h.engine,
		Morae:          morae,
		// XpEarned dihitung di dalam transaksi (anti-farming).
	})
	if err != nil {
		internalError(c, err)
		return
	}

	a, prev := saved.attempt, saved.prev
	out := attemptResponse{scoreResponse: resp, AttemptID: a.ID, Reward: saved.reward, Drill: saved.drill}
	if materialID.Valid {
		if prev.Attempts > 0 {
			out.PrevBest = &prev.BestTotal
		}
		// Bandingkan dengan nilai yang benar-benar tersimpan (float32),
		// karena BestTotal dibaca dari kolom REAL.
		out.NewBest = prev.Attempts == 0 || float64(a.Total) > prev.BestTotal
	}
	c.JSON(http.StatusCreated, out)
}

// savedAttempt = hasil saveAttempt.
type savedAttempt struct {
	attempt db.Attempt
	prev    db.MaterialBestRow // skor terbaik materi sebelum attempt ini
	reward  progress.Reward
	drill   *drill.Completion // nil = tidak ada drill yang baru selesai
}

// saveAttempt menyimpan attempt dalam satu transaksi:
//  1. kunci baris user_stats (attempt paralel dari user yang sama antre),
//  2. baca skor terbaik sebelumnya untuk materi ini,
//  3. hitung XP (anti-farming: XP materi ini yang sudah didapat hari ini),
//  4. insert attempt,
//  5. cek apakah attempt ini menyelesaikan daily drill (coin),
//  6. update daily_activity, XP, level, streak, coin, badge.
//
// Kalau satu langkah gagal, semuanya dibatalkan (rollback).
func (h *speechHandler) saveAttempt(ctx context.Context, p db.CreateAttemptParams) (savedAttempt, error) {
	var out savedAttempt

	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return out, fmt.Errorf("begin: %w", err)
	}
	// Setelah Commit sukses, Rollback tidak berbuat apa-apa. Jadi defer ini
	// aman dan menjamin rollback di semua jalur return error di bawah.
	defer tx.Rollback(ctx)
	qtx := h.q.WithTx(tx) // query yang sama, tapi lewat transaksi

	stats, err := qtx.LockUserStats(ctx, p.UserID)
	if err != nil {
		return out, fmt.Errorf("lock user_stats: %w", err)
	}
	user, err := qtx.GetUserByID(ctx, p.UserID)
	if err != nil {
		return out, fmt.Errorf("get user: %w", err)
	}
	loc := progress.Location(user.Timezone)
	today := progress.Today(time.Now(), loc)

	if p.MaterialID.Valid {
		out.prev, err = qtx.MaterialBest(ctx, db.MaterialBestParams{UserID: p.UserID, MaterialID: p.MaterialID})
		if err != nil {
			return out, fmt.Errorf("material best: %w", err)
		}
	}
	xp, err := progress.AttemptXPToday(ctx, qtx, p.UserID, p.MaterialID, float64(p.Total), today, loc)
	if err != nil {
		return out, err
	}
	p.XpEarned = int32(xp)

	if out.attempt, err = qtx.CreateAttempt(ctx, p); err != nil {
		return out, fmt.Errorf("create attempt: %w", err)
	}
	// Setelah insert, supaya attempt ini ikut dihitung di skor terbaik hari ini.
	if out.drill, err = drill.CheckCompletion(ctx, qtx, p.UserID, p.MaterialID, today, loc); err != nil {
		return out, err
	}
	bonus := 0
	if out.drill != nil {
		bonus = out.drill.Coins
	}
	if out.reward, err = progress.ApplyAttempt(ctx, qtx, stats, today, xp, float64(p.Total), bonus); err != nil {
		return out, err
	}
	if err := tx.Commit(ctx); err != nil {
		return out, fmt.Errorf("commit: %w", err)
	}
	return out, nil
}

// evaluate menjalankan transkripsi + penilaian. Kalau gagal, response
// error sudah ditulis dan ok = false.
func (h *speechHandler) evaluate(c *gin.Context, target string) (resp scoreResponse, ok bool) {
	t, ok := h.transcribeUpload(c)
	if !ok {
		return resp, false
	}
	res, err := h.reader.Evaluate(target, t.Text, timing(t))
	if err != nil { // satu-satunya error: target tanpa kana yang bisa dibaca
		c.JSON(http.StatusBadRequest, gin.H{"error": "target tidak bisa dibaca sebagai bahasa Jepang"})
		return resp, false
	}
	return scoreResponse{Transcript: t.Text, Duration: t.Duration, Result: res}, true
}

// resolveTarget membaca "material_id" atau "target" dari form.
// materialID tidak Valid (NULL) untuk kalimat bebas.
func (h *speechHandler) resolveTarget(c *gin.Context) (target string, materialID pgtype.Int8, ok bool) {
	target = strings.TrimSpace(c.PostForm("target"))
	if s := c.PostForm("material_id"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "material_id tidak valid"})
			return "", materialID, false
		}
		m, err := h.q.GetMaterial(c.Request.Context(), id)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "materi tidak ditemukan"})
			return "", materialID, false
		}
		if err != nil {
			internalError(c, err)
			return "", materialID, false
		}
		// Target dari DB, bukan dari client: client tidak bisa mengaku
		// mengerjakan materi X padahal membaca kalimat lain.
		target = m.Text
		materialID = pgtype.Int8{Int64: m.ID, Valid: true}
	}
	if target == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "field 'target' atau 'material_id' wajib diisi"})
		return "", materialID, false
	}
	if utf8.RuneCountInString(target) > maxTargetRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "target terlalu panjang"})
		return "", materialID, false
	}
	return target, materialID, true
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

// bestPerMaterial: GET /api/practice/best (wajib login).
// Skor terbaik + jumlah attempt per materi, terbaru dulu.
func (h *speechHandler) bestPerMaterial(c *gin.Context) {
	rows, err := h.q.BestPerMaterial(c.Request.Context(), c.GetInt64(ctxUserID))
	if err != nil {
		internalError(c, err)
		return
	}
	if rows == nil {
		rows = []db.BestPerMaterialRow{}
	}
	c.JSON(http.StatusOK, gin.H{"materials": rows})
}

// statsResponse: ringkasan 7 hari terakhir (zona waktu user).
type statsResponse struct {
	Attempts   int                `json:"attempts"`
	AvgTotal   float64            `json:"avg_total"` // 0 kalau belum ada attempt
	ActiveDays int                `json:"active_days"`
	Days       []db.DailyStatsRow `json:"days"` // hanya hari yang ada attempt
}

// stats: GET /api/practice/stats (wajib login).
func (h *speechHandler) stats(c *gin.Context) {
	days, err := h.q.DailyStats(c.Request.Context(), c.GetInt64(ctxUserID))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, summarize(days))
}

// summarize menggabungkan statistik harian. Rata-rata 7 hari ditimbang
// jumlah attempt per hari (bukan rata-rata dari rata-rata harian).
func summarize(days []db.DailyStatsRow) statsResponse {
	out := statsResponse{Days: days, ActiveDays: len(days)}
	if out.Days == nil {
		out.Days = []db.DailyStatsRow{}
	}
	var sum float64
	for _, d := range days {
		out.Attempts += int(d.Attempts)
		sum += d.AvgTotal * float64(d.Attempts)
	}
	if out.Attempts > 0 {
		out.AvgTotal = math.Round(sum/float64(out.Attempts)*10) / 10
	}
	return out
}
