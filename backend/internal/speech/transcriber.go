package speech

import "context"

// Transcriber adalah engine speech-to-text apa pun (whisper, reazon, ...).
//
// Interface di Go dipenuhi secara implisit: tipe apa saja yang punya
// method Transcribe dengan signature ini otomatis "adalah" Transcriber,
// tanpa kata kunci `implements`. Handler HTTP hanya bergantung pada
// interface ini, jadi engine bisa ditukar lewat env STT_ENGINE.
//
// Jangan kirim kalimat target sebagai prompt/hotword ke engine mana pun:
// itu membuat hasil bias ke jawaban benar.
type Transcriber interface {
	Transcribe(ctx context.Context, wavPath string) (Transcript, error)
}

// Transcript adalah hasil transkripsi yang dipakai di aplikasi.
type Transcript struct {
	Text     string    `json:"text"`
	Duration float64   `json:"duration"`           // detik
	Segments []Segment `json:"segments,omitempty"` // whisper: per kalimat/potongan
	Tokens   []Token   `json:"tokens,omitempty"`   // reazon: per token
}

// Segment adalah potongan transkrip dengan timestamp (detik).
// Tag `json:"..."` memberi tahu encoding/json nama field di JSON.
type Segment struct {
	Text  string  `json:"text"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// Token adalah satu token hasil engine (biasanya 1–2 kana) dengan
// waktu mulai/selesainya (detik). Dipakai untuk deteksi jeda di tengah
// kalimat. End = Start kalau engine tidak memberi durasi.
type Token struct {
	Text  string  `json:"text"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// Span adalah rentang waktu bicara (detik), untuk menghitung fluency.
type Span struct {
	Start float64
	End   float64
}

// Spans mengembalikan rentang waktu bicara. Kalau engine memberi
// timestamp per token (reazon), tiap token jadi satu rentang, sehingga
// jeda di tengah kalimat ikut terdeteksi. Kalau engine tidak memberi
// durasi token, End = Start dan "jeda" sedikit lebih panjang dari aslinya
// (termasuk durasi token ~0,1–0,2 dtk), masih di bawah ambang 1 dtk.
// Kalau tidak ada token, pakai segmen whisper.
//
// (t Transcript) sebelum nama fungsi = receiver: Spans adalah method
// milik Transcript, dipanggil sebagai t.Spans().
func (t Transcript) Spans() []Span {
	if len(t.Tokens) > 0 {
		spans := make([]Span, len(t.Tokens))
		for i, tok := range t.Tokens {
			spans[i] = Span{Start: tok.Start, End: max(tok.End, tok.Start)}
		}
		return spans
	}
	spans := make([]Span, len(t.Segments))
	for i, s := range t.Segments {
		spans[i] = Span{Start: s.Start, End: s.End}
	}
	return spans
}
