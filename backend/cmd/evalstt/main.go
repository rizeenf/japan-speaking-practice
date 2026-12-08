// Command evalstt membandingkan engine speech-to-text pada rekaman uji.
//
// Setiap rekaman di -dir dijalankan ke semua engine × (tanpa / dengan
// filter audio), lalu dinilai dengan scoring engine yang sama seperti
// endpoint /api/practice/score.
//
// Cara pakai (dari folder backend, container whisper & reazon jalan):
//
//	go run ./cmd/evalstt
//	go run ./cmd/evalstt -engines reazon -v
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

	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

// evalCase adalah satu rekaman uji.
type evalCase struct {
	file   string // nama file tanpa ekstensi, mis. "01" atau "w01"
	target string // kalimat yang seharusnya dibaca
	wrong  bool   // true = sengaja diucapkan salah (set kejujuran)
	note   string // jenis kesalahan yang disengaja
}

// Set benar: HARUS sama dengan frontend/src/features/practice/evalSentences.ts.
var cases = []evalCase{
	{file: "01", target: "毎朝コーヒーを飲みます。"},
	{file: "02", target: "切手を三枚買いました。"},
	{file: "03", target: "学校まで自転車で行きます。"},
	{file: "04", target: "昨日は雨でしたから、家にいました。"},
	{file: "05", target: "この靴はちょっと大きいです。"},
	{file: "06", target: "東京駅で友達に会いました。"},
	{file: "07", target: "机の上に本が二冊あります。"},
	{file: "08", target: "すみません、トイレはどこですか。"},
	{file: "09", target: "来週、病院へ行かなければなりません。"},
	{file: "10", target: "冷たい水を一杯ください。"},
	// Set sengaja salah: target tetap kalimat benar, tapi diucapkan salah
	// sesuai note. Instruksi yang sama tampil di TranscribePage.
	{file: "w01", target: "机の上に本が二冊あります。", wrong: true, note: "つ→す: すくえ"},
	{file: "w02", target: "東京駅で友達に会いました。", wrong: true, note: "vokal panjang dipendekkan: ときょえき"},
	{file: "w03", target: "切手を三枚買いました。", wrong: true, note: "っ dihilangkan: きて"},
	{file: "w04", target: "学校まで自転車で行きます。", wrong: true, note: "ん dihilangkan: じてしゃ"},
	{file: "w05", target: "昨日は雨でしたから、家にいました。", wrong: true, note: "kata dilewati: tanpa 家に"},
	{file: "w06", target: "東京駅で友達に会いました。", wrong: true, note: "partikel salah: 友達を会いました"},
	{file: "w07", target: "すみません、トイレはどこですか。", wrong: true, note: "jeda panjang (~3 dtk) setelah トイレは"},
	{file: "w08", target: "毎朝コーヒーを飲みます。", wrong: true, note: "sangat lambat (~1 mora/dtk)"},
	{file: "w09", target: "この靴はちょっと大きいです。", wrong: true, note: "vokal panjang dipendekkan: おきい"},
	{file: "w10", target: "冷たい水を一杯ください。", wrong: true, note: "っ dihilangkan: いぱい"},
}

// converter adalah tipe fungsi. ConvertToWAV dan ConvertToWAVRaw punya
// signature yang sama, jadi keduanya bisa dimasukkan ke variabel bertipe ini.
type converter func(ctx context.Context, in, out string) error

// config = satu kombinasi engine × filter yang diuji.
type config struct {
	name    string
	stt     speech.Transcriber
	convert converter
}

// stats mengumpulkan ringkasan per config.
type stats struct {
	okCount, okTotal       int // set benar: skor ≥ 90 / jumlah
	wrongCount, wrongTotal int // set salah: skor < 85 / jumlah
	sumScore               float64
	sumLatency             time.Duration
	runs, errors           int
}

func main() {
	dir := flag.String("dir", "testdata/eval", "folder berisi rekaman")
	whisperURL := flag.String("whisper", "http://localhost:8081", "URL whisper.cpp server")
	reazonURL := flag.String("reazon", "http://localhost:8082", "URL server reazon")
	engines := flag.String("engines", "whisper,reazon", "engine yang diuji, dipisah koma")
	verbose := flag.Bool("v", false, "tampilkan daftar mora salah per kalimat")
	flag.Parse()

	reader, err := scoring.NewReader()
	if err != nil {
		log.Fatal(err)
	}

	var configs []config
	for _, e := range strings.Split(*engines, ",") {
		var stt speech.Transcriber
		switch strings.TrimSpace(e) {
		case "whisper":
			stt = speech.NewWhisperClient(*whisperURL)
		case "reazon":
			stt = speech.NewReazonClient(*reazonURL)
		default:
			log.Fatalf("engine tidak dikenal: %q", e)
		}
		configs = append(configs,
			config{e + " raw", stt, speech.ConvertToWAVRaw},
			config{e + " filter", stt, speech.ConvertToWAV},
		)
	}

	tmp, err := os.MkdirTemp("", "evalstt-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(tmp)

	all := make([]stats, len(configs))
	found := 0
	for _, c := range cases {
		in, ok := findRecording(*dir, c.file)
		if !ok {
			continue
		}
		found++

		label := c.file
		if c.wrong {
			label += " [SALAH: " + c.note + "]"
		}
		fmt.Printf("%s  %s\n", label, c.target)

		for i, cfg := range configs {
			res, transcript, lat, err := run(reader, cfg, c.target, in, filepath.Join(tmp, c.file+".wav"))
			st := &all[i]
			if err != nil {
				st.errors++
				fmt.Printf("    %-15s ERROR %v\n", cfg.name, err)
				continue
			}
			st.runs++
			st.sumScore += res.Total
			st.sumLatency += lat
			mark := ""
			if c.wrong {
				st.wrongTotal++
				if res.Total < 85 {
					st.wrongCount++
					mark = "✓ turun"
				} else {
					mark = "✗ lolos"
				}
			} else {
				st.okTotal++
				if res.Total >= 90 {
					st.okCount++
					mark = "✓"
				} else {
					mark = "✗"
				}
			}
			fmt.Printf("    %-15s %5.1f %-7s %5.2fs  %s\n", cfg.name, res.Total, mark, lat.Seconds(), transcript)
			if *verbose {
				if m := mistakes(res); m != "" {
					fmt.Printf("    %-15s       mora: %s\n", "", m)
				}
			}
		}
		fmt.Println()
	}

	if found == 0 {
		log.Fatalf("tidak ada rekaman di %s (nama file: 01.webm … 10.webm)", *dir)
	}

	fmt.Println("Ringkasan")
	fmt.Printf("  %-15s %-12s %-12s %-9s %-9s %s\n", "config", "benar ≥90", "salah <85", "rata skor", "rata lat", "error")
	for i, cfg := range configs {
		st := all[i]
		avgScore, avgLat := 0.0, 0.0
		if st.runs > 0 {
			avgScore = st.sumScore / float64(st.runs)
			avgLat = st.sumLatency.Seconds() / float64(st.runs)
		}
		fmt.Printf("  %-15s %-12s %-12s %-9.1f %-9s %d\n", cfg.name,
			ratio(st.okCount, st.okTotal), ratio(st.wrongCount, st.wrongTotal),
			avgScore, fmt.Sprintf("%.2fs", avgLat), st.errors)
	}
	fmt.Println("\nLatensi = konversi ffmpeg + transkripsi (tanpa scoring).")
}

// run mengonversi, mentranskripsi, lalu menilai satu rekaman.
func run(reader *scoring.Reader, cfg config, target, in, wav string) (scoring.Result, string, time.Duration, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	start := time.Now()
	if err := cfg.convert(ctx, in, wav); err != nil {
		return scoring.Result{}, "", 0, err
	}
	t, err := cfg.stt.Transcribe(ctx, wav)
	if err != nil {
		return scoring.Result{}, "", 0, err
	}
	lat := time.Since(start)

	spans := t.Spans()
	segs := make([]scoring.Segment, len(spans))
	for i, s := range spans {
		segs[i] = scoring.Segment{Start: s.Start, End: s.End}
	}
	res, err := reader.Evaluate(target, t.Text, segs)
	return res, t.Text, lat, err
}

// mistakes meringkas mora yang salah: "む→い さ(hilang) +2".
func mistakes(r scoring.Result) string {
	var parts []string
	for _, m := range r.Morae {
		switch m.Status {
		case scoring.StatusWrong:
			parts = append(parts, m.Mora+"→"+m.Heard)
		case scoring.StatusMissing:
			parts = append(parts, m.Mora+"(hilang)")
		}
	}
	if r.Extra > 0 {
		parts = append(parts, fmt.Sprintf("+%d", r.Extra))
	}
	return strings.Join(parts, " ")
}

func ratio(a, b int) string {
	if b == 0 {
		return "-"
	}
	return fmt.Sprintf("%d/%d", a, b)
}

// findRecording mencari file <name>.* (webm, mp4, ogg, wav, …) di dir.
func findRecording(dir, name string) (string, bool) {
	matches, _ := filepath.Glob(filepath.Join(dir, name+".*"))
	if len(matches) == 0 {
		return "", false
	}
	return matches[0], true
}
