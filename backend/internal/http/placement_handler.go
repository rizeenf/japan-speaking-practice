package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/placement"
)

// placementHandler memakai speechHandler untuk transkripsi + penilaian.
type placementHandler struct {
	sh *speechHandler
}

type placementItemJSON struct {
	Material materialJSON `json:"material"`
	Score    *float64     `json:"score"` // null = belum dijawab
}

type placementJSON struct {
	ID          int64                `json:"id"`
	PerLevel    int                  `json:"per_level"`
	PassScore   int                  `json:"pass_score"`
	Finished    bool                 `json:"finished"`
	ResultLevel *int16               `json:"result_level"` // null sampai selesai
	Items       []placementItemJSON  `json:"items"`
	Levels      []placement.LevelAvg `json:"levels"`
}

func toPlacementJSON(v placement.View) placementJSON {
	out := placementJSON{
		ID: v.Test.ID, PerLevel: placement.PerLevel, PassScore: placement.PassScore,
		Finished: v.Test.FinishedAt.Valid,
		Items:    make([]placementItemJSON, len(v.Materials)),
		Levels:   v.Averages,
	}
	if v.Test.ResultLevel.Valid {
		out.ResultLevel = &v.Test.ResultLevel.Int16
	}
	for i, m := range v.Materials {
		it := placementItemJSON{Material: toMaterialJSON(m)}
		if s, ok := v.Scores[m.ID]; ok {
			it.Score = &s
		}
		out.Items[i] = it
	}
	if out.Levels == nil {
		out.Levels = []placement.LevelAvg{}
	}
	return out
}

// placementError menerjemahkan error paket placement ke status HTTP.
func placementError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, placement.ErrNotFound), errors.Is(err, placement.ErrNoMaterials):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, placement.ErrFinished):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, placement.ErrNotInTest):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		internalError(c, err)
	}
}

// start: POST /api/placement — membuat tes baru.
func (h *placementHandler) start(c *gin.Context) {
	ctx := c.Request.Context()
	t, err := placement.Start(ctx, h.sh.q, c.GetInt64(ctxUserID))
	if err != nil {
		placementError(c, err)
		return
	}
	v, err := placement.Load(ctx, h.sh.q, t)
	if err != nil {
		placementError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toPlacementJSON(v))
}

// latest: GET /api/placement/latest — tes terakhir (selesai atau belum).
// 404 kalau belum pernah ikut.
func (h *placementHandler) latest(c *gin.Context) {
	ctx := c.Request.Context()
	t, err := h.sh.q.LatestPlacementTest(ctx, c.GetInt64(ctxUserID))
	if errors.Is(err, pgx.ErrNoRows) {
		placementError(c, placement.ErrNotFound)
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	v, err := placement.Load(ctx, h.sh.q, t)
	if err != nil {
		placementError(c, err)
		return
	}
	c.JSON(http.StatusOK, toPlacementJSON(v))
}

// testFromParam membaca :id dan mengambil tes milik user.
func (h *placementHandler) testFromParam(c *gin.Context) (db.PlacementTest, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "id tidak valid")
		return db.PlacementTest{}, false
	}
	t, err := placement.Get(c.Request.Context(), h.sh.q, c.GetInt64(ctxUserID), id)
	if err != nil {
		placementError(c, err)
		return t, false
	}
	return t, true
}

type placementAnswerResponse struct {
	scoreResponse
	Placement placementJSON `json:"placement"`
}

// answer: POST /api/placement/:id/answers — multipart "audio" + "material_id".
// Dinilai di server (client tidak mengirim skor), TIDAK memberi XP.
func (h *placementHandler) answer(c *gin.Context) {
	t, ok := h.testFromParam(c)
	if !ok {
		return
	}
	materialID, err := strconv.ParseInt(c.PostForm("material_id"), 10, 64)
	if err != nil {
		badRequest(c, "material_id tidak valid")
		return
	}
	if err := placement.CheckAnswerable(t, materialID); err != nil {
		placementError(c, err)
		return
	}
	ctx := c.Request.Context()
	m, err := h.sh.q.GetMaterial(ctx, materialID)
	if err != nil {
		internalError(c, err)
		return
	}
	resp, ok := h.sh.evaluate(c, m.Text)
	if !ok {
		return
	}
	// Tes bisa saja diselesaikan selama transkripsi berjalan; jawaban yang
	// masuk setelah itu hanya tersimpan, tidak mengubah level yang sudah diputuskan.
	if err := h.sh.q.UpsertPlacementAnswer(ctx, db.UpsertPlacementAnswerParams{
		TestID: t.ID, MaterialID: m.ID, Total: float32(resp.Total),
	}); err != nil {
		internalError(c, err)
		return
	}
	v, err := placement.Load(ctx, h.sh.q, t)
	if err != nil {
		placementError(c, err)
		return
	}
	c.JSON(http.StatusOK, placementAnswerResponse{scoreResponse: resp, Placement: toPlacementJSON(v)})
}

// finish: POST /api/placement/:id/finish — hitung level dan simpan ke user.
// Soal yang belum dijawab dihitung 0.
func (h *placementHandler) finish(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "id tidak valid")
		return
	}
	v, err := placement.Finish(c.Request.Context(), h.sh.pool, h.sh.q, c.GetInt64(ctxUserID), id)
	if err != nil {
		placementError(c, err)
		return
	}
	c.JSON(http.StatusOK, toPlacementJSON(v))
}
