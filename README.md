# Japanese Speaking Practice

Web app latihan berbicara bahasa Jepang. User membaca atau menirukan kalimat, lalu sistem mentranskripsi ucapannya dan memberi skor (akurasi, kelengkapan, kelancaran) sampai ke level mora. Dilengkapi XP, level, streak, daily drill, mode shadowing, dan placement test N5–N1.

Semua komponen gratis dan bisa dijalankan lokal, tanpa layanan berbayar.

## Status

Sudah jalan:
- Rekam di browser, lalu dapat skor per mora (benar / salah / terlewat).
- Akun (daftar, masuk, keluar).
- Riwayat latihan bagi user yang login. Tamu tetap bisa berlatih, tapi skornya tidak disimpan.
- Materi latihan dari database (N5–N1: kalimat, kata, pasangan minimal; 155 materi) dengan furigana dan contoh suara VOICEVOX.
- XP, level, coin, streak (bisa ditambal), badge, dan daily drill per level.
- Shadowing: dengar contoh lalu ulangi (atau bicara bersamaan), kecepatan 0.75x / 1x, bandingkan rekamanmu dengan contoh.
- Placement test (N5 → N1) untuk menentukan level awal; wajib bagi user baru.
- Image Docker production (frontend + API dalam satu container), lihat *Menjalankan versi production*.

Belum: hosting publik (VPS + HTTPS).

## Stack

- **Frontend:** React 19, Vite, TypeScript, React Router, TanStack Query
- **Backend:** Go, Gin
- **Database:** PostgreSQL (pgx, sqlc, golang-migrate)
- **Auth:** JWT access token + refresh token di cookie httpOnly, password bcrypt
- **Speech-to-text:** [ReazonSpeech](https://research.reazon.jp/projects/ReazonSpeech/) k2 v2 lewat [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx) (default). [whisper.cpp](https://github.com/ggml-org/whisper.cpp) `small` tersedia sebagai pembanding.
- **Text-to-speech:** [VOICEVOX Engine](https://github.com/VOICEVOX/voicevox_engine)
- **Audio:** ffmpeg (konversi ke WAV 16 kHz mono + filter pembersih)
- **Teks ke kana:** [kagome](https://github.com/ikawaha/kagome)

## Prasyarat

- Go 1.26+ (versi lebih lama mengunduh toolchain 1.26 otomatis)
- Node.js 22+
- Docker dan Docker Compose
- ffmpeg di PATH
- Opsional, hanya kalau mengubah query atau migrasi: [sqlc](https://sqlc.dev) dan [migrate](https://github.com/golang-migrate/migrate)

  ```bash
  go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
  go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@latest
  ```

  Tanpa install, sqlc juga bisa dijalankan lewat Docker dari folder `backend`: `docker run --rm -v "$PWD":/src -w /src sqlc/sqlc:1.31.1 generate`.

## Menjalankan lokal

1. **Unduh model ASR** ke folder `models/` (tidak di-commit).

   ReazonSpeech (wajib). Kalau URL berubah, cek halaman *pretrained models* sherpa-onnx; container butuh empat file di bawah ini:

   ```bash
   curl -L -o reazon.tar.bz2 https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/sherpa-onnx-zipformer-ja-reazonspeech-2024-08-01.tar.bz2
   tar xjf reazon.tar.bz2
   mkdir -p models/reazonspeech-k2-v2
   cp sherpa-onnx-zipformer-ja-reazonspeech-2024-08-01/{encoder-epoch-99-avg-1.int8.onnx,decoder-epoch-99-avg-1.onnx,joiner-epoch-99-avg-1.int8.onnx,tokens.txt} models/reazonspeech-k2-v2/
   ```

   Whisper (sekitar 466 MB, opsional, hanya untuk pembanding):

   ```bash
   curl -L -o models/ggml-small.bin https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.bin
   ```

2. **Opsional:** salin `.env.example` ke `.env` untuk mengganti password atau model yang dipakai Docker Compose. Backend tidak membaca `.env`; variabelnya di-export di shell (lihat *Environment variable*).

3. **Jalankan layanan pendukung:**

   ```bash
   docker compose up -d postgres reazon voicevox
   # whisper hanya kalau dibutuhkan: docker compose up -d whisper
   ```

   | Layanan   | Port host | Keterangan |
   |-----------|-----------|------------|
   | Postgres  | 5433      | Bukan 5432, supaya tidak bentrok dengan PostgreSQL yang terpasang di host |
   | ReazonSpeech | 8082   | Model dimuat sekitar 10 detik saat container start |
   | Whisper   | 8081      | Opsional |
   | VOICEVOX  | 50021     | |

4. **Jalankan API:**

   ```bash
   cd backend
   go run ./cmd/api
   ```

   API berjalan di `http://localhost:8080`. Migrasi database dijalankan otomatis saat start.

5. **Isi materi** (sekali, atau setiap kali `db/seed/materials.json` diubah):

   ```bash
   cd backend
   go run ./cmd/seed            # butuh postgres + voicevox
   go run ./cmd/seed -no-audio  # tanpa VOICEVOX; frontend memakai suara browser
   ```

   Seeder mengisi kana otomatis dan membuat audio WAV di `backend/storage/audio/`. Aman dijalankan berulang (materi dicocokkan dari jenis + teks). `-force-audio` membuat ulang semua audio.

6. **Jalankan frontend:**

   ```bash
   cd frontend
   npm install
   npm run dev
   ```

   Buka `http://localhost:5173` dan izinkan akses mikrofon. URL API bisa diganti lewat `VITE_API_URL` (lihat `frontend/.env.example`).

## Endpoint

| Method | Path | Auth | Keterangan |
|--------|------|------|------------|
| GET  | `/health` | - | Cek API hidup |
| POST | `/api/auth/register` | - | `{email, password, display_name}` → access token + user, set cookie refresh |
| POST | `/api/auth/login` | - | `{email, password}` → access token + user, set cookie refresh |
| POST | `/api/auth/refresh` | cookie | Tukar refresh token dengan access token baru (refresh token dirotasi) |
| POST | `/api/auth/logout` | cookie | Cabut refresh token |
| GET  | `/api/me` | wajib | Profil (termasuk `jlpt_level` hasil placement, `null` = belum) + statistik |
| POST | `/api/practice/score` | - | Multipart `audio` + `material_id` (atau `target` untuk kalimat bebas) → transkrip + skor. Tidak disimpan (tamu) |
| POST | `/api/practice/attempts` | wajib | Form sama dengan `/score`; skor disimpan + XP, coin, streak, drill (`reward`, `drill`, `new_best`) |
| GET  | `/api/practice/attempts` | wajib | 20 attempt terbaru |
| GET  | `/api/practice/best` | wajib | Skor terbaik + jumlah attempt per materi |
| GET  | `/api/practice/stats` | wajib | Ringkasan 7 hari terakhir |
| GET  | `/api/progress` | wajib | XP, level, coin, streak, badge |
| POST | `/api/progress/repair-streak` | wajib | Tambal streak bolong 1 hari dengan coin |
| GET  | `/api/drills/today?level=5` | wajib | Daily drill hari ini (5 kalimat, sama untuk semua user di level itu) |
| POST | `/api/placement` | wajib | Mulai placement test (2 kalimat acak per level, N5 → N1) |
| GET  | `/api/placement/latest` | wajib | Tes terakhir; 404 kalau belum pernah |
| POST | `/api/placement/:id/answers` | wajib | Multipart `audio` + `material_id` → skor soal (tanpa XP) |
| POST | `/api/placement/:id/finish` | wajib | Hitung level (lulus = rata-rata ≥ 70, berurutan dari N5) dan simpan ke user |
| GET  | `/api/materials?level=5&kind=sentence` | - | Daftar materi (filter opsional). `kind`: `sentence`, `word`, `minimal_pair` |
| GET  | `/api/materials/:id` | - | Satu materi |
| GET  | `/audio/:file` | - | Audio contoh VOICEVOX (`audio_url` di respons materi) |
| POST | `/api/speech/transcribe` | - | Multipart `audio` → transkrip mentah + timestamp |

Access token dikirim sebagai header `Authorization: Bearer <token>`. Batas upload audio 10 MB.

Contoh skor (kalimat target ditulis ke file dulu, karena teks Jepang lewat argumen curl di Git Bash bisa rusak):

```bash
printf '今日はいい天気ですね' > target.txt
curl -F "audio=@rekaman.webm" -F "target=<target.txt" http://localhost:8080/api/practice/score
```

```json
{
  "transcript": "今日はいい天気ですね",
  "duration": 1.82,
  "accuracy": 100,
  "completeness": 100,
  "fluency": 100,
  "total": 100,
  "target_kana": "...",
  "heard_kana": "...",
  "morae": [{ "mora": "...", "status": "ok" }],
  "extra": 0
}
```

`status` per mora: `ok`, `wrong` (ada field `heard`), atau `missing`. `POST /api/practice/attempts` mengembalikan field yang sama plus `attempt_id`, `prev_best`, `new_best`, `reward`, dan `drill`.

## Environment variable (backend)

| Nama | Default | Keterangan |
|------|---------|------------|
| `PORT` | `8080` | |
| `DATABASE_URL` | `postgres://app:app@localhost:5433/japanese_speaking?sslmode=disable` | |
| `JWT_SECRET` | kosong | Wajib di production, minimal 32 karakter (`openssl rand -base64 48`). Kalau kosong di dev, API memakai secret acak per proses |
| `COOKIE_SECURE` | `false` | `true` kalau API dilayani lewat HTTPS |
| `FRONTEND_URL` | `http://localhost:5173` | Origin yang diizinkan CORS |
| `STT_ENGINE` | `reazon` | `reazon` atau `whisper` |
| `REAZON_URL` | `http://localhost:8082` | |
| `WHISPER_URL` | `http://localhost:8081` | |
| `VOICEVOX_URL` | `http://localhost:50021` | Dipakai `cmd/seed` |
| `VOICEVOX_SPEAKER` | `9` | ID gaya suara (波音リツ). Kalau diganti, ubah juga kredit di `frontend/src/features/practice/voicevox.ts` |
| `AUDIO_DIR` | `storage/audio` | Folder audio materi, relatif ke `backend/` |
| `STATIC_DIR` | kosong | Folder build frontend yang ikut dilayani API (diisi di image Docker). Kosong = dev, frontend dari Vite |

Backend membaca environment variable dari shell, bukan dari file `.env`. `.env.example` hanya contoh nilai.

## Mengganti suara VOICEVOX

Audio contoh dibuat sekali oleh `cmd/seed` lalu disimpan sebagai file WAV (`storage/audio/<id_materi>.wav`). Jadi mengganti speaker berarti **membuat ulang file audionya**. API dan frontend tidak perlu diubah selain teks kredit.

### 1. Pastikan VOICEVOX jalan

```bash
docker compose up -d voicevox
curl -s http://localhost:50021/version
```

### 2. Cari ID gaya suara

Satu karakter punya beberapa gaya (ノーマル, あまあま, ...), dan **tiap gaya punya ID sendiri**. Yang dipakai `VOICEVOX_SPEAKER` adalah ID gaya, bukan ID karakter.

```bash
curl -s http://localhost:50021/speakers > speakers.json
```

Buka `speakers.json`. Strukturnya kira-kira:

```json
[
  {
    "name": "ずんだもん",
    "styles": [
      { "name": "ノーマル", "id": 3 },
      { "name": "あまあま", "id": 1 }
    ]
  }
]
```

Kalau ada `jq`, daftar ringkasnya bisa dicetak dengan:

```bash
curl -s http://localhost:50021/speakers | jq -r '.[] | .name as $n | .styles[] | "\(.id)\t\($n) (\(.name))"'
```

Daftar dan ID bisa berbeda antar versi engine, jadi selalu cek dari engine yang sedang jalan.

### 3. Coba dengar dulu (opsional)

```bash
# Kalimat harus URL-encoded (teks Jepang dari Git Bash rusak kalau ditulis langsung).
# %E3%81%93%E3%82%93%E3%81%AB%E3%81%A1%E3%81%AF = こんにちは
ID=2
curl -s -X POST "http://localhost:50021/audio_query?speaker=$ID&text=%E3%81%93%E3%82%93%E3%81%AB%E3%81%A1%E3%81%AF" > query.json
curl -s -X POST "http://localhost:50021/synthesis?speaker=$ID" -H "Content-Type: application/json" -d @query.json > sample.wav
```

Putar `sample.wav`. Ulangi dengan ID lain sampai cocok.

### 4. Cek ketentuan pemakaian karakter

Tiap karakter VOICEVOX punya ketentuan sendiri (format kredit, boleh/tidaknya dipakai komersial, dll.). Bacalah di halaman karakter masing-masing di [voicevox.hiroshiba.jp](https://voicevox.hiroshiba.jp/) sebelum memakainya. Format kredit di aplikasi ini: `VOICEVOX:<nama karakter>`.

### 5. Generate ulang semua audio

```bash
cd backend
VOICEVOX_SPEAKER=2 go run ./cmd/seed -force-audio
```

`-force-audio` wajib: tanpa flag ini seeder melewati materi yang sudah punya audio. Kalau sebagian gagal (misalnya VOICEVOX belum siap), jalankan ulang perintah yang sama.

Supaya pilihan speaker tidak hilang saat seeder dijalankan lagi nanti, set variabelnya permanen. Di Git Bash, tambahkan `export VOICEVOX_SPEAKER=2` ke `~/.bashrc`. Di PowerShell: `[Environment]::SetEnvironmentVariable('VOICEVOX_SPEAKER', '2', 'User')`, lalu buka terminal baru.

### 6. Ubah kredit di frontend

Edit konstanta `VOICEVOX_CREDIT` di `frontend/src/features/practice/voicevox.ts` (dipakai halaman Latihan, Shadowing, Drill, dan Tentang), misalnya:

```ts
export const VOICEVOX_CREDIT = 'VOICEVOX:四国めたん'
```

Ubah juga bagian **Kredit** di README ini. Untuk versi Docker, jalankan seeder di container (`docker compose --profile prod run --rm -e VOICEVOX_SPEAKER=2 app seed -force-audio`) lalu build ulang image supaya kredit baru ikut.

### 7. Cek hasilnya

Browser bisa menyimpan cache file WAV lama karena namanya tetap sama. Setelah generate ulang, lakukan hard reload (`Ctrl+Shift+R`) di halaman latihan, lalu putar contoh suara.

## Menjalankan versi production (Docker)

Frontend dibangun statis dan dilayani oleh API di origin yang sama, jadi cukup satu port.

```bash
# 1. Isi .env (salin dari .env.example). Minimal: JWT_SECRET
openssl rand -base64 48          # tempel hasilnya ke JWT_SECRET=

# 2. Build image + nyalakan postgres, reazon, voicevox, app
docker compose --profile prod up -d --build

# 3. Sekali saja (atau setelah materi berubah): isi materi + audio ke volume
docker compose --profile prod run --rm app seed

# 4. Buka http://localhost:8000 (ganti lewat APP_PORT)
```

- Migrasi database jalan otomatis saat `app` start.
- Audio materi disimpan di volume Docker `audio`, terpisah dari `backend/storage/audio` milik dev.
- VOICEVOX hanya dibutuhkan saat seeding; setelahnya boleh dimatikan (`docker compose stop voicevox`) untuk menghemat ~550 MB RAM.
- RAM saat jalan (diukur lokal): app ~160 MB, reazon ~600 MB, postgres ~30 MB. Model reazon tetap diunduh manual ke `./models/`.
- Untuk VPS: pasang reverse proxy HTTPS (misal Caddy) di depan port app, lalu set `COOKIE_SECURE=true` dan `APP_URL=https://domainmu`. Dengan `COOKIE_SECURE=true`, API menolak start kalau `JWT_SECRET` kosong atau kurang dari 32 karakter.

## Pengembangan

```bash
cd backend && go test ./...          # test backend
cd backend && sqlc generate          # setelah mengubah db/queries atau db/migrations
cd backend && go run ./cmd/evalstt -v  # evaluasi engine ASR (rekaman di testdata/eval/, tidak di-commit)
cd frontend && npm run lint && npm run build
```

Migrasi baru ditaruh di `backend/db/migrations/` dengan format `NNNNNN_nama.up.sql` / `.down.sql`. API akan menerapkannya otomatis saat start.

## Kredit

Audio contoh dibuat dengan VOICEVOX (VOICEVOX:波音リツ). Kredit dicantumkan di halaman latihan dan halaman Tentang (`/about`).
