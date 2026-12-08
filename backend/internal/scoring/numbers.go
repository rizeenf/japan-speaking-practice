package scoring

import "strings"

// ReplaceDigits mengganti deretan angka (ASCII atau lebar penuh) dengan
// angka kanji, misal "2冊" → "二冊", "150円" → "百五十円".
// Pembacaan akhirnya (ニサツ, ヒャクゴジュウエン) diserahkan ke kagome,
// karena bunyi angka sering berubah tergantung kata bantu bilangan.
//
// Angka ≥ 10^8 dibiarkan apa adanya (tidak realistis di materi latihan).
func ReplaceDigits(s string) string {
	var b strings.Builder
	var num []int // digit yang sedang dikumpulkan

	flush := func() {
		if len(num) == 0 {
			return
		}
		if len(num) > 8 {
			for _, d := range num {
				b.WriteRune(rune('0' + d))
			}
		} else {
			n := 0
			for _, d := range num {
				n = n*10 + d
			}
			b.WriteString(NumberToKanji(n))
		}
		num = num[:0]
	}

	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			num = append(num, int(r-'0'))
		case r >= '０' && r <= '９':
			num = append(num, int(r-'０'))
		default:
			flush()
			b.WriteRune(r)
		}
	}
	flush()
	return b.String()
}

var kanjiDigits = []string{"", "一", "二", "三", "四", "五", "六", "七", "八", "九"}

// NumberToKanji menulis 0 ≤ n < 10^8 dalam angka kanji.
// Angka 1 di depan 十/百/千 tidak ditulis (十, bukan 一十), tapi 一万 tetap.
func NumberToKanji(n int) string {
	if n == 0 {
		return "零"
	}
	man, rest := n/10000, n%10000
	var b strings.Builder
	if man > 0 {
		b.WriteString(under10000(man))
		b.WriteString("万")
	}
	b.WriteString(under10000(rest))
	return b.String()
}

func under10000(n int) string {
	units := []struct {
		value int
		name  string
	}{{1000, "千"}, {100, "百"}, {10, "十"}}

	var b strings.Builder
	for _, u := range units {
		d := n / u.value
		n %= u.value
		if d == 0 {
			continue
		}
		if d > 1 {
			b.WriteString(kanjiDigits[d])
		}
		b.WriteString(u.name)
	}
	b.WriteString(kanjiDigits[n])
	return b.String()
}
