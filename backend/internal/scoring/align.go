package scoring

// Status hasil perbandingan satu mora target.
type Status string

const (
	StatusOK      Status = "ok"      // diucapkan benar
	StatusWrong   Status = "wrong"   // diganti mora lain (substitusi)
	StatusMissing Status = "missing" // tidak diucapkan (delesi)
)

// MoraResult adalah hasil per mora target, untuk di-highlight di UI.
type MoraResult struct {
	Mora   string `json:"mora"`
	Status Status `json:"status"`
	Heard  string `json:"heard,omitempty"` // mora yang terdengar kalau Status = wrong
}

// Alignment adalah hasil Levenshtein antara mora target dan mora ucapan.
type Alignment struct {
	Morae    []MoraResult // satu entri per mora target, urutan sama
	Extra    int          // mora tambahan yang tidak ada di target (insersi)
	Distance int          // edit distance = substitusi + delesi + insersi
}

// Align menghitung edit distance Levenshtein di level mora, lalu
// menelusuri balik tabel DP untuk tahu mora mana yang benar/salah/hilang.
// Perbandingan memakai Key; hasil untuk UI memakai Text.
func Align(target, heard []Mora) Alignment {
	n, m := len(target), len(heard)

	// dp[i][j] = jarak antara target[:i] dan heard[:j].
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
		dp[i][0] = i
	}
	for j := 0; j <= m; j++ {
		dp[0][j] = j
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			cost := 1
			if target[i-1].Key == heard[j-1].Key {
				cost = 0
			}
			dp[i][j] = min(
				dp[i-1][j-1]+cost, // match / substitusi
				dp[i-1][j]+1,      // delesi (mora target terlewat)
				dp[i][j-1]+1,      // insersi (mora tambahan)
			)
		}
	}

	// Telusuri balik dari pojok kanan bawah. Hasil terkumpul terbalik,
	// jadi ditulis dari belakang ke slice yang panjangnya sudah pasti n.
	res := Alignment{Morae: make([]MoraResult, n), Distance: dp[n][m]}
	i, j := n, m
	for i > 0 || j > 0 {
		switch {
		case i > 0 && j > 0 && target[i-1].Key == heard[j-1].Key && dp[i][j] == dp[i-1][j-1]:
			res.Morae[i-1] = MoraResult{Mora: target[i-1].Text, Status: StatusOK}
			i, j = i-1, j-1
		case i > 0 && j > 0 && dp[i][j] == dp[i-1][j-1]+1:
			res.Morae[i-1] = MoraResult{Mora: target[i-1].Text, Status: StatusWrong, Heard: heard[j-1].Text}
			i, j = i-1, j-1
		case i > 0 && dp[i][j] == dp[i-1][j]+1:
			res.Morae[i-1] = MoraResult{Mora: target[i-1].Text, Status: StatusMissing}
			i--
		default: // insersi
			res.Extra++
			j--
		}
	}
	return res
}
