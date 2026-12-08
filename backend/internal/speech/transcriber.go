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
