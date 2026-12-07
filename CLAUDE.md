# CLAUDE.md — Japanese Speaking Practice App

Web app latihan berbicara bahasa Jepang: user membaca/menirukan kalimat, sistem mendeteksi ucapannya dan memberi skor. 100% gratis, tanpa layanan berbayar (tanpa Azure, tanpa API LLM).

## Tentang developer
- Pemilik project: Rizki. Kuat di React/TypeScript/PostgreSQL, **sedang belajar Go** lewat project ini.
- Saat menulis kode Go: pakai Go yang idiomatik dan sederhana, hindari abstraksi berlebihan. Jelaskan singkat konsep Go yang baru muncul (goroutine, interface, context, error wrapping, dll).
- Kalau Rizki menulis kode sendiri lalu minta review: fokus ke bug, gaya idiomatik Go, dan alasan di baliknya. Jangan langsung menulis ulang semuanya.
- Tanya dulu sebelum menambah dependency baru.

## Stack
| Lapisan | Pilihan |
|---|---|
| Frontend | React + Vite + TypeScript, React Router, TanStack Query |
| Backend | Go + Gin |
| Database | PostgreSQL, driver `pgx`, query via `sqlc`, migrasi via `golang-migrate` |
| Auth | JWT (access token pendek + refresh token di httpOnly cookie), password `bcrypt` |
| Speech-to-text | `whisper.cpp` server (container terpisah), model multilingual `small` (naik ke `medium` kalau akurasi kurang) |
| Konversi audio | `ffmpeg` dipanggil dari Go (`os/exec`): webm/opus → WAV 16 kHz mono |
| Teks → kana | `github.com/ikawaha/kagome/v2` (dict IPA) untuk membaca kanji → katakana |
| TTS (shadowing) | VOICEVOX Engine (container, gratis). Audio digenerate saat materi di-insert, disimpan sebagai file. Fallback: `speechSynthesis` browser |
| Infra lokal | `docker-compose`: postgres, whisper, voicevox |

## Struktur folder
```
/
├── CLAUDE.md
├── docker-compose.yml
├── backend/
│   ├── cmd/api/main.go          # entry point Gin
│   ├── cmd/seed/main.go         # CLI import materi (JSON/CSV → DB + kana + audio)
│   ├── internal/
│   │   ├── config/              # baca env
│   │   ├── http/                # router, handler, middleware (auth, CORS, logging)
│   │   ├── auth/                # register, login, JWT
│   │   ├── speech/              # ffmpeg, client whisper, client voicevox
│   │   ├── scoring/             # kana, alignment mora, rumus skor
│   │   ├── material/            # materi JLPT
│   │   ├── practice/            # attempt, riwayat
│   │   ├── progress/            # XP, level, coin, streak, badge
│   │   ├── drill/               # daily drill
│   │   ├── placement/           # placement test
│   │   └── db/                  # hasil generate sqlc (jangan diedit manual)
│   ├── db/migrations/
│   ├── db/queries/
│   └── sqlc.yaml
└── frontend/
    └── src/
        ├── api/                 # fetch client + tipe
        ├── features/            # auth, practice, shadowing, drill, placement, profile, history
        ├── components/          # UI umum, Recorder, ScoreCard
        └── routes/
```

## Cara kerja scoring (tanpa layanan berbayar)
1. Browser merekam (MediaRecorder, webm/opus) → upload ke `POST /api/practice/attempts`.
2. Go mengonversi ke WAV 16 kHz mono dengan ffmpeg.
3. Go mengirim WAV ke whisper.cpp server (`language=ja`, minta timestamp segmen). **Jangan** kirim kalimat target sebagai prompt Whisper, karena itu membuat hasil bias ke jawaban benar.
4. Target dan transkrip diubah ke katakana (kagome), dinormalisasi (hapus tanda baca/spasi, samakan `ー`), lalu dipecah per mora (`キャ`, `ッ`, `ン` dihitung satu mora).
5. Alignment Levenshtein per mora → skor:
   - **Accuracy** = `100 × (1 − edit_distance / jumlah_mora_target)` (min 0)
   - **Completeness** = persentase mora target yang ter-match
   - **Fluency** = dari kecepatan bicara (mora/detik dibanding rentang wajar) dan penalti jeda panjang (> ~1 detik) dari timestamp Whisper
   - **Total** = `0.6 × accuracy + 0.2 × completeness + 0.2 × fluency`
6. Kembalikan skor + daftar mora yang salah/terlewat untuk di-highlight di UI.

Keterbatasan yang disadari: Whisper cenderung "membetulkan" ucapan yang hampir benar, dan pitch accent belum dinilai. Bobot dan ambang di atas bisa di-tuning setelah ada data.

## Aturan game
- **XP** per attempt = `round(total_score / 10)`, bonus +5 untuk skor ≥ 90. Hanya attempt terbaik per materi per hari yang memberi XP (cegah farming).
- **Level** naik berdasarkan total XP (kurva sederhana, misal `xp_needed = 100 × level`).
- **Coin** didapat dari menyelesaikan daily drill dan milestone streak.
- **Streak**: bertambah jika ada ≥ 1 attempt valid di hari itu (zona waktu user, default `Asia/Jakarta`).
- **Tambal streak**: jika bolong 1 hari, user bisa menebusnya dengan coin dalam jangka waktu tertentu (misal ≤ 48 jam). Bolong lebih dari itu → streak reset.
- **Daily drill**: set kalimat harian per level user, sama untuk semua user di level itu pada tanggal yang sama.
- **Placement test**: kalimat bertingkat N5 → N1. Level awal = level tertinggi dengan rata-rata skor ≥ 70.

## Tabel utama (draft)
`users`, `user_stats` (xp, level, coins, current_streak, longest_streak, last_active_date), `materials` (jlpt_level, kind: sentence/word/minimal_pair, text, kana, meaning_id, audio_path, tags), `attempts` (user_id, material_id, transcript, transcript_kana, accuracy, completeness, fluency, total, xp_earned, created_at), `daily_activity` (user_id, date, attempts, xp, repaired), `daily_drills` (date, jlpt_level, material_ids), `placement_results`, `badges`, `user_badges`.

## Materi
- Materi ditulis sendiri lalu di-insert lewat `cmd/seed` (input JSON/CSV). Seeder otomatis mengisi kolom kana dan menggenerate audio VOICEVOX.
- Jangan menyalin kalimat dari buku teks atau bank soal JLPT resmi.
- Kalau memakai suara VOICEVOX, cantumkan kredit sesuai ketentuan karakter yang dipakai (format `VOICEVOX:<nama karakter>`) di halaman aplikasi.

## Perintah
```bash
docker compose up -d                       # postgres + whisper + voicevox
cd backend && go run ./cmd/api             # API di :8080
cd backend && sqlc generate                # setelah mengubah db/queries
cd backend && go test ./...
cd frontend && npm run dev                 # Vite di :5173
```

## Cara kerja per sesi (hemat token)
- Satu sesi = satu fase dari roadmap. Jangan lompat fase.
- Di akhir sesi, update bagian **Status** di bawah.
- Kalau ada error, mulai dari pesan error + file terkait, jangan baca seluruh project.

## Status
- Fase sekarang: **1 — Prototipe speech** (fase 0 selesai; tools: Go 1.23.3, Node 22, ffmpeg 9.1)
- Selesai: struktur monorepo + `git init`, `docker-compose.yml` (postgres :5432, whisper :8081, voicevox :50021), `.env.example`, `.gitignore`
- Selesai juga: ketiga container jalan; tes curl whisper OK (`今日はいい天気ですね` → `今日は良い天気ですね`).
- Fase 1 (backend selesai, dites): Gin + `GET /health`, `POST /api/speech/transcribe` (multipart `audio` → ffmpeg → whisper → `{text, duration, segments}`), CORS manual ke `FRONTEND_URL`. Module `github.com/rizeenf/japan-speaking-practice/backend`, Gin v1.12 (go 1.25 toolchain auto). README dibuat.
- Frontend fase 1: Vite + React 19 + TS, `useRecorder` (MediaRecorder, auto-stop 30 dtk), `Recorder`, `TranscribePage` (5 kalimat contoh hardcode), `api/client.ts` (`VITE_API_URL`). Router & TanStack Query belum dipasang (rencana fase 3).
- Tes rekam mic di browser OK, tapi harus bicara sangat jelas supaya terdeteksi benar.
- Pembersihan audio di `speech/ffmpeg.go` (`cleanFilter`: highpass/lowpass, afftdn, dynaudnorm, trim hening awal/akhir). Urutan penting: dynaudnorm sebelum silenceremove, kalau tidak ね di akhir terpotong (sudah dites dengan audio sintetis berisik). `ConvertToWAVRaw` tersedia untuk perbandingan.
- Uji 10 kalimat: `go run ./cmd/evalwhisper` (rekaman di `backend/testdata/eval/01.*…10.*`, di-gitignore). Kalimat sama dengan `frontend/src/features/practice/evalSentences.ts`. Halaman app punya tombol "Simpan rekaman".
- Baseline VOICEVOX (suara ideal): bunyi benar 10/10 tanpa filter, 9/10 dengan filter (09: 病院 → 両院, filter memperburuk audio yang sudah bersih). Latensi ~10 dtk/kalimat.
- Temuan untuk normalisasi fase 2: を ditulis お (切ってお), angka ditulis digit (2冊), kanji vs kana (一杯/いっぱい). Bunyinya benar, jadi scoring harus menyamakan ヲ→オ, digit → bacaan, dan bandingkan di level kana.
- Sisa fase 1: Rizki rekam 10 kalimat dengan mic → jalankan evalwhisper → putuskan filter dipakai/tidak dan perlu `medium` atau tidak. Latensi transkripsi ~10 detik untuk 2 detik audio (CPU, model small); pantau.
- Catatan:
  - Model whisper diunduh manual ke `./models/ggml-small.bin` (tidak di-commit).
  - whisper.cpp server menganggap WAV 16 kHz; sample rate lain terbaca salah → wajib konversi ffmpeg dulu.
  - Whisper bisa menulis kanji berbeda (いい → 良い = よい). Scoring perlu toleran varian bacaan/penulisan (fase 2).
  - Teks Jepang dari Git Bash ke curl rusak encoding-nya; pakai URL-encoded.
