package speech

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// VoicevoxClient memanggil VOICEVOX Engine untuk membuat audio contoh
// (shadowing). Dipakai seeder, bukan saat request user.
type VoicevoxClient struct {
	baseURL string
	speaker int // ID gaya suara, lihat GET /speakers di engine
	http    *http.Client
}

func NewVoicevoxClient(baseURL string, speaker int) *VoicevoxClient {
	return &VoicevoxClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		speaker: speaker,
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

// Synthesize mengubah teks menjadi WAV (24 kHz mono, format bawaan VOICEVOX).
// VOICEVOX butuh dua langkah:
//  1. POST /audio_query?text=...  → JSON "query" (aksen, mora, kecepatan)
//  2. POST /synthesis  dengan body JSON tadi → bytes WAV
//
// JSON query tidak perlu kita decode: cukup diteruskan apa adanya.
func (c *VoicevoxClient) Synthesize(ctx context.Context, text string) ([]byte, error) {
	sp := strconv.Itoa(c.speaker)

	q := url.Values{"text": {text}, "speaker": {sp}}
	query, err := c.post(ctx, "/audio_query?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("voicevox audio_query: %w", err)
	}

	wav, err := c.post(ctx, "/synthesis?speaker="+sp, query)
	if err != nil {
		return nil, fmt.Errorf("voicevox synthesis: %w", err)
	}
	return wav, nil
}

// post mengirim body JSON (boleh nil) dan mengembalikan body respons.
func (c *VoicevoxClient) post(ctx context.Context, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, truncate(string(data), 200))
	}
	return data, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
