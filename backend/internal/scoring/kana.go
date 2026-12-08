// Package scoring mengubah teks ke kana, memecahnya per mora, lalu
// membandingkan ucapan user dengan kalimat target.
package scoring

import "strings"

// Mora punya dua bentuk:
//   - Key  dipakai untuk membandingkan: katakana yang sudah dinormalisasi
//     (ヲ→オ, vokal panjang → ー, partikel は → ワ).
//   - Text dipakai untuk ditampilkan: hiragana untuk kata biasa, katakana
//     untuk kata yang aslinya ditulis katakana (コーヒー), sesuai ejaan
//     (は tetap は, とうきょう bukan とーきょー).
//
// Normalisasi selalu mengganti 1 mora dengan 1 mora, jadi Key dan Text
// tetap sejajar per indeks.
type Mora struct {
	Key  string
	Text string
}

// Normalize mengembalikan bentuk pembanding (gabungan Key) dari teks kana.
// Dipakai di test dan untuk debugging.
func Normalize(s string) string {
	var b strings.Builder
	for _, m := range normalizeLong(kanaMorae(s)) {
		b.WriteString(m.Key)
	}
	return b.String()
}

// kanaMorae memecah teks kana mentah menjadi mora. Text mempertahankan
// script aslinya (hiragana tetap hiragana), Key berupa katakana.
func kanaMorae(s string) []Mora {
	display := cleanKana(s)
	keys := SplitMora(toKey(display))
	texts := SplitMora(display)
	// toKey memetakan rune 1:1, jadi panjang keys == texts.
	ms := make([]Mora, len(keys))
	for i := range keys {
		ms[i] = Mora{Key: keys[i], Text: texts[i]}
	}
	return ms
}

// tokenMorae membuat mora untuk satu token kagome.
// pron = 発音 (bunyi, untuk Key), reading = 読み (ejaan, untuk Text).
func tokenMorae(surface, pron, reading string) []Mora {
	keys := SplitMora(toKey(cleanKana(pron)))
	texts := SplitMora(cleanKana(reading))
	if len(texts) != len(keys) {
		// Jaga-jaga kalau reading dan pronunciation beda jumlah mora.
		texts = SplitMora(cleanKana(pron))
	}
	kata := isKatakanaWord(surface)

	ms := make([]Mora, len(keys))
	for i := range keys {
		t := texts[i]
		if !kata {
			t = toHiragana(t)
		}
		ms[i] = Mora{Key: keys[i], Text: t}
	}
	return ms
}

// normalizeLong menyamakan vokal panjang di Key menjadi vokal eksplisit:
// トーキョー dan トウキョウ sama-sama jadi トオキョオ, センセー dan
// センセイ jadi センセエ. Aturan: ー → vokal sebelumnya, ou → oo, ei → ee.
//
// Sengaja tidak memakai ー sebagai bentuk baku: kalau begitu いい jadi イー
// dan "i" kedua tidak bisa dicocokkan dengan イ biasa di kalimat lain.
// Diterapkan ke target DAN transkrip; Text tidak diubah.
func normalizeLong(ms []Mora) []Mora {
	out := make([]Mora, 0, len(ms))
	var prev rune // vokal mora sebelumnya (0 = tidak ada / ン / ッ)
	for _, m := range ms {
		r := []rune(m.Key)
		switch {
		case m.Key == "ー":
			if prev == 0 {
				continue // ー di awal atau setelah ン/ッ tidak punya arti
			}
			m.Key = string(vowelKana[prev])
		case len(r) == 1 && r[0] == 'ウ' && prev == 'o':
			m.Key = "オ"
		case len(r) == 1 && r[0] == 'イ' && prev == 'e':
			m.Key = "エ"
		default:
			prev = vowelOf(r[len(r)-1])
		}
		out = append(out, m)
	}
	return out
}

var vowelKana = map[rune]rune{'a': 'ア', 'i': 'イ', 'u': 'ウ', 'e': 'エ', 'o': 'オ'}

// cleanKana membuang semua yang bukan kana (tanda baca, spasi, kanji
// sisa) dan menyatukan varian tanda panjang (ｰ, 〜, ～) menjadi ー.
// Script asli (hiragana/katakana) dipertahankan.
func cleanKana(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch k := toKatakana(r); {
		case k == 'ー':
			b.WriteRune('ー')
		case isKatakana(k):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// toKey: hiragana → katakana, lalu ヲ→オ, ヂ→ジ, dst. Satu rune ke satu rune.
func toKey(s string) string {
	var b strings.Builder
	for _, r := range s {
		r = toKatakana(r)
		if mapped, ok := kanaReplace[r]; ok {
			r = mapped
		}
		b.WriteRune(r)
	}
	return b.String()
}

var kanaReplace = map[rune]rune{
	'ヲ': 'オ', 'ヂ': 'ジ', 'ヅ': 'ズ', 'ヵ': 'カ', 'ヶ': 'ケ', 'ヮ': 'ワ',
}

// toKatakana menggeser hiragana (U+3041–U+3096) ke katakana (+0x60)
// dan menyatukan varian tanda panjang.
func toKatakana(r rune) rune {
	switch {
	case r >= 'ぁ' && r <= 'ゖ':
		return r + 0x60
	case r == 'ｰ' || r == '〜' || r == '～':
		return 'ー'
	}
	return r
}

// toHiragana kebalikan toKatakana; ー dan rune lain dibiarkan.
func toHiragana(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'ァ' && r <= 'ヶ' {
			r -= 0x60
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isKatakana(r rune) bool {
	return r >= 'ァ' && r <= 'ヺ'
}

// isKatakanaWord: apakah token aslinya ditulis katakana (コーヒー, トイレ).
func isKatakanaWord(surface string) bool {
	if surface == "" {
		return false
	}
	for _, r := range surface {
		if !isKatakana(r) && r != 'ー' && r != '・' {
			return false
		}
	}
	return true
}

// vowelOf mengembalikan vokal (a/i/u/e/o) dari kana r.
// ン dan ッ tidak bervokal → 0, supaya ンウ tidak dianggap pemanjangan.
func vowelOf(r rune) rune {
	return vowelTable[r] // key tidak ada → zero value 0
}

// vowelTable dibangun sekali saat package di-load.
// init() adalah fungsi khusus Go yang otomatis jalan sebelum main().
var vowelTable = map[rune]rune{}

func init() {
	rows := map[rune]string{
		'a': "アカガサザタダナハバパマヤラワァャヮ",
		'i': "イキギシジチヂニヒビピミリィ",
		'u': "ウクグスズツヅヌフブプムユルゥュヴ",
		'e': "エケゲセゼテデネヘベペメレェ",
		'o': "オコゴソゾトドノホボポモヨロヲォョ",
	}
	for v, kana := range rows {
		for _, r := range kana {
			vowelTable[r] = v
		}
	}
}

// isSmallKana: kana kecil yang menempel ke kana sebelumnya (キャ, ふぁ).
// ッ/っ dan ン/ん TIDAK termasuk: keduanya mora tersendiri.
func isSmallKana(r rune) bool {
	switch toKatakana(r) {
	case 'ァ', 'ィ', 'ゥ', 'ェ', 'ォ', 'ャ', 'ュ', 'ョ', 'ヮ':
		return true
	}
	return false
}

// SplitMora memecah kana (hiragana atau katakana) menjadi mora.
// Contoh: "キャット" → ["キャ", "ッ", "ト"].
func SplitMora(kana string) []string {
	morae := []string{}
	for _, r := range kana {
		if isSmallKana(r) && len(morae) > 0 {
			morae[len(morae)-1] += string(r)
			continue
		}
		morae = append(morae, string(r))
	}
	return morae
}
