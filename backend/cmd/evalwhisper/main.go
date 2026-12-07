// Command evalwhisper mengukur akurasi Whisper pada rekaman uji.
//
// Setiap rekaman di folder -dir (01.webm … 10.webm) ditranskripsi dua kali,
// tanpa dan dengan pembersihan audio, lalu dibandingkan dengan kalimat target.
//
// Cara pakai (dari folder backend):
//
//	go run ./cmd/evalwhisper
//	go run ./cmd/evalwhisper -dir testdata/eval -whisper http://localhost:8081
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

type sentence struct {
	id   string
	text string
}

// HARUS sama dengan frontend/src/features/practice/evalSentences.ts.
var sentences = []sentence{
	{"01", "毎朝コーヒーを飲みます。"},
	{"02", "切手を三枚買いました。"},
	{"03", "学校まで自転車で行きます。"},
	{"04", "昨日は雨でしたから、家にいました。"},
	{"05", "この靴はちょっと大きいです。"},
	{"06", "東京駅で友達に会いました。"},
	{"07", "机の上に本が二冊あります。"},
	{"08", "すみません、トイレはどこですか。"},
	{"09", "来週、病院へ行かなければなりません。"},
	{"10", "冷たい水を一杯ください。"},
}

// converter adalah tipe fungsi. ConvertToWAV dan ConvertToWAVRaw punya
// signature yang sama, jadi keduanya bisa dimasukkan ke variabel bertipe ini.
type converter func(ctx context.Context, in, out string) error

func main() {
	// Package flag: parsing argumen command line. flag.String mengembalikan
	// *string (pointer), nilainya baru terisi setelah flag.Parse().
	dir := flag.String("dir", "testdata/eval", "folder berisi rekaman 01.* … 10.*")
	whisperURL := flag.String("whisper", "http://localhost:8081", "URL whisper.cpp server")
	flag.Parse()

	client := speech.NewWhisperClient(*whisperURL)

	tmp, err := os.MkdirTemp("", "evalwhisper-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(tmp)

	modes := []struct {
		name    string
		convert converter
	}{
		{"tanpa filter", speech.ConvertToWAVRaw},
		{"dengan filter", speech.ConvertToWAV},
	}

	correct := make(map[string]int) // jumlah yang cocok per mode
	found := 0

	for _, s := range sentences {
		in, ok := findRecording(*dir, s.id)
		if !ok {
			fmt.Printf("%s  (rekaman tidak ada, dilewati)\n\n", s.id)
			continue
		}
		found++

		fmt.Printf("%s  target        : %s\n", s.id, s.text)
		for _, m := range modes {
			text, dur, err := run(client, m.convert, in, filepath.Join(tmp, s.id+".wav"))
			if err != nil {
				fmt.Printf("    %-14s: ERROR %v\n", m.name, err)
				continue
			}
			mark := "✗"
			if normalize(text) == normalize(s.text) {
				mark = "✓"
				correct[m.name]++
			}
			fmt.Printf("    %-14s: %s %s  (%.1f dtk)\n", m.name, mark, text, dur.Seconds())
		}
		fmt.Println()
	}

	if found == 0 {
		log.Fatalf("tidak ada rekaman di %s (nama file: 01.webm … 10.webm)", *dir)
	}

	fmt.Println("Ringkasan (cocok persis dengan target):")
	for _, m := range modes {
		fmt.Printf("  %-14s: %d / %d\n", m.name, correct[m.name], found)
	}
	fmt.Println("\n✗ belum tentu salah ucap: Whisper bisa menulis kanji/kana berbeda")
	fmt.Println("untuk bunyi yang sama (mis. 一杯 vs いっぱい). Cek manual dulu;")
	fmt.Println("perbandingan per bunyi (kana) dibuat di fase 2.")
}

// run mengonversi lalu mentranskripsi satu rekaman, dan mengukur waktunya.
func run(client *speech.WhisperClient, convert converter, in, wav string) (string, time.Duration, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	start := time.Now()
	if err := convert(ctx, in, wav); err != nil {
		return "", 0, err
	}
	t, err := client.Transcribe(ctx, wav)
	if err != nil {
		return "", 0, err
	}
	return t.Text, time.Since(start), nil
}

// findRecording mencari file <id>.* (webm, mp4, ogg, wav, …) di dir.
func findRecording(dir, id string) (string, bool) {
	matches, _ := filepath.Glob(filepath.Join(dir, id+".*"))
	if len(matches) == 0 {
		return "", false
	}
	return matches[0], true
}

// normalize menghapus tanda baca dan spasi supaya perbandingan hanya
// melihat isi kalimat.
func normalize(s string) string {
	// strings.NewReplacer menerima pasangan (lama, baru).
	r := strings.NewReplacer("。", "", "、", "", "！", "", "？", "", "!", "", "?", "", " ", "", "　", "", ",", "", ".", "")
	return r.Replace(strings.TrimSpace(s))
}
