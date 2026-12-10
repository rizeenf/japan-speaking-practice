package http

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSPA(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir() // folder sementara, dihapus otomatis setelah test
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("INDEX"), 0o644)
	os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("JS"), 0o644)

	r := gin.New()
	r.NoRoute(spa(dir))

	tests := []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/", 200, "INDEX"},
		{"GET", "/drill", 200, "INDEX"},
		{"GET", "/assets/app.js", 200, "JS"},
		{"GET", "/assets/tidak-ada.js", 200, "INDEX"},
		{"GET", "/a/%2e%2e/%2e%2e/%2e%2e/etc/passwd", 400, "invalid URL path"}, // traversal: ditolak http.ServeFile
		{"GET", "/api/tidak-ada", 404, "tidak ditemukan"},
		{"POST", "/drill", 404, "tidak ditemukan"},
	}
	for _, tt := range tests {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
		if w.Code != tt.status || !strings.Contains(w.Body.String(), tt.body) {
			t.Errorf("%s %s = %d %q, want %d %q", tt.method, tt.path, w.Code, w.Body.String(), tt.status, tt.body)
		}
	}
}
