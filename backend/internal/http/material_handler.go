package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
)

type materialHandler struct {
	q *db.Queries
}

// materialJSON = bentuk materi untuk frontend. audio_url sudah berupa
// path siap pakai ("/audio/12.wav"), atau kosong kalau belum ada audio.
type materialJSON struct {
	ID        int64    `json:"id"`
	JlptLevel int16    `json:"jlpt_level"`
	Kind      string   `json:"kind"`
	Text      string   `json:"text"`
	Ruby      string   `json:"ruby"`
	Kana      string   `json:"kana"`
	MeaningID string   `json:"meaning_id"`
	AudioURL  string   `json:"audio_url,omitempty"`
	Tags      []string `json:"tags"`
}

func toMaterialJSON(m db.Material) materialJSON {
	out := materialJSON{
		ID: m.ID, JlptLevel: m.JlptLevel, Kind: m.Kind, Text: m.Text,
		Ruby: m.Ruby, Kana: m.Kana, MeaningID: m.MeaningID, Tags: m.Tags,
	}
	if out.Ruby == "" {
		out.Ruby = m.Text
	}
	if m.AudioPath.Valid {
		out.AudioURL = "/audio/" + m.AudioPath.String
	}
	return out
}

// list: GET /api/materials?level=5&kind=sentence (keduanya opsional)
func (h *materialHandler) list(c *gin.Context) {
	// pgtype.Int2/Text dengan Valid=false dikirim sebagai NULL = "tanpa filter".
	var p db.ListMaterialsParams
	p.Limit = 200
	if s := c.Query("level"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 5 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "level harus 1–5"})
			return
		}
		p.JlptLevel = pgtype.Int2{Int16: int16(n), Valid: true}
	}
	if s := c.Query("kind"); s != "" {
		p.Kind = pgtype.Text{String: s, Valid: true}
	}

	rows, err := h.q.ListMaterials(c.Request.Context(), p)
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]materialJSON, len(rows)) // make(..., 0 item) tetap di-encode [] bukan null
	for i, m := range rows {
		out[i] = toMaterialJSON(m)
	}
	c.JSON(http.StatusOK, gin.H{"materials": out})
}

// get: GET /api/materials/:id
func (h *materialHandler) get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak valid"})
		return
	}
	m, err := h.q.GetMaterial(c.Request.Context(), id)
	// errors.Is memeriksa rantai error (termasuk yang di-wrap dengan %w).
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "materi tidak ditemukan"})
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, toMaterialJSON(m))
}
