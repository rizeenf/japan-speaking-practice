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

// ReazonClient memanggil server ReazonSpeech k2 v2 (services/reazon).
// Kontraknya: POST /inference, multipart "file", respons JSON Transcript.
type ReazonClient struct {
	baseURL string
	http    *http.Client
}

var _ Transcriber = (*ReazonClient)(nil)

func NewReazonClient(baseURL string) *ReazonClient {
	return &ReazonClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

// Transcribe mengirim WAV 16 kHz mono. Hasilnya tanpa tanda baca dan
// punya timestamp per token (biasanya 1 karakter).
//
// Sengaja TIDAK mengirim kalimat target sebagai hotword, supaya
// transkrip tidak bias ke jawaban yang benar.
func (c *ReazonClient) Transcribe(ctx context.Context, wavPath string) (Transcript, error) {
	var t Transcript
	if err := postWAV(ctx, c.http, c.baseURL+"/inference", wavPath, &t); err != nil {
		return Transcript{}, fmt.Errorf("reazon: %w", err)
	}
	t.Text = strings.TrimSpace(t.Text)
	return t, nil
}

// postWAV mengirim WAV sebagai multipart field "file" ke url, lalu
// men-decode respons JSON ke out.
func postWAV(ctx context.Context, hc *http.Client, url, wavPath string, out any) error {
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
