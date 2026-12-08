// Package http berisi router Gin, handler, dan middleware.
// Namanya sama dengan net/http, jadi di file yang butuh keduanya
// salah satu diberi alias import (lihat cmd/api/main.go).
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

const maxUploadBytes = 10 << 20 // 10 MB, cukup untuk rekaman ~1 menit

// NewRouter menyusun semua route. Dependency (engine STT, dll)
// dimasukkan lewat parameter, bukan variabel global, supaya gampang dites.
func NewRouter(stt speech.Transcriber, reader *scoring.Reader, frontendURL string) *gin.Engine {
	r := gin.Default() // sudah termasuk middleware Logger + Recovery
	r.MaxMultipartMemory = maxUploadBytes
	_ = r.SetTrustedProxies(nil) // belum di belakang proxy; jangan percaya header X-Forwarded-For
	r.Use(cors(frontendURL))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		sh := &speechHandler{stt: stt, reader: reader}
		api.POST("/speech/transcribe", sh.transcribe)
		api.POST("/practice/score", sh.score)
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
