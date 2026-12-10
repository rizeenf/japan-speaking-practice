// Package progress berisi aturan game: XP, level, coin, streak, badge.
//
// File ini hanya berisi fungsi murni (tanpa database) supaya mudah dites.
// Bagian yang menyentuh database ada di progress.go.
package progress

import (
	"math"
	"time"
)

const (
	bonusThreshold = 90 // skor total minimal untuk bonus XP
	bonusXP        = 5

	// StreakRepairCost = harga menambal satu hari bolong.
	StreakRepairCost = 20
)

// Milestone streak: coin diberikan sekali seumur akun, saat longest_streak
// pertama kali mencapai Days. Memakai longest (bukan current) supaya streak
// yang putus lalu naik lagi, atau ditambal, tidak memberi coin dua kali.
type Milestone struct {
	Days  int `json:"days"`
	Coins int `json:"coins"`
}

var streakMilestones = []Milestone{
	{3, 10}, {7, 25}, {14, 50}, {30, 100}, {60, 200}, {100, 400},
}

// ScoreXP = round(total / 10), +5 kalau total >= 90.
func ScoreXP(total float64) int {
	xp := int(math.Round(total / 10))
	if total >= bonusThreshold {
		xp += bonusXP
	}
	return xp
}

// AttemptXP menerapkan anti-farming: hanya attempt terbaik per materi per
// hari yang memberi XP. alreadyToday = XP yang sudah didapat dari materi
// yang sama hari ini. Attempt yang lebih baik hanya mendapat selisihnya,
// sehingga jumlah XP satu materi per hari = ScoreXP(skor terbaik hari itu).
func AttemptXP(total float64, alreadyToday int) int {
	return max(0, ScoreXP(total)-alreadyToday) // max bawaan sejak Go 1.21
}

// Level adalah posisi user di kurva level.
type Level struct {
	Level     int `json:"level"`
	XPInLevel int `json:"xp_in_level"` // XP yang sudah terkumpul di level ini
	XPForNext int `json:"xp_for_next"` // XP yang dibutuhkan untuk naik dari level ini
}

// LevelFor: naik dari level L ke L+1 butuh 100 × L XP.
// Jadi level 2 = 100 XP total, level 3 = 300, level 4 = 600, dst.
func LevelFor(xp int) Level {
	lvl, need := 1, 100
	for xp >= need {
		xp -= need
		lvl++
		need = 100 * lvl
	}
	return Level{Level: lvl, XPInLevel: xp, XPForNext: need}
}

// MilestoneCoins = total coin milestone yang terlewati saat longest_streak
// naik dari oldLongest ke newLongest.
func MilestoneCoins(oldLongest, newLongest int) int {
	coins := 0
	for _, m := range streakMilestones {
		if oldLongest < m.Days && m.Days <= newLongest {
			coins += m.Coins
		}
	}
	return coins
}

// NextMilestone = milestone berikutnya yang belum pernah dicapai.
// ok = false kalau semuanya sudah tercapai.
func NextMilestone(longest int) (m Milestone, ok bool) {
	for _, m := range streakMilestones {
		if m.Days > longest {
			return m, true
		}
	}
	return Milestone{}, false
}

// --- Tanggal ---
//
// Hari kalender direpresentasikan sebagai time.Time jam 00:00 UTC. UTC di
// sini hanya "wadah" tanggal, bukan zona waktu user. Konversi dari waktu
// sebenarnya ke tanggal user dilakukan sekali di Today.

// Today = tanggal hari ini di zona waktu loc.
func Today(now time.Time, loc *time.Location) time.Time {
	y, m, d := now.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// DayBounds = rentang waktu [start, end) dari satu tanggal di zona loc.
// AddDate (bukan +24 jam) supaya tetap benar di zona yang punya DST.
func DayBounds(day time.Time, loc *time.Location) (start, end time.Time) {
	start = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 0, 1)
}

// Days adalah himpunan tanggal aktif. Kuncinya string "2006-01-02" karena
// membandingkan time.Time dengan == ikut membandingkan lokasi.
type Days map[string]bool

func NewDays(dates []time.Time) Days {
	d := make(Days, len(dates))
	for _, t := range dates {
		d.Add(t)
	}
	return d
}

func (d Days) Add(t time.Time)      { d[t.Format(time.DateOnly)] = true }
func (d Days) Has(t time.Time) bool { return d[t.Format(time.DateOnly)] }

// Streak = jumlah hari aktif berturut-turut yang berakhir hari ini, atau
// kemarin kalau hari ini belum latihan (streak belum putus sampai hari
// ini berakhir).
func Streak(active Days, today time.Time) int {
	day := today
	if !active.Has(day) {
		day = day.AddDate(0, 0, -1)
	}
	n := 0
	for active.Has(day) {
		n++
		day = day.AddDate(0, 0, -1)
	}
	return n
}

// RepairableDay mencari satu hari bolong yang masih boleh ditambal.
// Syarat: tepat satu hari bolong di antara hari aktif, dan hari itu
// berakhir ≤ 48 jam yang lalu, jadi hanya kemarin atau lusa kemarin:
//
//   - kemarin bolong, 2 hari lalu aktif;
//   - 2 hari lalu bolong, 3 hari lalu aktif, dan kemarin aktif
//     (kalau kemarin juga bolong, lubangnya 2 hari → tidak bisa ditambal).
func RepairableDay(active Days, today time.Time) (time.Time, bool) {
	yesterday := today.AddDate(0, 0, -1)
	if !active.Has(yesterday) && active.Has(yesterday.AddDate(0, 0, -1)) {
		return yesterday, true
	}
	d := today.AddDate(0, 0, -2)
	if !active.Has(d) && active.Has(d.AddDate(0, 0, -1)) && active.Has(yesterday) {
		return d, true
	}
	return time.Time{}, false
}
