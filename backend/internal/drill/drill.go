package drill

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/progress"
)

// ErrNoMaterials: level ini belum punya kalimat sama sekali.
var ErrNoMaterials = errors.New("belum ada materi kalimat untuk level ini")

func pgDate(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

// Ensure mengambil drill (day, level), membuatnya dulu kalau belum ada.
// Pembuatan memakai ON CONFLICT DO NOTHING, jadi aman kalau dua user
// meminta drill yang sama pada saat bersamaan: keduanya membaca baris yang sama.
func Ensure(ctx context.Context, q *db.Queries, day time.Time, level int16) (db.DailyDrill, error) {
	key := db.GetDailyDrillParams{Date: pgDate(day), JlptLevel: level}
	d, err := q.GetDailyDrill(ctx, key)
	if err == nil {
		return d, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return d, fmt.Errorf("get drill: %w", err)
	}

	err = q.CreateDailyDrill(ctx, db.CreateDailyDrillParams{DrillDate: pgDate(day), JlptLevel: level, Size: Size})
	if err != nil {
		return d, fmt.Errorf("create drill: %w", err)
	}
	d, err = q.GetDailyDrill(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) { // HAVING count(*) > 0 tidak menyisipkan apa-apa
		return d, ErrNoMaterials
	}
	if err != nil {
		return d, fmt.Errorf("get drill: %w", err)
	}
	return d, nil
}

// bestToday = skor terbaik hari ini (zona loc) per materi di ids.
func bestToday(ctx context.Context, q *db.Queries, userID int64, ids []int64,
	day time.Time, loc *time.Location) (map[int64]float64, error) {
	start, end := progress.DayBounds(day, loc)
	rows, err := q.BestTotalsBetween(ctx, db.BestTotalsBetweenParams{
		UserID:   userID,
		Ids:      ids,
		DayStart: pgtype.Timestamptz{Time: start, Valid: true},
		DayEnd:   pgtype.Timestamptz{Time: end, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("best totals: %w", err)
	}
	best := make(map[int64]float64, len(rows))
	for _, r := range rows {
		best[r.MaterialID] = r.BestTotal
	}
	return best, nil
}

// --- Tampilan drill untuk GET /api/drills/today ---

type Item struct {
	Material  db.Material
	BestToday *float64 // nil = belum dikerjakan hari ini
	Passed    bool
}

type View struct {
	Date            string // "2006-01-02", zona waktu user
	Level           int16
	Items           []Item
	Status          Status
	Completed       bool // sudah tercatat selesai (hadiah sudah diproses)
	CoinsEarned     int  // coin yang didapat dari drill ini
	RewardAvailable bool // true = belum dapat coin drill hari ini (dari level mana pun)
}

// Today membangun drill hari ini (zona waktu user) beserta kemajuan user.
func Today(ctx context.Context, q *db.Queries, userID int64, now time.Time, level int16) (View, error) {
	user, err := q.GetUserByID(ctx, userID)
	if err != nil {
		return View{}, fmt.Errorf("get user: %w", err)
	}
	loc := progress.Location(user.Timezone)
	today := progress.Today(now, loc)

	d, err := Ensure(ctx, q, today, level)
	if err != nil {
		return View{}, err
	}
	mats, err := q.MaterialsByIDs(ctx, d.MaterialIds)
	if err != nil {
		return View{}, fmt.Errorf("drill materials: %w", err)
	}
	byID := make(map[int64]db.Material, len(mats))
	for _, m := range mats {
		byID[m.ID] = m
	}
	best, err := bestToday(ctx, q, userID, d.MaterialIds, today, loc)
	if err != nil {
		return View{}, err
	}
	done, err := q.DrillCompletionsOn(ctx, db.DrillCompletionsOnParams{UserID: userID, Date: pgDate(today)})
	if err != nil {
		return View{}, fmt.Errorf("drill completions: %w", err)
	}

	v := View{
		Date:            today.Format(time.DateOnly),
		Level:           level,
		Items:           make([]Item, 0, len(d.MaterialIds)),
		Status:          Progress(d.MaterialIds, best),
		RewardAvailable: len(done) == 0,
	}
	// Urutan item mengikuti material_ids (urutan acak yang dibekukan),
	// bukan urutan hasil query.
	for _, id := range d.MaterialIds {
		m, ok := byID[id]
		if !ok {
			continue // materi sudah dihapus
		}
		it := Item{Material: m}
		if b, ok := best[id]; ok {
			it.BestToday = &b // b variabel baru tiap iterasi (Go ≥ 1.22), aman diambil alamatnya
			it.Passed = b >= PassScore
		}
		v.Items = append(v.Items, it)
	}
	for _, c := range done {
		if c.JlptLevel == level {
			v.Completed = true
			v.CoinsEarned = int(c.Coins)
		}
	}
	return v, nil
}

// --- Cek selesai setelah attempt ---

// Completion = drill yang baru saja diselesaikan oleh sebuah attempt.
type Completion struct {
	Level int    `json:"level"`
	Date  string `json:"date"`
	Coins int    `json:"coins"`
}

// CheckCompletion dipanggil setelah attempt di-insert, di transaksi yang
// sama (user_stats sudah dikunci). Kalau attempt itu membuat drill hari ini
// lengkap, drill dicatat selesai dan hasilnya dikembalikan; coin-nya
// ditambahkan pemanggil lewat progress.ApplyAttempt.
// Hasil nil (tanpa error) = tidak ada drill yang baru selesai.
func CheckCompletion(ctx context.Context, q *db.Queries, userID int64, materialID pgtype.Int8,
	today time.Time, loc *time.Location) (*Completion, error) {
	if !materialID.Valid {
		return nil, nil // kalimat bebas
	}
	d, err := q.DrillContaining(ctx, db.DrillContainingParams{DrillDate: pgDate(today), MaterialID: materialID.Int64})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil // materi ini bukan bagian drill hari ini
	}
	if err != nil {
		return nil, fmt.Errorf("drill containing: %w", err)
	}

	best, err := bestToday(ctx, q, userID, d.MaterialIds, today, loc)
	if err != nil {
		return nil, err
	}
	if !Progress(d.MaterialIds, best).Complete() {
		return nil, nil
	}

	done, err := q.DrillCompletionsOn(ctx, db.DrillCompletionsOnParams{UserID: userID, Date: pgDate(today)})
	if err != nil {
		return nil, fmt.Errorf("drill completions: %w", err)
	}
	for _, c := range done {
		if c.JlptLevel == d.JlptLevel {
			return nil, nil // sudah selesai sebelumnya (attempt tambahan)
		}
	}

	coins := RewardFor(len(done))
	n, err := q.CompleteDrill(ctx, db.CompleteDrillParams{
		UserID: userID, Date: pgDate(today), JlptLevel: d.JlptLevel, Coins: int32(coins),
	})
	if err != nil {
		return nil, fmt.Errorf("complete drill: %w", err)
	}
	if n == 0 {
		return nil, nil
	}
	return &Completion{Level: int(d.JlptLevel), Date: today.Format(time.DateOnly), Coins: coins}, nil
}
