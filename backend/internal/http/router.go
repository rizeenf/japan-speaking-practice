// Package http berisi router Gin, handler, dan middleware.
// Namanya sama dengan net/http, jadi di file yang butuh keduanya
// salah satu diberi alias import (lihat cmd/api/main.go).
package http

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/auth"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

const maxUploadBytes = 10 << 20 // 10 MB, cukup untuk rekaman ~1 menit

// Deps adalah semua dependency router. Dimasukkan lewat parameter,
// bukan variabel global, supaya gampang dites.
type Deps struct {
	STT          speech.Transcriber
	STTEngine    string // nama engine, disimpan di tiap attempt
	Reader       *scoring.Reader
	Pool         *pgxpool.Pool
	Tokens       *auth.Tokens
	FrontendURL  string
	CookieSecure bool
	AudioDir     string // folder audio materi; kosong = tidak dilayani
	StaticDir    string // build frontend (production); kosong = tidak dilayani
}

// NewRouter menyusun semua route.
func NewRouter(d Deps) *gin.Engine {
	q := db.New(d.Pool)
	r := gin.Default() // sudah termasuk middleware Logger + Recovery
	r.MaxMultipartMemory = maxUploadBytes
	_ = r.SetTrustedProxies(nil) // belum di belakang proxy; jangan percaya header X-Forwarded-For
	r.Use(cors(d.FrontendURL))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		ah := &authHandler{pool: d.Pool, q: q, tokens: d.Tokens, cookieSecure: d.CookieSecure}
		api.POST("/auth/register", ah.register)
		api.POST("/auth/login", ah.login)
		api.POST("/auth/refresh", ah.refresh)
		api.POST("/auth/logout", ah.logout)
		api.GET("/me", requireAuth(d.Tokens), ah.me)

		sh := &speechHandler{stt: d.STT, engine: d.STTEngine, reader: d.Reader, pool: d.Pool, q: q}
		api.POST("/speech/transcribe", sh.transcribe)
		// score: menilai saja (tamu). /practice/* lainnya: wajib login.
		api.POST("/practice/score", sh.score)
		practice := api.Group("/practice", requireAuth(d.Tokens))
		practice.POST("/attempts", sh.createAttempt) // menilai + menyimpan
		practice.GET("/attempts", sh.listAttempts)
		practice.GET("/best", sh.bestPerMaterial)
		practice.GET("/stats", sh.stats)

		ph := &progressHandler{pool: d.Pool, q: q}
		prog := api.Group("/progress", requireAuth(d.Tokens))
		prog.GET("", ph.get)
		prog.POST("/repair-streak", ph.repairStreak)

		dh := &drillHandler{q: q}
		api.GET("/drills/today", requireAuth(d.Tokens), dh.today)

		plh := &placementHandler{sh: sh}
		pl := api.Group("/placement", requireAuth(d.Tokens))
		pl.POST("", plh.start)
		pl.GET("/latest", plh.latest)
		pl.POST("/:id/answers", plh.answer)
		pl.POST("/:id/finish", plh.finish)

		mh := &materialHandler{q: q}
		api.GET("/materials", mh.list)
		api.GET("/materials/:id", mh.get)
	}

	// File audio VOICEVOX hasil seeder: /audio/12.wav → <AudioDir>/12.wav.
	// Static memakai http.FileServer, yang menolak path "../" keluar folder.
	if d.AudioDir != "" {
		r.Static("/audio", d.AudioDir)
	}
	if d.StaticDir != "" {
		r.NoRoute(spa(d.StaticDir))
	}

	return r
}

// cors adalah middleware sederhana untuk mengizinkan frontend Vite.
// Middleware di Gin = fungsi yang menerima *gin.Context dan memanggil
// c.Next() untuk lanjut ke handler berikutnya.
func cors(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Access-Control-Allow-Credentials", "true")
		h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// spa melayani build frontend untuk semua path yang tidak cocok dengan route
// lain. File yang ada (misal /assets/index-xxx.js) dikirim apa adanya; path
// lain (/drill, /placement, ...) dapat index.html supaya React Router yang
// menangani. Path /api/* yang tidak dikenal tetap 404 JSON.
func spa(dir string) gin.HandlerFunc {
	index := filepath.Join(dir, "index.html")
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.JSON(http.StatusNotFound, gin.H{"error": "tidak ditemukan"})
			return
		}
		if strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/audio/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "tidak ditemukan"})
			return
		}
		// Clean("/" + p) membuang "../", jadi tidak bisa keluar dari dir.
		f := filepath.Join(dir, filepath.Clean("/"+p))
		if info, err := os.Stat(f); err == nil && !info.IsDir() {
			if strings.HasPrefix(p, "/assets/") {
				// Nama file Vite berisi hash konten → aman di-cache lama.
				c.Header("Cache-Control", "public, max-age=31536000, immutable")
			}
			c.File(f)
			return
		}
		c.Header("Cache-Control", "no-cache") // index.html selalu dicek ulang
		c.File(index)
	}
}
