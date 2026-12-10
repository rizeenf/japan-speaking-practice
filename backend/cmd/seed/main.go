// Command seed memasukkan materi latihan dari file JSON ke database.
//
// Untuk tiap materi: teks polos & kana diisi otomatis, lalu audio contoh
// dibuat lewat VOICEVOX (kalau belum ada). Aman dijalankan berulang:
// materi dicocokkan berdasarkan (kind, teks polos).
//
//	go run ./cmd/seed                         # pakai db/seed/materials.json
//	go run ./cmd/seed -file materi-baru.json
//	go run ./cmd/seed -no-audio               # tanpa VOICEVOX
//	go run ./cmd/seed -force-audio            # buat ulang semua audio
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/config"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/material"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/postgres"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

// item = satu entri di file JSON. Tag `json:"..."` memberi tahu
// encoding/json nama key yang dipetakan ke field ini.
type item struct {
	Level   int16    `json:"level"`
	Kind    string   `json:"kind"`
	Ruby    string   `json:"ruby"` // teks dengan furigana 漢字{かな}
	Meaning string   `json:"meaning"`
	Tags    []string `json:"tags"`
}

func main() {
	file := flag.String("file", "db/seed/materials.json", "file JSON materi")
	noAudio := flag.Bool("no-audio", false, "jangan buat audio VOICEVOX")
	forceAudio := flag.Bool("force-audio", false, "buat ulang audio walau sudah ada")
	flag.Parse()

	cfg := config.Load()

	items, err := readItems(*file)
	if err != nil {
		log.Fatal(err)
	}

	reader, err := scoring.NewReader()
	if err != nil {
		log.Fatal(err)
	}
	if err := postgres.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("%v (sudah `docker compose up -d postgres`?)", err)
	}
	defer pool.Close()
	q := db.New(pool)

	var tts *speech.VoicevoxClient
	if !*noAudio {
		tts = speech.NewVoicevoxClient(cfg.VoicevoxURL, cfg.VoicevoxSpeaker)
		if err := os.MkdirAll(cfg.AudioDir, 0o755); err != nil {
			log.Fatal(err)
		}
	}

	var failed int
	for i, it := range items {
		if err := seedOne(ctx, q, reader, tts, cfg.AudioDir, it, *forceAudio); err != nil {
			// Satu materi gagal tidak menghentikan yang lain.
			log.Printf("[%d] %s: %v", i+1, it.Ruby, err)
			failed++
		}
	}
	log.Printf("selesai: %d materi, %d gagal", len(items), failed)
	if failed > 0 {
		os.Exit(1)
	}
}

func readItems(path string) ([]item, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var items []item
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return items, nil
}

func seedOne(ctx context.Context, q *db.Queries, reader *scoring.Reader, tts *speech.VoicevoxClient,
	audioDir string, it item, forceAudio bool) error {
	if err := validate(it); err != nil {
		return err
	}
	text := material.StripRuby(it.Ruby)
	// Kana diambil dari bacaan yang ditulis di furigana (lebih pasti
	// daripada tebakan kagome untuk kanji), lalu dirapikan oleh Reader.
	kana := reader.Kana(material.ReadingFromRuby(it.Ruby))
	if kana == "" {
		return fmt.Errorf("tidak ada kana yang terbaca")
	}
	if it.Tags == nil {
		it.Tags = []string{} // kolom tags NOT NULL
	}
	// Target skor dan audio VOICEVOX dibuat dari teks kanji, bukan dari
	// furigana. Kalau kagome membaca teks berbeda dari furigana penulis,
	// skor/audio bisa tidak cocok dengan yang ditampilkan → beri peringatan.
	if got := reader.Kana(text); got != kana {
		log.Printf("PERINGATAN %s: kagome membaca %s, furigana %s", text, got, kana)
	}

	m, err := q.UpsertMaterial(ctx, db.UpsertMaterialParams{
		JlptLevel: it.Level,
		Kind:      it.Kind,
		Text:      text,
		Ruby:      it.Ruby,
		Kana:      kana,
		MeaningID: it.Meaning,
		Tags:      it.Tags,
	})
	if err != nil {
		return fmt.Errorf("simpan: %w", err)
	}

	status := "tanpa audio"
	if tts != nil {
		status, err = ensureAudio(ctx, q, tts, audioDir, m, forceAudio)
		if err != nil {
			return err
		}
	}
	log.Printf("#%d N%d %-12s %s (%s) [%s]", m.ID, m.JlptLevel, m.Kind, m.Text, m.Kana, status)
	return nil
}

func validate(it item) error {
	if it.Level < 1 || it.Level > 5 {
		return fmt.Errorf("level harus 1–5, dapat %d", it.Level)
	}
	switch it.Kind {
	case "sentence", "word", "minimal_pair":
	default:
		return fmt.Errorf("kind tidak dikenal: %q", it.Kind)
	}
	if it.Ruby == "" {
		return fmt.Errorf("ruby kosong")
	}
	return nil
}

// ensureAudio membuat file WAV kalau belum ada (atau dipaksa).
// audio_path di DB relatif terhadap AUDIO_DIR, misal "12.wav".
func ensureAudio(ctx context.Context, q *db.Queries, tts *speech.VoicevoxClient,
	audioDir string, m db.Material, force bool) (string, error) {
	name := fmt.Sprintf("%d.wav", m.ID)
	path := filepath.Join(audioDir, name)

	if !force && m.AudioPath.Valid {
		if _, err := os.Stat(filepath.Join(audioDir, m.AudioPath.String)); err == nil {
			return "audio sudah ada", nil
		}
	}

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	wav, err := tts.Synthesize(ctx, m.Text)
	if err != nil {
		return "", fmt.Errorf("%w (VOICEVOX jalan? `docker compose up -d voicevox`, atau pakai -no-audio)", err)
	}
	if err := os.WriteFile(path, wav, 0o644); err != nil {
		return "", err
	}
	if err := q.SetMaterialAudio(ctx, db.SetMaterialAudioParams{ID: m.ID, AudioPath: pgtype.Text{String: name, Valid: true}}); err != nil {
		return "", fmt.Errorf("simpan audio_path: %w", err)
	}
	return "audio dibuat", nil
}
