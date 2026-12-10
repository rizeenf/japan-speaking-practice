package progress

import (
	"testing"
	"time"
)

func TestScoreXP(t *testing.T) {
	tests := []struct {
		total float64
		want  int
	}{
		{0, 0},
		{44.9, 4},
		{45, 5}, // math.Round membulatkan .5 menjauhi nol
		{89.9, 9},
		{90, 14}, // 9 + bonus 5
		{100, 15},
	}
	for _, tt := range tests {
		if got := ScoreXP(tt.total); got != tt.want {
			t.Errorf("ScoreXP(%v) = %d, want %d", tt.total, got, tt.want)
		}
	}
}

func TestAttemptXP(t *testing.T) {
	tests := []struct {
		name    string
		total   float64
		already int
		want    int
	}{
		{"attempt pertama hari ini", 80, 0, 8},
		{"lebih baik: dapat selisih", 95, 8, 7}, // 15 - 8
		{"lebih buruk: 0", 60, 15, 0},
		{"sama: 0", 95, 15, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AttemptXP(tt.total, tt.already); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestLevelFor(t *testing.T) {
	tests := []struct {
		xp   int
		want Level
	}{
		{0, Level{1, 0, 100}},
		{99, Level{1, 99, 100}},
		{100, Level{2, 0, 200}},
		{299, Level{2, 199, 200}},
		{300, Level{3, 0, 300}},
		{650, Level{4, 50, 400}},
	}
	for _, tt := range tests {
		if got := LevelFor(tt.xp); got != tt.want {
			t.Errorf("LevelFor(%d) = %+v, want %+v", tt.xp, got, tt.want)
		}
	}
}

func TestMilestoneCoins(t *testing.T) {
	tests := []struct {
		old, new, want int
	}{
		{0, 2, 0},
		{2, 3, 10},
		{3, 3, 0},       // sudah pernah, tidak dobel
		{2, 7, 10 + 25}, // tambal bisa melompati beberapa milestone
		{7, 8, 0},
	}
	for _, tt := range tests {
		if got := MilestoneCoins(tt.old, tt.new); got != tt.want {
			t.Errorf("MilestoneCoins(%d, %d) = %d, want %d", tt.old, tt.new, got, tt.want)
		}
	}
}

// d membuat tanggal relatif terhadap "hari ini" = 10 Des 2026.
var today = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)

func d(offset int) time.Time { return today.AddDate(0, 0, offset) }

func days(offsets ...int) Days {
	ds := Days{}
	for _, o := range offsets {
		ds.Add(d(o))
	}
	return ds
}

func TestStreak(t *testing.T) {
	tests := []struct {
		name   string
		active Days
		want   int
	}{
		{"kosong", days(), 0},
		{"hanya hari ini", days(0), 1},
		{"belum latihan hari ini, kemarin aktif", days(-1, -2), 2},
		{"3 hari termasuk hari ini", days(0, -1, -2), 3},
		{"putus kemarin", days(0, -2, -3), 1},
		{"terakhir 2 hari lalu: 0", days(-2, -3), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Streak(tt.active, today); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRepairableDay(t *testing.T) {
	tests := []struct {
		name   string
		active Days
		want   int // offset hari yang ditambal
		ok     bool
	}{
		{"kemarin bolong", days(-2, -3), -1, true},
		{"kemarin bolong, hari ini sudah latihan", days(0, -2), -1, true},
		{"2 hari lalu bolong, kemarin aktif", days(-1, -3), -2, true},
		{"lubang 2 hari", days(-3, -4), 0, false},
		{"lubang 2 hari, hari ini latihan", days(0, -3), 0, false},
		{"tidak ada lubang", days(0, -1, -2), 0, false},
		{"2 hari lalu bolong tapi kemarin juga", days(-3), 0, false},
		{"bolong 3 hari lalu: lewat 48 jam", days(-1, -2, -4), 0, false},
		{"user baru", days(), 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := RepairableDay(tt.active, today)
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}
			if ok && !got.Equal(d(tt.want)) {
				t.Errorf("day = %s, want %s", got.Format(time.DateOnly), d(tt.want).Format(time.DateOnly))
			}
		})
	}
}

func TestTodayAndBounds(t *testing.T) {
	jkt := time.FixedZone("WIB", 7*3600)
	// 9 Des 18:30 UTC = 10 Des 01:30 WIB → "hari ini" bagi user Jakarta = 10 Des.
	now := time.Date(2026, 12, 9, 18, 30, 0, 0, time.UTC)
	if got := Today(now, jkt); !got.Equal(today) {
		t.Fatalf("Today = %s, want 2026-12-10", got.Format(time.DateOnly))
	}
	start, end := DayBounds(today, jkt)
	if want := time.Date(2026, 12, 9, 17, 0, 0, 0, time.UTC); !start.Equal(want) {
		t.Errorf("start = %s, want %s", start.UTC(), want)
	}
	if end.Sub(start) != 24*time.Hour {
		t.Errorf("end - start = %s, want 24h", end.Sub(start))
	}
}
