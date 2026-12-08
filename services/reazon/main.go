// Command reazon adalah server HTTP kecil untuk ReazonSpeech k2 v2
// (sherpa-onnx). Kontraknya meniru whisper.cpp server supaya backend
// cukup punya client tipis:
//
//	POST /inference   multipart field "file" (WAV 16 kHz mono)
//	→ {"text": "...", "duration": 1.8, "tokens": [{"text","start","end"}]}
//
// Module ini sengaja terpisah dari backend: sherpa-onnx memakai cgo
// (memanggil library C/C++ dari Go), jadi hanya di-build di container
// Linux. Backend di Windows tetap bisa `go build ./...` tanpa compiler C.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/v2/sherpa_onnx"
)

const maxUploadBytes = 10 << 20

type token struct {
	Text  string  `json:"text"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

type response struct {
	Text     string  `json:"text"`
	Duration float64 `json:"duration"`
	Tokens   []token `json:"tokens"`
}

type server struct {
	recognizer *sherpa.OfflineRecognizer

	// Mutex: hanya satu decode dalam satu waktu. Dokumentasi sherpa-onnx
	// tidak menjamin recognizer aman dipakai paralel, dan di CPU dev
	// paralel juga tidak membuat lebih cepat. sync.Mutex adalah kunci:
	// goroutine (tiap request HTTP jalan di goroutine sendiri) yang
	// memanggil Lock() menunggu sampai pemegang sebelumnya Unlock().
	mu sync.Mutex
}

func main() {
	modelDir := getEnv("MODEL_DIR", "/models/reazonspeech-k2-v2")
	threads, err := strconv.Atoi(getEnv("NUM_THREADS", "4"))
	if err != nil {
		log.Fatalf("NUM_THREADS tidak valid: %v", err)
	}

	cfg := sherpa.OfflineRecognizerConfig{}
	cfg.FeatConfig.SampleRate = 16000
	cfg.FeatConfig.FeatureDim = 80
	cfg.ModelConfig.Transducer.Encoder = filepath.Join(modelDir, "encoder-epoch-99-avg-1.int8.onnx")
	cfg.ModelConfig.Transducer.Decoder = filepath.Join(modelDir, "decoder-epoch-99-avg-1.onnx") // tidak ada versi int8
	cfg.ModelConfig.Transducer.Joiner = filepath.Join(modelDir, "joiner-epoch-99-avg-1.int8.onnx")
	cfg.ModelConfig.Tokens = filepath.Join(modelDir, "tokens.txt")
	cfg.ModelConfig.NumThreads = threads
	cfg.ModelConfig.Provider = "cpu"
	cfg.DecodingMethod = "greedy_search"

	for _, f := range []string{cfg.ModelConfig.Transducer.Encoder, cfg.ModelConfig.Transducer.Decoder,
		cfg.ModelConfig.Transducer.Joiner, cfg.ModelConfig.Tokens} {
		if _, err := os.Stat(f); err != nil {
			log.Fatalf("file model tidak ada: %s (unduh model ke ./models, lihat README)", f)
		}
	}

	start := time.Now()
	rec := sherpa.NewOfflineRecognizer(&cfg)
	if rec == nil {
		log.Fatal("gagal memuat model sherpa-onnx")
	}
	defer sherpa.DeleteOfflineRecognizer(rec)
	log.Printf("model dimuat dalam %v (sherpa-onnx %s)", time.Since(start).Round(time.Millisecond), sherpa.GetVersion())

	s := &server{recognizer: rec}
	mux := http.NewServeMux()
	// Pola "METHOD /path" didukung ServeMux sejak Go 1.22.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /inference", s.inference)

	addr := ":" + getEnv("PORT", "8080")
	log.Printf("reazon server di %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func (s *server) inference(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "field 'file' wajib diisi")
		return
	}
	defer file.Close()

	// sherpa.ReadWave membaca dari path, jadi simpan dulu ke file sementara.
	tmp, err := os.CreateTemp("", "reazon-*.wav")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal membuat file sementara")
		return
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, file); err != nil {
		tmp.Close()
		writeError(w, http.StatusBadRequest, "gagal membaca upload")
		return
	}
	tmp.Close()

	res, err := s.transcribe(tmp.Name())
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) transcribe(wavPath string) (response, error) {
	wave := sherpa.ReadWave(wavPath)
	if wave == nil {
		return response{}, fmt.Errorf("bukan file WAV yang valid")
	}
	duration := float64(len(wave.Samples)) / float64(wave.SampleRate)
	if len(wave.Samples) == 0 {
		// AcceptWaveform mengakses samples[0], jadi audio kosong harus
		// ditangani di sini supaya tidak panic.
		return response{Duration: 0, Tokens: []token{}}, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	stream := sherpa.NewOfflineStream(s.recognizer)
	defer sherpa.DeleteOfflineStream(stream)
	stream.AcceptWaveform(wave.SampleRate, wave.Samples)
	s.recognizer.Decode(stream)
	result := stream.GetResult()

	tokens := make([]token, 0, len(result.Tokens))
	for i, t := range result.Tokens {
		tok := token{Text: t}
		if i < len(result.Timestamps) {
			tok.Start = round2(result.Timestamps[i])
			tok.End = tok.Start
		}
		if i < len(result.Durations) {
			tok.End = round2(result.Timestamps[i] + result.Durations[i])
		}
		tokens = append(tokens, tok)
	}
	return response{Text: result.Text, Duration: duration, Tokens: tokens}, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// round2 membulatkan ke 0,01 detik. float32 → float64 menghasilkan angka
// seperti 0.1599999964, yang mengganggu dibaca di JSON.
func round2(x float32) float64 {
	return math.Round(float64(x)*100) / 100
}
