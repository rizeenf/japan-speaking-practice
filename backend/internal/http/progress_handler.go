package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/progress"
)

type progressHandler struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

// get: GET /api/progress (wajib login) — XP, level, coin, streak,
// info tambal streak, dan daftar badge.
func (h *progressHandler) get(c *gin.Context) {
	s, err := progress.GetSummary(c.Request.Context(), h.q, c.GetInt64(ctxUserID), time.Now())
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

// repairStreak: POST /api/progress/repair-streak (wajib login).
// Menambal satu hari bolong (≤ 48 jam) dengan coin.
func (h *progressHandler) repairStreak(c *gin.Context) {
	res, err := h.repair(c.Request.Context(), c.GetInt64(ctxUserID))
	switch {
	case errors.Is(err, progress.ErrNothingToRepair):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, progress.ErrNotEnoughCoins):
		c.JSON(http.StatusPaymentRequired, gin.H{"error": err.Error()})
	case err != nil:
		internalError(c, err)
	default:
		c.JSON(http.StatusOK, res)
	}
}

// repair menjalankan RepairStreak dalam transaksi yang mengunci user_stats,
// supaya dua klik bersamaan tidak memotong coin dua kali.
func (h *progressHandler) repair(ctx context.Context, userID int64) (progress.RepairResult, error) {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return progress.RepairResult{}, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)
	qtx := h.q.WithTx(tx)

	stats, err := qtx.LockUserStats(ctx, userID)
	if err != nil {
		return progress.RepairResult{}, fmt.Errorf("lock user_stats: %w", err)
	}
	user, err := qtx.GetUserByID(ctx, userID)
	if err != nil {
		return progress.RepairResult{}, fmt.Errorf("get user: %w", err)
	}
	today := progress.Today(time.Now(), progress.Location(user.Timezone))

	res, err := progress.RepairStreak(ctx, qtx, stats, today)
	if err != nil {
		return res, err // sentinel error dibiarkan apa adanya supaya errors.Is tetap jalan
	}
	if err := tx.Commit(ctx); err != nil {
		return res, fmt.Errorf("commit: %w", err)
	}
	return res, nil
}
