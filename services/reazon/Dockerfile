# Tahap 1: build dengan cgo (butuh gcc, sudah ada di image golang Debian).
FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=1 go build -o /out/reazon . \
    # Library .so sherpa-onnx + onnxruntime ikut di module Go; salin ke /out/lib
    && mkdir -p /out/lib \
    # Folder lib per arsitektur: x86_64 (Windows/Linux) atau aarch64 (Mac Apple Silicon)
    && cp "$(go list -m -f '{{.Dir}}' github.com/k2-fsa/sherpa-onnx-go-linux/v2)"/lib/"$(uname -m)"-unknown-linux-gnu/*.so /out/lib/

# Tahap 2: image runtime kecil, cukup binary + .so.
FROM debian:bookworm-slim
WORKDIR /app
COPY --from=build /out/reazon /app/reazon
COPY --from=build /out/lib /app/lib
# rpath dari tahap build menunjuk ke module cache yang tidak ada di sini,
# jadi beri tahu loader lokasi .so lewat LD_LIBRARY_PATH.
ENV LD_LIBRARY_PATH=/app/lib
ENV PORT=8080 MODEL_DIR=/models/reazonspeech-k2-v2 NUM_THREADS=4
EXPOSE 8080
CMD ["/app/reazon"]
