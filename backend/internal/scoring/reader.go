package scoring

import (
	"fmt"
	"strings"

	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"
)

// Reader mengubah teks Jepang (kanji/kana campur) menjadi mora,
// memakai kagome + kamus IPA.
//
// Tokenizer aman dipakai bersamaan dari banyak goroutine, jadi cukup
// satu Reader untuk seluruh server (buat sekali di main).
type Reader struct {
	t *tokenizer.Tokenizer
}

func NewReader() (*Reader, error) {
	t, err := tokenizer.New(ipa.Dict(), tokenizer.OmitBosEos())
	if err != nil {
		return nil, fmt.Errorf("buat tokenizer kagome: %w", err)
	}
	return &Reader{t: t}, nil
}

// Morae memecah teks menjadi mora yang sudah dinormalisasi.
// Per token kagome:
//   - Key  dari *pronunciation* (発音): bunyi yang diucapkan, partikel は → ワ,
//     東京 → トーキョー.
//   - Text dari *reading* (読み): ejaan kana, は tetap は, 東京 → とうきょう.
//     Hiragana, kecuali token aslinya ditulis katakana (コーヒー).
//
// Kata yang tidak dikenal kamus memakai bentuk aslinya: kana tetap
// terbaca, kanji asing dibuang.
func (r *Reader) Morae(text string) []Mora {
	var ms []Mora
	text = writingVariants.Replace(ReplaceDigits(text))
	for _, tok := range r.t.Tokenize(text) {
		pron, ok := tok.Pronunciation()
		if !ok || pron == "*" {
			// Tidak dikenal: pakai tulisan aslinya, script dipertahankan.
			ms = append(ms, kanaMorae(tok.Surface)...)
			continue
		}
		reading, ok := tok.Reading()
		if !ok || reading == "*" {
			reading = pron
		}
		ms = append(ms, tokenMorae(tok.Surface, pron, reading)...)
	}
	return normalizeLong(ms)
}

// writingVariants menyamakan penulisan yang punya lebih dari satu bacaan
// dan sering dipilih Whisper, ke bentuk yang lebih umum diucapkan.
// Contoh: Whisper menulis いい sebagai 良い, yang dibaca kagome ヨイ.
// Diterapkan ke target dan transkrip, jadi materi sebaiknya menulis
// いい langsung. Tambah entri di sini kalau ketemu kasus baru.
var writingVariants = strings.NewReplacer(
	"良い", "いい",
)

// Evaluate adalah pintu masuk utama: teks target dan transkrip Whisper
// (boleh kanji) → skor lengkap.
func (r *Reader) Evaluate(target, transcript string, segs []Segment) (Result, error) {
	return ScoreMorae(r.Morae(target), r.Morae(transcript), segs)
}

// Kana mengembalikan bacaan teks dalam kana (bentuk tampilan, tanpa
// tanda baca). Dipakai seeder untuk mengisi kolom materials.kana.
func (r *Reader) Kana(text string) string {
	return joinText(r.Morae(text))
}
