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
| Frontend | React 19 + Vite + TypeScript + React Router + TanStack Query |
| Backend | Go + Gin v1.12. Module `github.com/rizeenf/japan-speaking-practice/backend`. `go.mod` = `go 1.26.0` (auto toolchain; Go lokal 1.23.3) |
| Database | PostgreSQL, driver `pgx/v5` (pool), query via `sqlc`, migrasi `golang-migrate` (di-embed, jalan otomatis saat API start) |
| Auth | JWT (access token pendek + refresh token di httpOnly cookie), password `bcrypt`. Refresh token disimpan sebagai hash SHA-256 dan dirotasi (sekali pakai) |
| Speech-to-text | **ReazonSpeech k2 v2 (sherpa-onnx, container :8082), filter ON** — diputuskan fase 2.5, whisper dihapus (lihat *Speech-to-text*) |
| Konversi audio | `ffmpeg` dari Go (`os/exec`): webm/opus → WAV 16 kHz mono, filter pembersih opsional |
| Teks → kana | `github.com/ikawaha/kagome/v2` v2.11.1 + kamus IPA, pakai field *pronunciation* |
| TTS (shadowing) | VOICEVOX Engine (container), speaker 9 = 波音リツ. Audio digenerate saat materi di-insert, disimpan sebagai file. Fallback: `speechSynthesis` browser |
| Infra lokal | `docker-compose.yml`: postgres :5433 (host), reazon :8082, voicevox :50021. API :8080, Vite :5173 |

## Struktur folder
```
/
├── CLAUDE.md
├── README.md
├── docker-compose.yml
├── .env.example
├── models/                      # reazonspeech-k2-v2/ (diunduh manual, TIDAK di-commit)
├── services/reazon/             # wrapper Go ReazonSpeech (module terpisah, cgo, hanya build di Docker)
├── backend/
│   ├── cmd/api/main.go          # entry point Gin
│   ├── cmd/evalstt/             # evaluasi ASR: semua engine × filter on/off
│   ├── cmd/seed/main.go         # import materi JSON → DB + kana + audio VOICEVOX
│   ├── internal/
│   │   ├── config/              # baca env
│   │   ├── http/                # router, handler, middleware (CORS manual ke FRONTEND_URL)
│   │   ├── speech/              # ffmpeg, Transcriber + implementasinya, client voicevox
│   │   ├── scoring/             # Normalize, SplitMora, Align, Score, Reader (kagome)
│   │   ├── auth/ material/ progress/ drill/ placement/   # fase 3+
│   │   └── db/                  # hasil generate sqlc (jangan diedit manual)
│   ├── testdata/eval/           # rekaman uji (di-gitignore)
│   ├── db/migrations/  db/queries/  db/seed/  sqlc.yaml
│   ├── storage/audio/           # WAV VOICEVOX hasil seeder, dilayani di /audio (di-gitignore)
└── frontend/src/
    ├── api/                     # client.ts (VITE_API_URL), practice.ts
    ├── components/              # Recorder, ScoreCard, Furigana, Select, Segmented, icons, AppNav (navbar desktop + bar atas/tab bar mobile)
    ├── hooks/                   # useRecorder (MediaRecorder, auto-stop 30 dtk), useSamplePlayer, useLocalStorage
    └── features/
        ├── practice/            # TranscribePage, SampleAudio, useScoring + AttemptFeedback (dipakai bersama), options (LEVELS/KINDS)
        ├── shadowing/           # ShadowingPage, CompareAudio
        └── auth/ account/ (tab "Saya") drill/ history/ progress/ placement/ about/
```

## Speech-to-text

### Engine: ReazonSpeech k2 v2 + sherpa-onnx INT8
- Zipformer transducer khusus Jepang (encoder/decoder/joiner `.onnx` + `tokens.txt`) di `./models/reazonspeech-k2-v2/`.
- Container terpisah (`services/reazon`, wrapper HTTP Go + cgo), `POST /inference` multipart `file` → JSON `Transcript`.
- Timestamp per token (jeda di tengah kalimat terdeteksi), literal (いい tetap いい), tanpa tanda baca, inference ~0,14 dtk.
- whisper.cpp dulu dipakai sebagai pembanding, **dihapus 2026-12-11** (reazon menang di fase 2.5, whisper ~10 dtk/kalimat dan butuh container + model 466 MB). Ada di git sebelum commit penghapusan kalau perlu dibandingkan lagi.

### Interface (di `internal/speech`)
```go
type Transcriber interface {
    Transcribe(ctx context.Context, wavPath string) (Transcript, error)
}

type Transcript struct {
    Text     string
    Duration float64 // detik
    Tokens   []Token // teks + waktu mulai per token
}
```
- Interface dipertahankan supaya engine lain bisa dipasang tanpa mengubah handler. Nama engine yang disimpan di `attempts.stt_engine` = `"reazon"` (di `cmd/api/main.go`).
- Fluency: jeda antar token (`Transcript.Spans()`).
- **Jangan** kirim kalimat target sebagai prompt/hotword ke engine mana pun, karena itu membuat hasil bias ke jawaban benar.

### Evaluasi (`cmd/evalstt`)
`go run ./cmd/evalstt -v` menjalankan rekaman uji ke reazon dengan filter audio **on dan off**. Pakai lagi kalau mengubah filter, scoring, atau mencoba engine baru.

Set rekaman (`backend/testdata/eval/`):
1. **Benar**: 10 kalimat N5 pertama di `backend/db/seed/materials.json` (daftar juga ada di `cmd/evalstt`), suara Rizki lewat mic biasa.
2. **Sengaja salah**, minimal 8 rekaman: `つ`→`す`, vokal panjang dipendekkan (`おばあさん`→`おばさん`), `っ` dihilangkan (`きって`→`きて`), `ん` dihilangkan, satu kata dilewati, partikel salah, jeda panjang di tengah kalimat, bicara sangat lambat.
3. Baseline VOICEVOX (sudah ada) sebagai pembanding suara ideal.

Kriteria, urut dari yang terpenting:
1. **Kejujuran**: di set *sengaja salah*, mora yang salah harus ditandai `wrong`/`missing` dan skor turun jelas (target: total < 85).
2. **Akurasi**: di set *benar*, ≥ 9/10 kalimat dikenali benar (skor ≥ 90).
3. **Latensi**: target < 2 dtk per kalimat di laptop dev.
4. **Kemudahan deploy & RAM**.

Kalau membandingkan engine baru: pilih yang menang di kriteria 1, selama lolos kriteria 2. Kalau seri, pilih yang lebih cepat.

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
docker compose up -d                       # postgres + reazon + voicevox
docker compose up -d --build reazon        # setelah mengubah services/reazon
cd backend && go run ./cmd/api             # API di :8080 (STT = reazon)
cd backend && go run ./cmd/evalstt -v      # evaluasi ASR (container reazon harus jalan)
cd backend && go test ./...
cd backend && sqlc generate                # setelah mengubah db/queries atau migrasi
cd frontend && npm run dev                 # Vite di :5173
docker compose --profile prod up -d --build    # image production (frontend + API) di :8000
docker compose --profile prod run --rm app seed  # isi materi + audio ke volume `audio`
```

## Jebakan yang sudah ketemu
- Sherpa-onnx (reazon) mengharapkan WAV 16 kHz mono; sample rate lain terbaca salah → wajib konversi ffmpeg dulu.
- Filter audio: `dynaudnorm` harus **sebelum** `silenceremove`, kalau tidak ね di akhir terpotong. Filter memperburuk audio yang sudah bersih (VOICEVOX: 10/10 tanpa filter, 9/10 dengan filter, 病院 → 両院). `ConvertToWAVRaw` tersedia untuk perbandingan. Putuskan default on/off dari rekaman mic asli.
- Teks Jepang dari Git Bash ke curl rusak encoding-nya → pakai URL-encoded.
- (Temuan era whisper) engine bisa menulis bunyi yang benar dengan bentuk berbeda: を → お (切ってお), angka jadi digit (2冊), kanji vs kana (一杯/いっぱい), いい → 良い. Sudah ditangani di scoring (`ReplaceDigits`, `writingVariants`); biarkan, tidak merugikan reazon.
- `Dockerfile` (root) harus memakai image Go ≥ 1.26 karena `go.mod`.
- Service `app` di compose ada di profile `prod`. Jangan pakai `${VAR:?}` di compose: interpolasi jalan untuk semua service, jadi `docker compose up -d` dev ikut gagal. Validasi secret ada di `config.Validate()`.
- `http.ServeFile` (lewat `c.File`) menolak URL berisi `..` dengan 400 sebelum fallback SPA, jadi traversal tidak sampai ke disk (dites di `spa_test.go`).
- Model ASR diunduh manual ke `./models/` dan tidak di-commit.
- `services/reazon`: `go vet`/`go build` di Windows gagal ("build constraints exclude all Go files") karena cgo mati. Itu normal; build hanya lewat Docker.
- Model reazon tidak memberi `Durations` per token → `Token.End = Start`. Jeda dihitung dari selisih waktu mulai token (sudah ditangani `Transcript.Spans()` di `internal/speech/transcriber.go`).
- PostgreSQL bawaan Windows (service `postgresql-x64-16`) memakai port 5432 → container Postgres dipetakan ke **5433** di host. Error `role "app" does not exist` = tersambung ke Postgres Windows.
- Drive C: hampir penuh. Cache Go dipindah ke D: lewat `go env -w`: GOCACHE/GOMODCACHE/GOBIN di `D:\Rizki\.go-cache\` (`sqlc.exe`, `migrate.exe` di `bin`, sudah di PATH user).
- `JWT_SECRET` kosong + `COOKIE_SECURE=false` → API memakai secret acak per proses (dev). Production wajib isi ≥ 32 karakter.
- Kalau `docker` error `dockerDesktopLinuxEngine ... cannot find the file`, Docker Desktop belum jalan.
- Audio tanpa jeda di awal + filter (`dynaudnorm` → `silenceremove`) → **kata pertama terpotong** (VOICEVOX bawaan hanya 0,1 dtk: kalimat turun ke 60–80, kata ke 0). `VoicevoxClient` sekarang set `prePhonemeLength`/`postPhonemeLength` = 0,5. Untuk rekaman user, `cleanFilter` diawali `adelay=250:all=1` (fase 8). Uji audio VOICEVOX yang hening awalnya dibuang: tanpa adelay 7/14 materi N5 kehilangan kata pertama (kata N4/N3 sampai skor 0), dengan adelay semuanya pulih. adelay 500/1000 ms mengubah hasil rekaman eval (02 turun ke 81,5, w09 berubah); 250 ms identik dengan filter lama di `cmd/evalstt`.
- Target skor & audio VOICEVOX dibuat dari **teks kanji**, bukan furigana. Kagome bisa salah baca (降りそう→おりそう, 不足 tanpa rendaku, 間→ま). Seeder mencetak `PERINGATAN` kalau `Reader.Kana(text)` ≠ kana furigana → ubah kalimatnya sampai bersih. Mengganti teks materi lama = baris baru (kunci `(kind, text)`); supaya ID/riwayat tetap, `UPDATE materials SET text, ruby` dulu.
- Go tidak membaca `.env` otomatis; default di `config.go` yang berlaku kecuali env var di-set. Di mode prod, compose membaca `.env` dan hanya meneruskan variabel yang tertulis di `environment:` service `app`.
- Container prod memakai volume `audio`, **bukan** `backend/storage/audio`. Volume kosong + DB berisi `audio_path` (pgdata dipakai bersama dev) → `/audio/*.wav` 404 → frontend diam-diam jatuh ke `speechSynthesis` (suara HP, bukan VOICEVOX). Isi volume: `docker compose --profile prod cp backend/storage/audio/. app:/app/storage/audio/` (cepat) atau `docker compose --profile prod run --rm app seed`.

## Cara kerja per sesi (hemat token)
- Satu sesi = satu fase dari roadmap. Jangan lompat fase.
- Di akhir sesi, update bagian **Status**. Hapus catatan yang sudah tidak relevan; jebakan yang masih berlaku pindahkan ke *Jebakan*.
- Kalau ada error, mulai dari pesan error + file terkait, jangan baca seluruh project.

## Status
- Fase sekarang: **semua fase roadmap (0–10) selesai** dalam mode "siap deploy"; hosting publik belum (engine = reazon + filter)
- Tools: Go 1.23.3 (auto toolchain ke 1.26), Node 22, ffmpeg 9.1, Docker Desktop, sqlc 1.31, migrate 4.20

### Hasil fase 2.5 (ringkas, detail di git `3953e13`)
- Putusan: **reazon + filter ON** (benar 9/10, rata 98,2, ~0,25 dtk). Whisper dihapus 2026-12-11.
- Masalah terbuka (untuk fase lanjut):
  - Kesalahan fonetik halus (vokal panjang, ん, っ, つ→す) dikoreksi model bahasa → skor 94–100. Butuh forced alignment / confidence.
  - Partikel salah hanya turun ke 91–95 (1 mora). Pertimbangkan bobot/ambang.
  - Bug filter: jeda ~3 dtk + filter → kalimat terpotong (w07). Selidiki `dynaudnorm`/`afftdn` sebelum/saat fase 5.
  - Reazon raw kadang fluency < 100 karena hening awal/akhir; tampilan mora `い→い` membingungkan.

### Fase 3 (ringkas, detail di git `b6c5053`)
- Auth JWT + refresh token rotasi, tabel users/user_stats/refresh_tokens/materials/attempts, `/history`. Score pakai `optionalAuth` (tamu tidak disimpan). UI auth belum dicoba di browser.

### Yang selesai di fase 4 (2026-12-08)
- Migrasi `000002`: kolom `materials.ruby` (markup furigana); `text` = teks polos (target skor). Unique `(kind, text)` → kunci upsert seeder.
- `cmd/seed`: baca `db/seed/materials.json` (`level, kind, ruby, meaning, tags`), kana = `Reader.Kana(ReadingFromRuby(ruby))` (bacaan dari furigana penulis), audio VOICEVOX → `storage/audio/<id>.wav`, `audio_path` = nama file. Idempotent; flag `-no-audio`, `-force-audio`, `-file`. 29 materi (15 N5 + 5 N4 kalimat, 5 kata, 4 pasangan minimal), semua audio sukses.
- `internal/material` (StripRuby/ReadingFromRuby + test), `speech.VoicevoxClient` (audio_query → synthesis), config `VOICEVOX_SPEAKER` (3 = ずんだもん), `AUDIO_DIR`.
- API: `GET /api/materials?level&kind`, `GET /api/materials/:id`, static `/audio`. `POST /api/practice/score` menerima `material_id` (target diambil dari DB, disimpan di attempt); `target` bebas tetap didukung.
- Frontend: `TranscribePage` pakai materi dari API (filter level/jenis di localStorage), `SampleAudio` (VOICEVOX, fallback `speechSynthesis`), kredit `VOICEVOX:ずんだもん`. `evalSentences.ts` dihapus (daftar eval tetap di `cmd/evalstt`).
- Diuji via curl: list/filter/404/level invalid, audio 200 `audio/wav`, path traversal 404, skor `material_id=1` + rekaman 01 = 100. UI belum dicoba di browser.
- Catatan: target skor tetap teks polos lewat kagome (bukan bacaan furigana); kalau kagome salah baca kanji materi, pertimbangkan pakai bacaan furigana sebagai target.

### Fase 5 (ringkas, detail di git `04940f4`)
- `POST /api/practice/score` = tamu, tidak menyimpan. `POST /api/practice/attempts` (login) = skor + simpan dalam transaksi `saveAttempt` (lock `user_stats` FOR UPDATE). `/practice/best`, `/practice/stats`. Agregat SQL dibulatkan 1 desimal; `MaterialBest` sengaja TIDAK dibulatkan (dibandingkan dengan `a.Total`).

### Fase 6 (ringkas, detail di git `ab05089`)
- `internal/progress`: `rules.go` fungsi murni + test, `progress.go` menerima `*db.Queries` terikat transaksi. Anti-farming XP = `max(0, ScoreXP(total) − XP materi itu hari ini)`; kalimat bebas 0 XP. Level L→L+1 butuh `100 × L` XP.
- Streak selalu dihitung ulang dari `daily_activity` (`current_streak` di `user_stats` bisa basi). Milestone 3/7/14/30/60/100 hari = 10/25/50/100/200/400 coin (sekali seumur akun, via `longest_streak`). Tambal 20 coin, lubang tepat 1 hari.
- "Hari ini" dihitung di Go dari `users.timezone` (fallback Asia/Jakarta, `cmd/api` import `_ "time/tzdata"`).
- User uji `p6test*@example.com` masih ada di DB lokal (hapus manual).

### Fase 7 (2026-12-10, diuji via curl + UI browser)
- Migrasi `000005`: `daily_drills` (PK date+jlpt_level, `material_ids BIGINT[]`, index GIN), `drill_completions` (PK user+date+level, `coins`).
- Drill = 5 kalimat (`kind=sentence`) per level per tanggal (zona user). Dibuat *lazy* saat pertama diminta (`CreateDailyDrill`: urutan `md5(id || tanggal)`, `ON CONFLICT DO NOTHING`), lalu dibekukan → sama untuk semua user. Level tanpa kalimat → 404.
- `internal/drill`: `rules.go` (Size=5, PassScore=70, Coins=10, `Progress`, `RewardFor`) + test; `drill.go` (`Ensure`, `Today`, `CheckCompletion`).
- Selesai = semua item punya skor terbaik hari ini ≥ 70. Attempt dari halaman mana pun dihitung. `CheckCompletion` jalan di transaksi `saveAttempt` setelah insert; coin diteruskan ke `progress.ApplyAttempt(..., bonusCoins)` (satu `UpdateUserStats`). Coin drill **sekali per hari** — drill level lain tetap tercatat selesai tapi 0 coin.
- API: `GET /api/drills/today?level=5` (login); respons attempt + `drill` (null / `{level,date,coins}`); `reward.coins` = milestone + drill.
- Frontend: halaman `/drill` (pilih level, progress, daftar item + skor hari ini, rekam per item), banner drill selesai juga di halaman Latihan. `ScoreBadge` diekspor dari `HistoryPage`.
- Diuji via curl: drill N5 sama untuk 2 user; 4 item lulus + 1 salah (35) → belum selesai; item terakhir benar → +10 coin; attempt ulang → null; drill N4 selesai → coin 0; level 2 → 404; level 9 → 400; tanpa token → 401. User uji `p7test*` sudah dihapus.
- Materi: 155 total. Tiap level N5–N1 × (kalimat, kata, pasangan minimal) = 10 (N5 kalimat 15). Ditulis sendiri. Speaker VOICEVOX = 9 (波音リツ), kredit di `frontend/src/features/practice/voicevox.ts`; semua audio sudah digenerate ulang.
- Cek audio VOICEVOX → skor sendiri (reazon + filter): kalimat 55/55 = 100, kata 41/50 ≥ 90, **pasangan minimal hanya 12/50 ≥ 90** (rata 72). Reazon menyamakan dua kata (さかさっか → さかさか) atau membuang satu; jeda `、` tidak membantu. Pasangan minimal sekarang tidak adil untuk user → perlu dinilai per kata / forced alignment, atau sembunyikan dulu.

### Fase 8 (2026-12-10): shadowing
- Murni frontend + satu perubahan filter. Tanpa endpoint/migrasi baru; skor lewat `/api/practice/score` / `attempts` seperti biasa (attempt shadowing tidak dibedakan dari latihan biasa di DB).
- Halaman `/shadowing` (tamu juga boleh). Jenis: kalimat & kata (pasangan minimal disembunyikan, lihat fase 7). Pilihan di localStorage: level, jenis, kecepatan, mode, tampil teks.
  - Mode **dengar → ulangi**: contoh diputar, mic baru menyala setelah contoh selesai (suara contoh tidak ikut terekam), label "Ucapkan sekarang!" baru muncul saat recorder benar-benar jalan.
  - Mode **bersamaan**: recorder mulai dulu, contoh diputar setelah `start()` resolve true. Wajib headphone (diberi peringatan).
  - Batas rekam otomatis dari durasi contoh: repeat `1,5 × dur/rate + 2`, bersamaan `dur/rate + 2`, dibatasi 4–30 dtk, 15 dtk kalau durasi tidak diketahui (suara browser). Tombol "Selesai" untuk berhenti manual.
  - Kecepatan 0.75x/1x = `playbackRate` + `defaultPlaybackRate` (nada tetap via `preservesPitch`), tanpa generate ulang audio.
  - `CompareAudio`: dua `<audio controls>` berdampingan + "putar bergantian (contoh → kamu)". Rekaman user hanya blob URL di browser, tidak disimpan server.
- Refactor: `useScoring` (submit + invalidasi cache) dan `AttemptFeedback` (banner simpan/rekor/drill + reward + ScoreCard) dipakai TranscribePage & ShadowingPage. `useRecorder.start()` sekarang resolve boolean dan tidak menyalakan mic kalau komponen sudah dilepas saat izin diminta.
- `cleanFilter` + `adelay=250:all=1` (lihat *Jebakan*). `cmd/evalstt` reazon: identik dengan sebelumnya (filter 9/10, rata 91,7).
- Diuji: `tsc -b`, `oxlint`, `go vet`, `go test`, skor via API port uji. **UI shadowing belum dicoba di browser** (alur mic/headphone perlu dicoba manual).

### Fase 9 (2026-12-11): placement test
- Migrasi `000006`: `users.jlpt_level` (NULL = belum placement), `placement_tests` (soal dibekukan di `material_ids`, `result_level`, `level_avgs` JSONB, `finished_at`), `placement_answers` (PK test+materi, jawab ulang = timpa).
- `internal/placement`: `rules.go` (PerLevel=2, PassScore=70, `Averages`, `ResultLevel`) + test; `placement.go` (`Start`, `Get`, `CheckAnswerable`, `Load`, `Finish` dalam transaksi).
- Aturan: soal = 2 kalimat acak per level (N5 → N1). Soal yang belum dijawab = 0. Level = level tertinggi yang lulus (rata-rata ≥ 70) **berurutan dari N5**: berhenti di level pertama yang gagal; N5 gagal → N5. Dinilai di server, **tidak memberi XP** dan tidak masuk `attempts`.
- API (login): `POST /api/placement`, `GET /api/placement/latest` (404 kalau belum pernah), `POST /api/placement/:id/answers` (multipart `audio` + `material_id`; 400 bukan soal tes, 409 sudah selesai), `POST /api/placement/:id/finish` (409 kalau sudah). Tes user lain = 404. `userDTO` punya `jlpt_level`.
- Frontend `/placement`: tanpa contoh suara, satu soal per layar, saran berhenti kalau satu level selesai dengan rata-rata < 70, "Selesaikan tes" kapan saja (konfirmasi soal kosong). Register → `/placement`. `PlacementGate` di `App.tsx`: user login dengan `jlpt_level` NULL diarahkan ke `/placement` dari halaman mana pun, navbar hanya menampilkan "Tes level ✨" + Keluar. Setelah selesai: menu normal + "Level Nx". Hasil ditulis ke localStorage `practiceLevel`/`shadowLevel`/`drillLevel`. DrillPage sekarang pakai `LEVELS` dari `practice/options`.
- Diuji via curl (audio VOICEVOX): N5–N3 benar + N2 salah → N3; jawab materi lain 400; finish ulang 409; user lain 404; tanpa token 401. `tsc -b`, `oxlint`, `vite build`, `go vet`, `go test`. UI placement sudah dicoba di browser. User uji `p9test*` sudah dihapus.
- Di Mac: `sqlc` belum terpasang → `docker run --rm -v "$PWD":/src -w /src sqlc/sqlc:1.31.1 generate`. Node: v22 (nvm). Shell non-interaktif bisa masih memakai v14 → `export PATH=~/.nvm/versions/node/v22.22.1/bin:$PATH`.


### Fase 10 (2026-12-11): siap deploy (tanpa hosting)
- `Dockerfile` di root, 3 tahap: `node:22-alpine` build frontend (`VITE_API_URL=""` → request ke origin yang sama) → `golang:1.26-bookworm` build `api` + `seed` (`CGO_ENABLED=0`) → `debian:bookworm-slim` + ffmpeg, user non-root. Image ~800 MB (sebagian besar ffmpeg). `.dockerignore` membuang models/services/node_modules/storage/testdata.
- API melayani frontend kalau `STATIC_DIR` di-set: `spa()` di `router.go` (file ada → kirim, `/assets/*` cache immutable; path lain → `index.html` no-cache; `/api/*` & `/audio/*` tidak dikenal → 404 JSON; non-GET → 404). Test `spa_test.go`.
- `docker-compose.yml`: service `app` (profile `prod`, port `APP_PORT` default 8000, volume `audio`, DB/reazon/voicevox lewat nama service). `.env.example` + `APP_PORT`/`APP_URL`.
- Halaman `/about` (kredit `VOICEVOX:波音リツ`, ReazonSpeech, kagome), link "Tentang" di navbar; boleh dibuka sebelum placement.
- Diuji di container: seed 155 materi + audio (~3,7 menit), `/`, `/placement` → index, aset cache, `/audio/1.wav`, `/api/nope` 404, attempt materi 1 = 100 (ffmpeg + reazon dari container), `/about`. RAM: app ~160 MB, reazon ~590 MB, postgres ~30 MB, voicevox ~560 MB (hanya untuk seed). `go vet`, `go test`, `tsc -b`, `oxlint`.
- Belum: hosting VPS + HTTPS (reverse proxy, `COOKIE_SECURE=true`), backup volume `pgdata`/`audio`.
- Masalah terbuka yang masih ada: lihat fase 2.5 (kesalahan fonetik halus) dan fase 7 (pasangan minimal disembunyikan di shadowing).

### UI mobile (2026-12-11, setelah fase 10)
- Pasangan minimal disembunyikan di **semua** fitur: `KINDS` di `practice/options.ts` hanya kalimat + kata; `visibleKind()` mengembalikan pilihan lama di localStorage ke kalimat. Materinya tetap di DB.
- Breakpoint 768 px. **Mobile**: `MobileTopBar` (judul halaman dari `TITLES`, chip 🔥/🪙, tombol ‹ untuk halaman di bawah "Saya") + `MobileTabBar` 4 tab (Latihan · Shadowing · Drill · Saya). Halaman baru `/me` (`AccountPage`): Progres, Riwayat, Tes level, Tentang, Keluar; tamu: Masuk/Daftar. `h1` halaman disembunyikan di mobile (judul sudah di bar atas). **Desktop**: `DesktopNav` (navbar lama, lebar 60rem, satu baris).
- `.recorder` di mobile = action bar `fixed` lebar penuh di atas tab bar (di dasar layar kalau tab bar tidak ada, misal saat placement). `.page:has(.recorder)` diberi padding bawah. `Recorder` punya prop `busy` → label "Menilai ucapan…".
- `ScoreCard` men-`scrollIntoView` dirinya saat hasil baru (hormati reduced-motion, `scroll-margin-top`). Urutan hasil: banner → skor → tombol lanjut → reward → rekaman.
- Drill: kartu kalimat aktif di atas, daftar "Semua kalimat drill" di bawah. Shadowing: pengaturan diringkas jadi `<details className="settings">` satu baris.
- Kontrol ≥ 44 px, input form 16 px (iOS tidak zoom), `viewport-fit=cover` + safe-area, `theme-color`.
- Cara cek: skrip CDP tanpa dependency (Chrome headless + emulasi 390×844 + mic palsu) di scratchpad sesi ini, tidak di-commit. Chrome headless biasa (`--screenshot`) punya lebar minimal ~500 px → hasil 390 px menyesatkan.
- **Mic di HP asli butuh HTTPS** (`getUserMedia` hanya di secure context; `http://192.168.x.x` diblokir). Uji di HP lewat tunnel HTTPS atau Chrome DevTools device mode.
- Belum dicoba di HP asli.

### UI interaksi (2026-12-11)
- Komponen: `Select` (dropdown kustom; desktop popover, mobile bottom sheet; keyboard pola ARIA listbox), `Segmented` (radio asli disembunyikan; kecepatan & mode shadowing), `icons.tsx`, `ScoringPlaceholder`. `<select>` bawaan tidak dipakai lagi.
- Status saling mengunci: contoh berbunyi → tombol rekam disabled ("Contoh sedang diputar…"); mic menyala/menilai → tombol contoh, navigasi, dropdown, daftar drill/placement disabled. `Recorder` punya `onActiveChange` + `blockedLabel`; `SampleAudio` punya `onPlayingChange` dan sekarang memakai `hooks/useSamplePlayer` (dipindah dari `shadowing/`). Tombol contoh jadi "Hentikan contoh" (equalizer) saat diputar.
- Shadowing: "Dengar saja" punya state `preview` sendiri (dulu bar bawah salah menampilkan "mic menyala setelah contoh selesai"). `CompareAudio` "Putar bergantian" bisa dihentikan.
- CSS: efek tekan `:active` (scale + warna), hover hanya `@media (hover: hover)`, switch toggle untuk checkbox `.switch`, progress bar waktu rekam, pill tab aktif. `useRecorder` getar 15 ms saat mulai/berhenti (Android saja).
- Dicek lewat CDP (390×844 gelap/terang + 1280 desktop, mic palsu). Belum di HP asli.
