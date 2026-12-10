// Package placement: tes penempatan level awal (N5 → N1).
package placement

const (
	PerLevel  = 2  // kalimat per level JLPT
	PassScore = 70 // rata-rata minimal supaya level dianggap lulus
	// DefaultLevel dipakai kalau tidak ada level yang lulus.
	DefaultLevel = 5
)

// LevelAvg = rata-rata skor satu level. Soal yang tidak dijawab dihitung 0,
// jadi berhenti di tengah tes tidak membuat level tinggi "lulus" dari satu soal.
type LevelAvg struct {
	Level    int     `json:"level"`
	Avg      float64 `json:"avg"`
	Answered int     `json:"answered"`
	Total    int     `json:"total"`
	Passed   bool    `json:"passed"`
}

// Averages menghitung rata-rata per level, urut N5 → N1.
// levels: level JLPT tiap materi soal; scores: skor yang sudah dijawab.
func Averages(levels map[int64]int, scores map[int64]float64) []LevelAvg {
	sum := map[int]float64{}
	count := map[int]int{}
	answered := map[int]int{}
	for id, lv := range levels {
		count[lv]++
		if s, ok := scores[id]; ok {
			sum[lv] += s
			answered[lv]++
		}
	}
	var out []LevelAvg
	for lv := 5; lv >= 1; lv-- {
		n := count[lv]
		if n == 0 {
			continue // level tanpa soal (belum ada materinya)
		}
		avg := sum[lv] / float64(n)
		out = append(out, LevelAvg{
			Level: lv, Avg: avg, Answered: answered[lv], Total: n,
			Passed: avg >= PassScore,
		})
	}
	return out
}

// ResultLevel = level tertinggi yang lulus BERURUTAN dari N5: berhenti di
// level pertama yang gagal (N5 gagal → N5). avgs harus urut N5 → N1,
// seperti hasil Averages.
func ResultLevel(avgs []LevelAvg) int {
	best := DefaultLevel
	for _, a := range avgs {
		if !a.Passed {
			break
		}
		best = a.Level
	}
	return best
}
