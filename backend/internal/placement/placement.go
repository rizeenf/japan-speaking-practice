package placement

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
)

var (
	ErrNoMaterials = errors.New("belum ada materi kalimat untuk placement test")
	ErrNotFound    = errors.New("placement test tidak ditemukan")
	ErrFinished    = errors.New("placement test sudah selesai")
	ErrNotInTest   = errors.New("materi ini bukan soal placement test tersebut")
)

// Start membuat tes baru dengan soal acak, PerLevel kalimat per level.
func Start(ctx context.Context, q *db.Queries, userID int64) (db.PlacementTest, error) {
	rows, err := q.PickPlacementMaterials(ctx, PerLevel)
	if err != nil {
		return db.PlacementTest{}, fmt.Errorf("pick materials: %w", err)
	}
	if len(rows) == 0 {
		return db.PlacementTest{}, ErrNoMaterials
	}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	t, err := q.CreatePlacementTest(ctx, db.CreatePlacementTestParams{UserID: userID, MaterialIds: ids})
	if err != nil {
		return t, fmt.Errorf("create placement: %w", err)
	}
	return t, nil
}

// Get mengambil tes milik user. Tes user lain dianggap tidak ada.
func Get(ctx context.Context, q *db.Queries, userID, testID int64) (db.PlacementTest, error) {
	t, err := q.GetPlacementTest(ctx, db.GetPlacementTestParams{ID: testID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return t, ErrNotFound
	}
	if err != nil {
		return t, fmt.Errorf("get placement: %w", err)
	}
	return t, nil
}

// CheckAnswerable memastikan tes belum selesai dan materi termasuk soalnya.
// Dipanggil SEBELUM transkripsi, supaya tidak membuang waktu engine.
func CheckAnswerable(t db.PlacementTest, materialID int64) error {
	if t.FinishedAt.Valid {
		return ErrFinished
	}
	if !slices.Contains(t.MaterialIds, materialID) {
		return ErrNotInTest
	}
	return nil
}

// View = tes + materi + skor per soal.
type View struct {
	Test      db.PlacementTest
	Materials []db.Material     // urut seperti material_ids (N5 → N1)
	Scores    map[int64]float64 // material_id → skor terakhir
	Averages  []LevelAvg
}

func Load(ctx context.Context, q *db.Queries, t db.PlacementTest) (View, error) {
	mats, err := q.MaterialsByIDs(ctx, t.MaterialIds)
	if err != nil {
		return View{}, fmt.Errorf("placement materials: %w", err)
	}
	byID := make(map[int64]db.Material, len(mats))
	for _, m := range mats {
		byID[m.ID] = m
	}
	answers, err := q.PlacementAnswers(ctx, t.ID)
	if err != nil {
		return View{}, fmt.Errorf("placement answers: %w", err)
	}

	v := View{Test: t, Scores: make(map[int64]float64, len(answers))}
	levels := make(map[int64]int, len(t.MaterialIds))
	for _, id := range t.MaterialIds {
		m, ok := byID[id]
		if !ok {
			continue // materi sudah dihapus: tidak dihitung
		}
		v.Materials = append(v.Materials, m)
		levels[id] = int(m.JlptLevel)
	}
	for _, a := range answers {
		v.Scores[a.MaterialID] = float64(a.Total)
	}
	v.Averages = Averages(levels, v.Scores)
	return v, nil
}

// Finish menghitung level akhir, menandai tes selesai, dan menyimpan level
// ke users.jlpt_level, dalam satu transaksi.
func Finish(ctx context.Context, pool *pgxpool.Pool, q *db.Queries, userID, testID int64) (View, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return View{}, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)
	qtx := q.WithTx(tx)

	t, err := Get(ctx, qtx, userID, testID)
	if err != nil {
		return View{}, err
	}
	if t.FinishedAt.Valid {
		return View{}, ErrFinished
	}
	v, err := Load(ctx, qtx, t)
	if err != nil {
		return v, err
	}
	level := ResultLevel(v.Averages)
	avgs, err := json.Marshal(v.Averages)
	if err != nil {
		return v, err
	}
	n, err := qtx.FinishPlacementTest(ctx, db.FinishPlacementTestParams{
		ID: t.ID, ResultLevel: pgtype.Int2{Int16: int16(level), Valid: true}, LevelAvgs: avgs,
	})
	if err != nil {
		return v, fmt.Errorf("finish placement: %w", err)
	}
	if n == 0 { // request finish paralel sudah lebih dulu
		return v, ErrFinished
	}
	if err := qtx.SetUserJLPTLevel(ctx, db.SetUserJLPTLevelParams{
		ID: userID, JlptLevel: pgtype.Int2{Int16: int16(level), Valid: true},
	}); err != nil {
		return v, fmt.Errorf("set user level: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return v, fmt.Errorf("commit: %w", err)
	}
	// Baca ulang supaya result_level/finished_at terisi di respons.
	if v.Test, err = Get(ctx, q, userID, testID); err != nil {
		return v, err
	}
	return v, nil
}
