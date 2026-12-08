package speech

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// ReazonClient memanggil server ReazonSpeech k2 v2 (services/reazon).
// Kontraknya sama dengan whisper: POST /inference, multipart "file".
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
func (c *ReazonClient) Transcribe(ctx context.Context, wavPath string) (Transcript, error) {
	var t Transcript
	if err := postWAV(ctx, c.http, c.baseURL+"/inference", wavPath, nil, &t); err != nil {
		return Transcript{}, fmt.Errorf("reazon: %w", err)
	}
	t.Text = strings.TrimSpace(t.Text)
	return t, nil
}
