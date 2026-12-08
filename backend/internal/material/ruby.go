// Package material berisi logika materi latihan yang tidak bergantung
// pada HTTP atau database, misalnya format furigana.
package material

import "regexp"

// rubyPattern = format furigana ringkas 漢字{かな}. Bacaan berlaku untuk
// deretan kanji (termasuk 々) tepat sebelum kurung kurawal.
// Harus sama dengan PATTERN di frontend/src/components/parseFurigana.ts.
var rubyPattern = regexp.MustCompile(`([々\p{Han}]+)\{([^}]+)\}`)

// StripRuby membuang markup furigana: 毎朝{まいあさ} → 毎朝.
func StripRuby(s string) string {
	return rubyPattern.ReplaceAllString(s, "$1")
}

// ReadingFromRuby mengganti kanji bermarkup dengan bacaannya:
// 毎朝{まいあさ}コーヒー → まいあさコーヒー. Kanji tanpa markup tetap.
func ReadingFromRuby(s string) string {
	return rubyPattern.ReplaceAllString(s, "$2")
}
