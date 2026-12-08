# CLAUDE.md — Japanese Speaking Practice App

Web app latihan berbicara bahasa Jepang: user membaca/menirukan kalimat, sistem mendeteksi ucapannya dan memberi skor. 100% gratis dan lokal, tanpa layanan berbayar (tanpa Azure, tanpa API LLM).

## Tentang developer
- Pemilik project: Rizki. Kuat di React/TypeScript/PostgreSQL, **sedang belajar Go** lewat project ini.
- Saat menulis kode Go: pakai Go yang idiomatik dan sederhana, hindari abstraksi berlebihan. Jelaskan singkat konsep Go yang baru muncul (goroutine, interface, context, error wrapping, cgo, dll).
- Kalau Rizki menulis kode sendiri lalu minta review: fokus ke bug, gaya idiomatik Go, dan alasan di baliknya. Jangan langsung menulis ulang semuanya.
- Tanya dulu sebelum menambah dependency baru.
- Dev di Windows dengan Git Bash.

## Stack
| Lapisan | Pilihan |
|---|---|
| Frontend | React 19 + Vite + TypeScript. React Router & TanStack Query dipasang di fase 3 (sekarang belum) |
| Backend | Go + Gin v1.12. Module `github.com/rizeenf/japan-speaking-practice/backend`. `go.mod` = `go 1.26.0` (auto toolchain; Go lokal 1.23.3) |
| Database | PostgreSQL, driver `pgx`, query via `sqlc`, migrasi via `golang-migrate` (fase 3) |
| Auth | JWT (access token pendek + refresh token di httpOnly cookie), password `bcrypt` (fase 3) |
| Speech-to-text | **ReazonSpeech k2 v2 (sherpa-onnx, container :8082), filter ON** — diputuskan fase 2.5. whisper.cpp tetap ada di balik `STT_ENGINE=whisper` sebagai pembanding (lihat *Speech-to-text*) |
| Konversi audio | `ffmpeg` dari Go (`os/exec`): webm/opus → WAV 16 kHz mono, filter pembersih opsional |
| Teks → kana | `github.com/ikawaha/kagome/v2` v2.11.1 + kamus IPA, pakai field *pronunciation* |
| TTS (shadowing) | VOICEVOX Engine (container). Audio digenerate saat materi di-insert, disimpan sebagai file. Fallback: `speechSynthesis` browser |
| Infra lokal | `docker-compose.yml`: postgres :5432, whisper :8081, reazon :8082, voicevox :50021. API :8080, Vite :5173 |

## Struktur folder
```
/
├── CLAUDE.md
├── README.md
├── docker-compose.yml
├── .env.example
├── models/                      # ggml-small.bin, reazonspeech-k2-v2/ (diunduh manual, TIDAK di-commit)
├── services/reazon/             # wrapper Go ReazonSpeech (module terpisah, cgo, hanya build di Docker)
├── backend/
│   ├── cmd/api/main.go          # entry point Gin
│   ├── cmd/evalstt/             # evaluasi ASR: semua engine × filter on/off
│   ├── cmd/seed/main.go         # CLI import materi (fase 4)
│   ├── internal/
│   │   ├── config/              # baca env
│   │   ├── http/                # router, handler, middleware (CORS manual ke FRONTEND_URL)
│   │   ├── speech/              # ffmpeg, Transcriber + implementasinya, client voicevox
│   │   ├── scoring/             # Normalize, SplitMora, Align, Score, Reader (kagome)
│   │   ├── auth/ material/ practice/ progress/ drill/ placement/   # fase 3+
│   │   └── db/                  # hasil generate sqlc (jangan diedit manual)
│   ├── testdata/eval/           # rekaman uji (di-gitignore)
│   ├── db/migrations/  db/queries/  sqlc.yaml   # fase 3
└── frontend/src/
    ├── api/                     # client.ts (VITE_API_URL), practice.ts
    ├── components/              # Recorder, ScoreCard, Furigana
    ├── hooks/                   # useRecorder (MediaRecorder, auto-stop 30 dtk), useLocalStorage
    └── features/practice/       # TranscribePage, evalSentences.ts
```

## Speech-to-text

### Kandidat
| | A. whisper.cpp (sekarang) | B. ReazonSpeech k2 v2 + sherpa-onnx INT8 |
|---|---|---|
| Model | `./models/ggml-small.bin` (multilingual) | Zipformer transducer khusus Jepang, versi INT8 (encoder/decoder/joiner `.onnx` + `tokens.txt`) di `./models/reazonspeech-k2-v2/`. Cek nama rilis terbaru di halaman *pretrained models* sherpa-onnx |
| Cara jalan | Container terpisah, HTTP :8081 | Opsi B1: in-process lewat `github.com/k2-fsa/sherpa-onnx-go` (cgo). Opsi B2: container terpisah dengan wrapper HTTP kecil, kontrak sama seperti whisper |
| Timestamp | Per segmen (kalimat pendek biasanya 1 segmen) | Per token, sehingga jeda di tengah kalimat bisa dideteksi |
| Sifat | Cenderung "membetulkan" ucapan (いい → 良い), latensi ~10 dtk untuk 2 dtk audio di CPU | Lebih literal (いい tetap いい), inference ~0,14 dtk. Tanpa tanda baca (tidak masalah, dibuang di normalisasi) |

**Catatan B1 di Windows:** cgo butuh compiler C (gcc via MSYS2/MinGW) dan DLL sherpa-onnx di PATH saat run. Kalau setup ini makan lebih dari satu sesi, pakai B2. Di Docker Linux (deploy) B1 lebih mudah.

### Interface (di `internal/speech`)
```go
type Transcriber interface {
    Transcribe(ctx context.Context, wavPath string) (Transcript, error)
}

type Transcript struct {
    Text     string
    Duration float64   // detik
    Segments []Segment // whisper
    Tokens   []Token   // reazon: teks + waktu mulai per token
}
```
- Engine dipilih lewat env `STT_ENGINE=whisper|reazon`.
- Fluency: kalau `Tokens` ada, deteksi jeda antar token; kalau tidak, jatuh ke jeda antar segmen seperti sekarang.
- **Jangan** kirim kalimat target sebagai prompt/hotword ke engine mana pun, karena itu membuat hasil bias ke jawaban benar.

### Cara memilih yang terbaik (fase 2.5)
Jalankan `go run ./cmd/evalstt` (perluasan `cmd/evalwhisper`) ke **kedua** engine dengan rekaman yang sama, lalu catat hasilnya di bagian Status.

Set rekaman (`backend/testdata/eval/`):
1. **Benar**: 10 kalimat dari `evalSentences.ts`, suara Rizki lewat mic biasa.
2. **Sengaja salah**, minimal 8 rekaman: `つ`→`す`, vokal panjang dipendekkan (`おばあさん`→`おばさん`), `っ` dihilangkan (`きって`→`きて`), `ん` dihilangkan, satu kata dilewati, partikel salah, jeda panjang di tengah kalimat, bicara sangat lambat.
3. Baseline VOICEVOX (sudah ada) sebagai pembanding suara ideal.

Kriteria, urut dari yang terpenting:
1. **Kejujuran**: di set *sengaja salah*, mora yang salah harus ditandai `wrong`/`missing` dan skor turun jelas (target: total < 85).
2. **Akurasi**: di set *benar*, ≥ 9/10 kalimat dikenali benar (skor ≥ 90).
3. **Latensi**: target < 2 dtk per kalimat di laptop dev.
4. **Kemudahan deploy & RAM**.

Aturan putusan: pilih engine yang menang di kriteria 1, selama lolos kriteria 2. Kalau seri, pilih yang lebih cepat. Setelah diputuskan: engine yang kalah boleh tetap ada di balik `STT_ENGINE` kalau kodenya kecil; kalau merepotkan (container, cgo), hapus dan catat alasannya di Status. Update tabel Stack setelah putusan.

Evaluasi dengan filter audio **on dan off** untuk kedua engine.

## Cara kerja scoring
1. Browser merekam (MediaRecorder, webm/opus) → `POST /api/practice/score` (multipart `audio` + `target`). Di fase 5 menjadi `POST /api/practice/attempts` yang juga menyimpan ke DB.
2. Go mengonversi ke WAV 16 kHz mono dengan ffmpeg. Filter pembersih (`cleanFilter`) opsional, lihat *Jebakan*.
3. `Transcriber` menghasilkan teks + timestamp.
4. `ReplaceDigits` (digit → kanji, bacaan diserahkan ke kagome) → `Reader` (kagome, field *pronunciation*, jadi は=ワ) → `Normalize` → `SplitMora`. Diterapkan **simetris** ke target dan transkrip.
   - `Normalize`: hiragana → katakana, ヲ→オ, ヂ/ヅ disamakan, vokal panjang dijadikan vokal eksplisit (ー → vokal sebelumnya, ou→oo, ei→ee), jadi トーキョー = トウキョウ = トオキョオ.
   - Tiap mora punya `Key` (untuk membandingkan, dari pronunciation) dan `Text` (untuk tampilan, dari reading: hiragana, atau katakana kalau kata aslinya katakana).
   - `writingVariants` di `reader.go` menangani kasus seperti 良い→いい. Tambah entri kalau ketemu kasus baru. Cek ulang kebutuhannya setelah putusan engine.
5. `Align` (Levenshtein + backtrace) → status per mora: ok / wrong / missing, plus extra.
6. `Score`:
   - **Accuracy** = `100 × (1 − edit_distance / jumlah_mora_target)` (min 0)
   - **Completeness** = persentase mora target yang ter-match
   - **Fluency** = 4–9 mora/dtk = 100, −15 per jeda > 1 dtk (konstanta di `score.go`)
   - **Total** = `0.6 × accuracy + 0.2 × completeness + 0.2 × fluency`
7. Respons: transcript + skor + `morae` → `ScoreCard` (meter skor, mora berwarna, garis/coret untuk salah/terlewat).

Keterbatasan: pitch accent belum dinilai. Bobot dan ambang di-tuning setelah ada data rekaman asli.

## Aturan game
- **XP** per attempt = `round(total_score / 10)`, bonus +5 untuk skor ≥ 90. Hanya attempt terbaik per materi per hari yang memberi XP (cegah farming).
- **Level** naik berdasarkan total XP (kurva sederhana, misal `xp_needed = 100 × level`).
- **Coin** didapat dari menyelesaikan daily drill dan milestone streak.
- **Streak**: bertambah jika ada ≥ 1 attempt valid di hari itu (zona waktu user, default `Asia/Jakarta`).
- **Tambal streak**: jika bolong 1 hari, user bisa menebusnya dengan coin dalam ≤ 48 jam. Bolong lebih dari itu → streak reset.
- **Daily drill**: set kalimat harian per level, sama untuk semua user di level itu pada tanggal yang sama.
- **Placement test**: kalimat bertingkat N5 → N1. Level awal = level tertinggi dengan rata-rata skor ≥ 70.

## Tabel utama (draft)
`users`, `user_stats` (xp, level, coins, current_streak, longest_streak, last_active_date), `materials` (jlpt_level, kind: sentence/word/minimal_pair, text, kana, meaning_id, audio_path, tags), `attempts` (user_id, material_id, transcript, transcript_kana, accuracy, completeness, fluency, total, xp_earned, stt_engine, created_at), `daily_activity` (user_id, date, attempts, xp, repaired), `daily_drills` (date, jlpt_level, material_ids), `placement_results`, `badges`, `user_badges`.

## Materi
- Materi ditulis sendiri lalu di-insert lewat `cmd/seed` (input JSON/CSV). Seeder otomatis mengisi kolom kana dan menggenerate audio VOICEVOX.
- Format furigana di teks: `漢字{かな}`, dirender sebagai `<ruby>` dengan toggle (localStorage).
- Jangan menyalin kalimat dari buku teks atau bank soal JLPT resmi.
- Kalau memakai suara VOICEVOX, cantumkan kredit sesuai ketentuan karakter yang dipakai (format `VOICEVOX:<nama karakter>`) di halaman aplikasi.

## Perintah
```bash
docker compose up -d                       # postgres + whisper + reazon + voicevox
docker compose up -d --build reazon        # setelah mengubah services/reazon
cd backend && go run ./cmd/api             # API di :8080 (reazon, default)
cd backend && STT_ENGINE=whisper go run ./cmd/api  # API dengan whisper (pembanding)
cd backend && go run ./cmd/evalstt -v      # evaluasi ASR (container whisper + reazon harus jalan)
cd backend && go test ./...
cd backend && sqlc generate                # mulai fase 3
cd frontend && npm run dev                 # Vite di :5173
```

## Jebakan yang sudah ketemu
- whisper.cpp server menganggap input WAV 16 kHz; sample rate lain terbaca salah → wajib konversi ffmpeg dulu. Sherpa-onnx juga mengharapkan 16 kHz mono.
- Filter audio: `dynaudnorm` harus **sebelum** `silenceremove`, kalau tidak ね di akhir terpotong. Filter memperburuk audio yang sudah bersih (VOICEVOX: 10/10 tanpa filter, 9/10 dengan filter, 病院 → 両院). `ConvertToWAVRaw` tersedia untuk perbandingan. Putuskan default on/off dari rekaman mic asli.
- Teks Jepang dari Git Bash ke curl rusak encoding-nya → pakai URL-encoded.
- Whisper menulis bunyi yang benar dengan bentuk berbeda: を → お (切ってお), angka jadi digit (2冊), kanji vs kana (一杯/いっぱい), いい → 良い. Sudah ditangani di scoring; jangan dihapus walau ganti engine sebelum dites.
- Dockerfile backend (fase 10) harus memakai image Go ≥ 1.26 karena `go.mod`.
- Model ASR diunduh manual ke `./models/` dan tidak di-commit.
- `services/reazon`: `go vet`/`go build` di Windows gagal ("build constraints exclude all Go files") karena cgo mati. Itu normal; build hanya lewat Docker.
- Model reazon tidak memberi `Durations` per token → `Token.End = Start`. Jeda dihitung dari selisih waktu mulai token (sudah ditangani `Transcript.Spans()` di `internal/speech/transcriber.go`).
- Kalau `docker` error `dockerDesktopLinuxEngine ... cannot find the file`, Docker Desktop belum jalan.

## Cara kerja per sesi (hemat token)
- Satu sesi = satu fase dari roadmap. Jangan lompat fase.
- Di akhir sesi, update bagian **Status**. Hapus catatan yang sudah tidak relevan; jebakan yang masih berlaku pindahkan ke *Jebakan*.
- Kalau ada error, mulai dari pesan error + file terkait, jangan baca seluruh project.

## Status
- Fase sekarang: **3** (fase 0–2.5 selesai; engine = reazon + filter)
- Tools: Go 1.23.3 (auto toolchain ke 1.26), Node 22, ffmpeg 9.1, Docker Desktop
- Semua kerja sampai eval set benar sudah di-commit (`501cd75`). Rekaman di `testdata/eval/` tidak di-commit (gitignore).

### Hasil yang sudah ada
- Baseline whisper `small` + VOICEVOX (10 kalimat): bunyi benar 10/10 tanpa filter, 9/10 dengan filter. Latensi ~10 dtk per kalimat (CPU).
- Satu kalimat VOICEVOX `今日はいい天気ですね`, kedua engine skor 100:
  - whisper: transkrip `今日は良い天気ですね`, ~10 dtk.
  - reazon: transkrip `今日はいい天気ですね` (literal), inference 0,14 dtk, endpoint skor total 0,3–0,45 dtk. Model dimuat ~11 dtk saat container start.
- **Eval set benar, suara Rizki (2026-12-08, `go run ./cmd/evalstt -v`):**

  | config | benar ≥ 90 | rata skor | rata latensi |
  |---|---|---|---|
  | whisper raw | 4/10 | 82,8 | 10,3 dtk |
  | whisper filter | 5/10 | 91,0 | 10,4 dtk |
  | reazon raw | 8/10 | 92,1 | 0,27 dtk |
  | reazon filter | **9/10** | **98,2** | 0,28 dtk |

  - Whisper berhalusinasi di awal kalimat (01 `はい、じゃあ、神秘を…`, 03 `ワップコーマンジー…`, 07 `上の上に…`).
  - Kalimat 09: kedua engine mendengar 来週 sebagai `最初` (らいしゅう → さいしょ). Karena keduanya sepakat, kemungkinan memang pelafalan Rizki: kasus bagus untuk kriteria kejujuran.
  - Kalimat 02 (切手): reazon raw `靴を`, filter `売ってを`, whisper `手を`/`1点を`. Semua engine kesulitan dengan きって di awal kalimat; cek ulang rekaman 02.
  - Filter membantu untuk suara mic asli (beda dengan VOICEVOX): reazon 8 → 9/10, whisper 4 → 5/10. Sementara: **default filter ON**.
  - Reazon raw kadang dapat < 100 tanpa mora salah (01: 94,4), artinya fluency turun; kemungkinan hening awal/akhir yang tidak dipotong tanpa filter. Belum diselidiki.
  - Keanehan tampilan: kadang muncul `い→い` / `う→しょ`, yaitu Text sama atau mirip tapi Key beda karena konteks vokal panjang. Tidak mengubah skor secara berarti, tapi membingungkan di UI; perbaiki kalau sempat.
- Arah sementara: **reazon + filter** unggul jauh di akurasi (kriteria 2) dan latensi (kriteria 3). Putusan final menunggu set *sengaja salah* (kriteria 1).
- Tes mic di browser (whisper) jalan, tapi harus bicara sangat jelas.

### Yang selesai di fase 2.5
- Interface `Transcriber` di `internal/speech/transcriber.go`; `WhisperClient` dan `ReazonClient` memenuhi interface (cek compile `var _ Transcriber = ...`). Helper `postWAV` dipakai bersama. Engine dipilih di `cmd/api/main.go` lewat `STT_ENGINE`.
- `Transcript.Spans()` (di `speech`): pakai token kalau ada, kalau tidak pakai segmen whisper. `timing()` di handler dan `cmd/evalstt` hanya mengonversi ke `scoring.Segment`.
- `services/reazon`: `net/http` stdlib, `POST /inference` (multipart `file`) → `{text, duration, tokens:[{text,start,end}]}`, decode dilindungi `sync.Mutex`, timestamp dibulatkan 0,01 dtk. `sherpa-onnx-go/v2` v2.0.3; `.so` disalin ke image runtime + `LD_LIBRARY_PATH`. Image 171 MB. Model `sherpa-onnx-zipformer-ja-reazonspeech-2024-08-01` (encoder & joiner int8, decoder fp32) di `./models/reazonspeech-k2-v2/`.
- `frontend/src/hooks/` dibuat (useRecorder, useLocalStorage dipindah).

### Eval set sengaja salah + putusan (2026-12-08)
Set salah `w01`–`w10` (target & jenis salah di `cases` `cmd/evalstt` dan `evalSentences.ts`). Ringkasan lengkap:

| config | benar ≥ 90 | salah < 85 | rata latensi |
|---|---|---|---|
| whisper raw | 4/10 | 6/10 | 9,0 dtk |
| whisper filter | 5/10 | 6/10 | 9,1 dtk |
| reazon raw | 8/10 | 5/10 | 0,22 dtk |
| reazon filter | 9/10 | 4/10 | 0,25 dtk |

- **Putusan: reazon + filter ON.** Whisper unggul tipis di kriteria 1, tapi "kejujurannya" kebanyakan karena halusinasi (w03 `ビデオを参加しました`, w10 `おめでとうございます`), dan gagal kriteria 2 (4–5/10). Reazon filter satu-satunya yang lolos kriteria 2. Whisper dibiarkan di balik `STT_ENGINE` (kodenya kecil), container boleh tidak dinyalakan.
- `writingVariants` tetap dipertahankan (murah, masih berguna untuk whisper).
- Temuan kejujuran (berlaku untuk semua engine, jadi masalah fase berikutnya, bukan pemilihan engine):
  - Kesalahan fonetik halus **dikoreksi oleh model bahasa**: vokal panjang dipendekkan (w02, w09), ん hilang (w04), っ hilang (w10), つ→す dengan filter (w01) → skor 94–100. ASR saja tidak cukup untuk menilai pelafalan level mora; butuh pendekatan lain (mis. forced alignment / skor confidence) di fase lanjut.
  - Partikel salah (w06) tertangkap benar (`に→を`), tapi skor 91–95 karena hanya 1 mora. Pertimbangkan bobot/ambang di tuning.
  - Kata dilewati (w03 板, w05) dan bicara lambat (w08) turun dengan benar.
- **Bug filter:** w07 (jeda ~3 dtk) dengan filter → reazon hanya `どこですか` (28,6), whisper kosong. Kemungkinan `dynaudnorm` mengangkat noise selama jeda. Tanpa filter reazon membaca kalimat utuh (80,0, turun karena fluency). Selidiki sebelum/saat fase 5 (misal kecilkan `g` dynaudnorm atau `afftdn` lebih kuat).

- Fase berikutnya: **3** (DB + auth + React Router/TanStack Query; simpan attempt dengan kolom `stt_engine`).
