# Image production: frontend (build statis) + API Go + seeder dalam satu image.
# API melayani frontend di origin yang sama, jadi tidak perlu CORS/cookie lintas domain.
#   docker compose --profile prod up -d --build

# Tahap 1: build frontend. VITE_API_URL kosong = request ke origin yang sama.
FROM node:22-alpine AS web
WORKDIR /web
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
ENV VITE_API_URL=""
RUN npm run build

# Tahap 2: build binary Go. Tanpa cgo (kagome & pgx murni Go) → binary statis.
# Image Go ≥ 1.26 karena go.mod.
FROM golang:1.26-bookworm AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

# Tahap 3: runtime. ffmpeg wajib (konversi rekaman ke WAV 16 kHz).
FROM debian:bookworm-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends ffmpeg ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --system --uid 10001 app \
 && mkdir -p /app/storage/audio && chown app /app/storage/audio
WORKDIR /app
COPY --from=api /out/api /out/seed /usr/local/bin/
COPY backend/db/seed ./db/seed
COPY --from=web /web/dist ./web
ENV PORT=8080 \
    STATIC_DIR=/app/web \
    AUDIO_DIR=/app/storage/audio \
    GIN_MODE=release
USER app
EXPOSE 8080
CMD ["api"]
