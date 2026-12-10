// Package drill berisi daily drill: set kalimat harian per level JLPT,
// sama untuk semua user di level itu pada tanggal yang sama.
//
// File ini hanya berisi aturan murni (tanpa database) supaya mudah dites.
// Bagian yang menyentuh database ada di drill.go.
package drill

const (
	// Size = jumlah kalimat per drill (bisa kurang kalau materinya sedikit).
	Size = 5
	// PassScore = skor total minimal supaya satu item dihitung lulus.
	PassScore = 70
	// Coins = hadiah menyelesaikan drill. Hanya sekali per hari, walau user
	// menyelesaikan drill beberapa level, supaya tidak bisa di-farming.
	Coins = 10
)

// Status = kemajuan satu drill berdasarkan skor terbaik hari ini.
type Status struct {
	Done  int // jumlah item yang lulus
	Total int
}

func (s Status) Complete() bool { return s.Total > 0 && s.Done == s.Total }

// Progress menghitung berapa item drill yang sudah lulus.
// best = skor terbaik hari ini per material ID (materi yang belum
// dikerjakan tidak ada di map).
func Progress(ids []int64, best map[int64]float64) Status {
	s := Status{Total: len(ids)}
	for _, id := range ids {
		// Membaca key yang tidak ada dari map menghasilkan nilai nol (0),
		// jadi tidak perlu cek "ok" di sini.
		if best[id] >= PassScore {
			s.Done++
		}
	}
	return s
}

// RewardFor = coin untuk drill yang baru selesai. alreadyCompleted = jumlah
// drill (level lain) yang sudah diselesaikan user hari ini.
func RewardFor(alreadyCompleted int) int {
	if alreadyCompleted > 0 {
		return 0
	}
	return Coins
}
