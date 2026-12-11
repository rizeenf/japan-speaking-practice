package scoring

import (
	"errors"
	"math"
	"strings"
)

// Segment adalah potongan transkrip dengan timestamp (detik).
// Sengaja didefinisikan ulang di sini (tidak import package speech)
// supaya package scoring tidak bergantung pada engine STT.
type Segment struct {
	Start float64
	End   float64
}

// Result adalah skor lengkap satu attempt. Semua skor 0–100.
type Result struct {
	Accuracy     float64      `json:"accuracy"`
	Completeness float64      `json:"completeness"`
	Fluency      float64      `json:"fluency"`
	Total        float64      `json:"total"`
	TargetKana   string       `json:"target_kana"`
	HeardKana    string       `json:"heard_kana"`
	Morae        []MoraResult `json:"morae"`
	Extra        int          `json:"extra"`
}

// Ambang fluency. Penutur asli sekitar 7–8 mora/detik; untuk pelajar
// rentang wajarnya dibuat longgar. Angka-angka ini bisa di-tuning.
const (
	rateMin      = 1.0 // ≤ ini → skor kecepatan 0
	rateOKLow    = 4.0 // rentang wajar: skor kecepatan 100
	rateOKHigh   = 9.0
	rateMax      = 14.0 // ≥ ini → skor kecepatan turun ke rateFloor
	rateFloor    = 50.0 // terlalu cepat tidak dihukum seberat terlalu lambat
	pauseSec     = 1.0  // jeda antar segmen lebih dari ini = jeda panjang
	pausePenalty = 15.0
)

var ErrEmptyTarget = errors.New("scoring: target kosong")

// Score membandingkan target dan ucapan yang sudah berupa kana
// (hiragana/katakana mentah). Script aslinya dipakai untuk tampilan.
func Score(targetKana, heardKana string, segs []Segment) (Result, error) {
	return ScoreMorae(normalizeLong(kanaMorae(targetKana)), normalizeLong(kanaMorae(heardKana)), segs)
}

// ScoreMorae adalah inti penilaian, dari mora yang sudah dinormalisasi.
func ScoreMorae(target, heard []Mora, segs []Segment) (Result, error) {
	if len(target) == 0 {
		return Result{}, ErrEmptyTarget
	}

	al := Align(target, heard)

	ok := 0
	for _, mr := range al.Morae {
		if mr.Status == StatusOK {
			ok++
		}
	}

	accuracy := math.Max(0, 100*(1-float64(al.Distance)/float64(len(target))))
	completeness := 100 * float64(ok) / float64(len(target))
	fluency := Fluency(len(heard), segs)

	return Result{
		Accuracy:     round1(accuracy),
		Completeness: round1(completeness),
		Fluency:      round1(fluency),
		Total:        round1(0.6*accuracy + 0.2*completeness + 0.2*fluency),
		TargetKana:   joinText(target),
		HeardKana:    joinText(heard),
		Morae:        al.Morae,
		Extra:        al.Extra,
	}, nil
}

// Fluency menilai kecepatan bicara (mora/detik) dan jeda panjang.
// Durasi bicara = awal segmen pertama s/d akhir segmen terakhir.
func Fluency(heardMorae int, segs []Segment) float64 {
	if heardMorae == 0 || len(segs) == 0 {
		return 0
	}
	span := segs[len(segs)-1].End - segs[0].Start
	if span <= 0 {
		return 0
	}

	score := rateScore(float64(heardMorae) / span)
	for i := 1; i < len(segs); i++ {
		if segs[i].Start-segs[i-1].End > pauseSec {
			score -= pausePenalty
		}
	}
	return math.Max(0, score)
}

// rateScore: 100 di rentang wajar, turun linear di luar rentang itu.
func rateScore(rate float64) float64 {
	switch {
	case rate <= rateMin:
		return 0
	case rate < rateOKLow:
		return 100 * (rate - rateMin) / (rateOKLow - rateMin)
	case rate <= rateOKHigh:
		return 100
	case rate < rateMax:
		return 100 - (100-rateFloor)*(rate-rateOKHigh)/(rateMax-rateOKHigh)
	default:
		return rateFloor
	}
}

// joinText menggabungkan bentuk tampilan mora (きょうはいいてんき...).
func joinText(ms []Mora) string {
	var b strings.Builder
	for _, m := range ms {
		b.WriteString(m.Text)
	}
	return b.String()
}

func round1(x float64) float64 {
	return math.Round(x*10) / 10
}
