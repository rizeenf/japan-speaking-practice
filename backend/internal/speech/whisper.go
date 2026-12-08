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

// WhisperClient memanggil whisper.cpp server lewat HTTP.
type WhisperClient struct {
	baseURL string
	http    *http.Client
}

// Cek saat compile bahwa *WhisperClient memenuhi Transcriber. Kalau
// signature Transcribe berubah, build langsung gagal di sini.
var _ Transcriber = (*WhisperClient)(nil)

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
	fields := map[string]string{
		"language":        "ja",
		"response_format": "verbose_json",
		"temperature":     "0",
	}
	// Decode ke struct khusus respons whisper, lalu salin ke Transcript.
	// Field lain di JSON whisper (tokens, dll) diabaikan encoding/json.
	var wr struct {
		Text     string    `json:"text"`
		Duration float64   `json:"duration"`
		Segments []Segment `json:"segments"`
	}
	if err := postWAV(ctx, c.http, c.baseURL+"/inference", wavPath, fields, &wr); err != nil {
		return Transcript{}, fmt.Errorf("whisper: %w", err)
	}

	t := Transcript{Text: strings.TrimSpace(wr.Text), Duration: wr.Duration, Segments: wr.Segments}
	for i := range t.Segments {
		t.Segments[i].Text = strings.TrimSpace(t.Segments[i].Text)
	}
	return t, nil
}

// postWAV mengirim WAV sebagai multipart field "file" (plus field teks
// tambahan) ke url, lalu men-decode respons JSON ke out.
// Dipakai bersama oleh client whisper dan reazon.
func postWAV(ctx context.Context, hc *http.Client, url, wavPath string, fields map[string]string, out any) error {
	f, err := os.Open(wavPath)
	if err != nil {
		return fmt.Errorf("buka wav: %w", err)
	}
	defer f.Close() // defer: dijalankan saat fungsi selesai, apa pun jalurnya

	// Susun body multipart/form-data di memori.
	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	part, err := w.CreateFormFile("file", filepath.Base(wavPath))
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, f); err != nil {
		return fmt.Errorf("salin wav: %w", err)
	}
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil { // Close menulis boundary penutup
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("status %d: %s", resp.StatusCode, msg)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return nil
}
