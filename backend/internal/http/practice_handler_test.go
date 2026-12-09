package http

import (
	"testing"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
)

func TestSummarize(t *testing.T) {
	// Rata-rata ditimbang jumlah attempt: (80×3 + 100×1) / 4 = 85.
	got := summarize([]db.DailyStatsRow{
		{Attempts: 3, AvgTotal: 80},
		{Attempts: 1, AvgTotal: 100},
	})
	if got.Attempts != 4 || got.AvgTotal != 85 || got.ActiveDays != 2 {
		t.Errorf("summarize = %+v", got)
	}

	empty := summarize(nil)
	if empty.Days == nil || empty.AvgTotal != 0 {
		t.Errorf("summarize(nil) = %+v, want Days [] dan AvgTotal 0", empty)
	}
}
