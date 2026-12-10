package http

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/drill"
)

type drillHandler struct {
	q *db.Queries
}

type drillItemJSON struct {
	Material  materialJSON `json:"material"`
	BestToday *float64     `json:"best_today"` // null = belum dikerjakan hari ini
	Passed    bool         `json:"passed"`
}

type drillJSON struct {
	Date            string          `json:"date"`
	Level           int16           `json:"level"`
	PassScore       int             `json:"pass_score"`
	Coins           int             `json:"coins"` // hadiah kalau selesai (sekali per hari)
	Done            int             `json:"done"`
	Total           int             `json:"total"`
	Completed       bool            `json:"completed"`
	CoinsEarned     int             `json:"coins_earned"`
	RewardAvailable bool            `json:"reward_available"`
	Items           []drillItemJSON `json:"items"`
}

// today: GET /api/drills/today?level=5 (wajib login). Level default N5.
func (h *drillHandler) today(c *gin.Context) {
	level := 5
	if s := c.Query("level"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 5 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "level harus 1–5"})
			return
		}
		level = n
	}

	v, err := drill.Today(c.Request.Context(), h.q, c.GetInt64(ctxUserID), time.Now(), int16(level))
	if errors.Is(err, drill.ErrNoMaterials) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	out := drillJSON{
		Date: v.Date, Level: v.Level, PassScore: drill.PassScore, Coins: drill.Coins,
		Done: v.Status.Done, Total: v.Status.Total,
		Completed: v.Completed, CoinsEarned: v.CoinsEarned, RewardAvailable: v.RewardAvailable,
		Items: make([]drillItemJSON, len(v.Items)),
	}
	for i, it := range v.Items {
		out.Items[i] = drillItemJSON{Material: toMaterialJSON(it.Material), BestToday: it.BestToday, Passed: it.Passed}
	}
	c.JSON(http.StatusOK, out)
}
