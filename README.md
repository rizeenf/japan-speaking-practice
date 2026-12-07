# Japanese Speaking Practice

Web app latihan berbicara bahasa Jepang. User membaca atau menirukan kalimat, lalu sistem mentranskripsi ucapannya dan memberi skor (akurasi, kelengkapan, kelancaran). Ada XP, level, streak, daily drill, mode shadowing, dan placement test N5–N1.

Semua komponen gratis dan bisa dijalankan lokal, tanpa layanan berbayar.

## Stack

- **Frontend:** React, Vite, TypeScript, React Router, TanStack Query
- **Backend:** Go, Gin
- **Database:** PostgreSQL (pgx, sqlc, golang-migrate)
- **Speech-to-text:** [whisper.cpp](https://github.com/ggml-org/whisper.cpp) server, model `small`
- **Text-to-speech:** [VOICEVOX Engine](https://github.com/VOICEVOX/voicevox_engine)
- **Audio:** ffmpeg (konversi ke WAV 16 kHz mono)
- **Teks ke kana:** [kagome](https://github.com/ikawaha/kagome)

## Prasyarat

- Go 1.25+ (versi lebih lama akan mengunduh toolchain 1.25 otomatis)
- Node.js 22+
- Docker dan Docker Compose
- ffmpeg di PATH

## Menjalankan lokal

1. Unduh model Whisper (sekitar 466 MB) ke folder `models/`:

   ```bash
   curl -L -o models/ggml-small.bin https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.bin
   ```

2. Opsional: salin `.env.example` ke `.env` untuk mengganti password atau model.

3. Jalankan layanan pendukung:

   ```bash
   docker compose up -d
   ```

   | Layanan  | Port  |
   |----------|-------|
   | Postgres | 5432  |
   | Whisper  | 8081  |
   | VOICEVOX | 50021 |

4. Jalankan API:

   ```bash
   cd backend
   go run ./cmd/api
   ```

   API berjalan di `http://localhost:8080`.

5. Jalankan frontend:

   ```bash
   cd frontend
   npm install
   npm run dev
   ```

   Buka `http://localhost:5173`, izinkan akses mikrofon, lalu rekam. URL API bisa diganti lewat `VITE_API_URL` (lihat `frontend/.env.example`).

## Endpoint

| Method | Path                     | Keterangan |
|--------|--------------------------|------------|
| GET    | `/health`                | Cek API hidup |
| POST   | `/api/speech/transcribe` | Upload audio (multipart, field `audio`, maks 10 MB) → transkrip + timestamp |

Contoh:

```bash
curl -F "audio=@rekaman.webm" http://localhost:8080/api/speech/transcribe
```

```json
{
  "text": "今日は良い天気ですね",
  "duration": 1.82,
  "segments": [{ "text": "今日は良い天気ですね", "start": 0, "end": 1.82 }]
}
```

## Environment variable (backend)

| Nama           | Default                  |
|----------------|--------------------------|
| `PORT`         | `8080`                   |
| `WHISPER_URL`  | `http://localhost:8081`  |
| `FRONTEND_URL` | `http://localhost:5173`  |

## Kredit

Audio contoh dibuat dengan VOICEVOX. Kredit karakter (`VOICEVOX:<nama karakter>`) dicantumkan di halaman aplikasi.
