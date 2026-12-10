package progress

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
)

// DefaultTimezone dipakai kalau zona waktu user kosong atau tidak dikenal.
const DefaultTimezone = "Asia/Jakarta"

// Sentinel error: nilai error tetap yang bisa dicek pemanggil dengan
// errors.Is, misalnya untuk memilih status HTTP yang tepat.
var (
	ErrNothingToRepair = errors.New("tidak ada hari bolong yang bisa ditambal")
	ErrNotEnoughCoins  = errors.New("coin tidak cukup")
)

// Location memuat zona waktu IANA (misal "Asia/Jakarta").
// time.LoadLocation butuh database zona waktu; cmd/api meng-embed-nya
// lewat import _ "time/tzdata" supaya tidak bergantung pada OS.
func Location(name string) *time.Location {
	if loc, err := time.LoadLocation(name); err == nil && name != "" {
		return loc
	}
	loc, err := time.LoadLocation(DefaultTimezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

type Badge struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Reward = perubahan progres akibat satu aksi (attempt atau tambal streak).
type Reward struct {
	XP             int     `json:"xp"` // XP dari aksi ini
	TotalXP        int     `json:"total_xp"`
	Level          Level   `json:"level"`
	LeveledUp      bool    `json:"leveled_up"`
	Coins          int     `json:"coins"` // coin didapat dari aksi ini (milestone streak + drill)
	TotalCoins     int     `json:"total_coins"`
	Streak         int     `json:"streak"`
	StreakExtended bool    `json:"streak_extended"` // attempt pertama hari ini
	NewBadges      []Badge `json:"new_badges"`
}

func pgDate(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

// AttemptXPToday menghitung XP untuk attempt baru dengan anti-farming.
// Kalimat bebas (tanpa materialID) tidak memberi XP.
// q harus Queries yang terikat ke transaksi yang sudah mengunci user_stats.
func AttemptXPToday(ctx context.Context, q *db.Queries, userID int64, materialID pgtype.Int8,
	total float64, today time.Time, loc *time.Location) (int, error) {
	if !materialID.Valid {
		return 0, nil
	}
	start, end := DayBounds(today, loc)
	already, err := q.MaterialXPBetween(ctx, db.MaterialXPBetweenParams{
		UserID:     userID,
		MaterialID: materialID,
		DayStart:   pgtype.Timestamptz{Time: start, Valid: true},
		DayEnd:     pgtype.Timestamptz{Time: end, Valid: true},
	})
	if err != nil {
		return 0, fmt.Errorf("material xp: %w", err)
	}
	return AttemptXP(total, int(already)), nil
}

// ApplyAttempt mencatat attempt yang SUDAH di-insert ke daily_activity,
// lalu memperbarui XP, level, streak, coin, dan badge.
// stats = baris user_stats yang dikunci (FOR UPDATE) di transaksi yang sama.
// bonusCoins = coin dari sumber lain di attempt yang sama (daily drill).
func ApplyAttempt(ctx context.Context, q *db.Queries, stats db.UserStat,
	today time.Time, xp int, total float64, bonusCoins int) (Reward, error) {
	wasActiveToday := stats.LastActiveDate.Valid && stats.LastActiveDate.Time.Equal(today)

	err := q.AddDailyActivity(ctx, db.AddDailyActivityParams{
		UserID: stats.UserID, Date: pgDate(today), Xp: int32(xp),
	})
	if err != nil {
		return Reward{}, fmt.Errorf("daily activity: %w", err)
	}

	r, err := settle(ctx, q, stats, today, xp, bonusCoins, 0, pgDate(today))
	if err != nil {
		return Reward{}, err
	}
	r.StreakExtended = !wasActiveToday

	// Badge yang bergantung pada attempt (badge streak ada di settle).
	if total >= bonusThreshold {
		if r.NewBadges, err = award(ctx, q, stats.UserID, "first_90", r.NewBadges); err != nil {
			return Reward{}, err
		}
	}
	n, err := q.CountAttempts(ctx, stats.UserID)
	if err != nil {
		return Reward{}, fmt.Errorf("count attempts: %w", err)
	}
	if n >= 100 {
		if r.NewBadges, err = award(ctx, q, stats.UserID, "attempts_100", r.NewBadges); err != nil {
			return Reward{}, err
		}
	}
	return r, nil
}

// RepairResult = hasil tambal streak.
type RepairResult struct {
	Date string `json:"date"` // hari yang ditambal, "2006-01-02"
	Reward
}

// RepairStreak menambal satu hari bolong dengan coin.
// stats harus sudah dikunci (FOR UPDATE) di transaksi yang sama.
func RepairStreak(ctx context.Context, q *db.Queries, stats db.UserStat, today time.Time) (RepairResult, error) {
	active, err := activeDays(ctx, q, stats.UserID)
	if err != nil {
		return RepairResult{}, err
	}
	day, ok := RepairableDay(active, today)
	if !ok {
		return RepairResult{}, ErrNothingToRepair
	}
	if stats.Coins < StreakRepairCost {
		return RepairResult{}, ErrNotEnoughCoins
	}
	if err := q.RepairDay(ctx, db.RepairDayParams{UserID: stats.UserID, Date: pgDate(day)}); err != nil {
		return RepairResult{}, fmt.Errorf("repair day: %w", err)
	}
	// last_active_date tidak berubah: menambal bukan latihan.
	r, err := settle(ctx, q, stats, today, 0, 0, StreakRepairCost, stats.LastActiveDate)
	if err != nil {
		return RepairResult{}, err
	}
	return RepairResult{Date: day.Format(time.DateOnly), Reward: r}, nil
}

// settle menghitung ulang streak dari daily_activity, menambah XP,
// memberi coin milestone + coinGain, mengurangi coinCost, menyimpan
// user_stats, dan memberi badge streak.
func settle(ctx context.Context, q *db.Queries, stats db.UserStat, today time.Time,
	xpGain, coinGain, coinCost int, lastActive pgtype.Date) (Reward, error) {
	active, err := activeDays(ctx, q, stats.UserID)
	if err != nil {
		return Reward{}, err
	}
	streak := Streak(active, today)
	longest := max(int(stats.LongestStreak), streak)
	gained := MilestoneCoins(int(stats.LongestStreak), longest) + coinGain

	r := Reward{
		XP:         xpGain,
		TotalXP:    int(stats.Xp) + xpGain,
		Coins:      gained,
		TotalCoins: int(stats.Coins) + gained - coinCost,
		Streak:     streak,
		NewBadges:  []Badge{}, // [] bukan null di JSON
	}
	r.Level = LevelFor(r.TotalXP)
	r.LeveledUp = r.Level.Level > int(stats.Level)

	err = q.UpdateUserStats(ctx, db.UpdateUserStatsParams{
		UserID:         stats.UserID,
		Xp:             int32(r.TotalXP),
		Level:          int32(r.Level.Level),
		Coins:          int32(r.TotalCoins),
		CurrentStreak:  int32(streak),
		LongestStreak:  int32(longest),
		LastActiveDate: lastActive,
	})
	if err != nil {
		return Reward{}, fmt.Errorf("update user_stats: %w", err)
	}

	if streak >= 7 {
		if r.NewBadges, err = award(ctx, q, stats.UserID, "streak_7", r.NewBadges); err != nil {
			return Reward{}, err
		}
	}
	return r, nil
}

func activeDays(ctx context.Context, q *db.Queries, userID int64) (Days, error) {
	rows, err := q.ActiveDates(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("active dates: %w", err)
	}
	d := make(Days, len(rows))
	for _, r := range rows {
		d.Add(r.Time)
	}
	return d, nil
}

// award memberi badge kalau belum punya, lalu menambahkannya ke list.
func award(ctx context.Context, q *db.Queries, userID int64, code string, list []Badge) ([]Badge, error) {
	rows, err := q.AwardBadge(ctx, db.AwardBadgeParams{UserID: userID, BadgeCode: code})
	if err != nil {
		return list, fmt.Errorf("award badge %s: %w", code, err)
	}
	for _, b := range rows { // 0 baris = sudah punya
		list = append(list, Badge{Code: b.Code, Name: b.Name, Description: b.Description})
	}
	return list, nil
}

// --- Ringkasan untuk GET /api/progress ---

type RepairInfo struct {
	Date        string `json:"date"`
	Cost        int    `json:"cost"`
	CanAfford   bool   `json:"can_afford"`
	StreakAfter int    `json:"streak_after"` // streak kalau ditambal
}

type BadgeStatus struct {
	Badge
	EarnedAt *time.Time `json:"earned_at"` // null = belum didapat
}

type Summary struct {
	XP            int           `json:"xp"`
	Level         Level         `json:"level"`
	Coins         int           `json:"coins"`
	Streak        int           `json:"streak"`
	LongestStreak int           `json:"longest_streak"`
	ActiveToday   bool          `json:"active_today"`
	Today         string        `json:"today"`
	Timezone      string        `json:"timezone"`
	NextMilestone *Milestone    `json:"next_milestone"` // null kalau semua tercapai
	Repair        *RepairInfo   `json:"repair"`         // null kalau tidak ada yang bisa ditambal
	Badges        []BadgeStatus `json:"badges"`
}

// GetSummary membaca progres user. Streak dihitung ulang dari
// daily_activity, karena current_streak di user_stats hanya diperbarui saat
// ada attempt dan bisa basi (misal user tidak latihan 3 hari).
func GetSummary(ctx context.Context, q *db.Queries, userID int64, now time.Time) (Summary, error) {
	user, err := q.GetUserByID(ctx, userID)
	if err != nil {
		return Summary{}, fmt.Errorf("get user: %w", err)
	}
	stats, err := q.GetUserStats(ctx, userID)
	if err != nil {
		return Summary{}, fmt.Errorf("get stats: %w", err)
	}
	active, err := activeDays(ctx, q, userID)
	if err != nil {
		return Summary{}, err
	}
	badges, err := q.ListBadges(ctx, userID)
	if err != nil {
		return Summary{}, fmt.Errorf("list badges: %w", err)
	}

	loc := Location(user.Timezone)
	today := Today(now, loc)
	s := Summary{
		XP:            int(stats.Xp),
		Level:         LevelFor(int(stats.Xp)),
		Coins:         int(stats.Coins),
		Streak:        Streak(active, today),
		LongestStreak: int(stats.LongestStreak),
		ActiveToday:   active.Has(today),
		Today:         today.Format(time.DateOnly),
		Timezone:      loc.String(),
		Badges:        make([]BadgeStatus, 0, len(badges)),
	}
	if m, ok := NextMilestone(s.LongestStreak); ok {
		s.NextMilestone = &m
	}
	if day, ok := RepairableDay(active, today); ok {
		active.Add(day) // simulasi: streak kalau hari itu ditambal
		s.Repair = &RepairInfo{
			Date:        day.Format(time.DateOnly),
			Cost:        StreakRepairCost,
			CanAfford:   s.Coins >= StreakRepairCost,
			StreakAfter: Streak(active, today),
		}
	}
	for _, b := range badges {
		bs := BadgeStatus{Badge: Badge{Code: b.Code, Name: b.Name, Description: b.Description}}
		if b.EarnedAt.Valid {
			t := b.EarnedAt.Time
			bs.EarnedAt = &t
		}
		s.Badges = append(s.Badges, bs)
	}
	return s, nil
}
