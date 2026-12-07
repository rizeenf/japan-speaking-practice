package speech

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Segment adalah potongan transkrip dengan timestamp (detik).
// Tag `json:"..."` memberi tahu encoding/json nama field di JSON.
type Segment struct {
	Text  string  `json:"text"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// Transcript adalah hasil transkripsi yang kita pakai di aplikasi.
type Transcript struct {
	Text     string    `json:"text"`
	Duration float64   `json:"duration"`
	Segments []Segment `json:"segments"`
}

// WhisperClient memanggil whisper.cpp server lewat HTTP.
type WhisperClient struct {
	baseURL string
	http    *http.Client
}

func NewWhisperClient(baseURL string) *WhisperClient {
	return &WhisperClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

// Transcribe mengirim file WAV (16 kHz mono) ke endpoint /inference.
//
// Sengaja TIDAK mengirim kalimat target sebagai prompt, supaya
// transkrip tidak bias ke jawaban yang benar.
func (c *WhisperClient) Transcribe(ctx context.Context, wavPath string) (Transcript, error) {
	f, err := os.Open(wavPath)
	if err != nil {
		return Transcript{}, fmt.Errorf("buka wav: %w", err)
	}
	defer f.Close() // defer: dijalankan saat fungsi selesai, apa pun jalurnya

	// Susun body multipart/form-data di memori.
	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	part, err := w.CreateFormFile("file", filepath.Base(wavPath))
	if err != nil {
		return Transcript{}, err
	}
	if _, err := io.Copy(part, f); err != nil {
		return Transcript{}, fmt.Errorf("salin wav: %w", err)
	}
	fields := map[string]string{
		"language":        "ja",
		"response_format": "verbose_json",
		"temperature":     "0",
	}
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			return Transcript{}, err
		}
	}
	if err := w.Close(); err != nil { // Close menulis boundary penutup
		return Transcript{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/inference", &body)
	if err != nil {
		return Transcript{}, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := c.http.Do(req)
	if err != nil {
		return Transcript{}, fmt.Errorf("request whisper: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return Transcript{}, fmt.Errorf("whisper status %d: %s", resp.StatusCode, msg)
	}

	var t Transcript
	if err := json.NewDecoder(resp.Body).Decode(&t); err != nil {
		return Transcript{}, fmt.Errorf("decode whisper: %w", err)
	}

	t.Text = strings.TrimSpace(t.Text)
	for i := range t.Segments {
		t.Segments[i].Text = strings.TrimSpace(t.Segments[i].Text)
	}
	return t, nil
}
