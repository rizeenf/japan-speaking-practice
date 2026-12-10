package speech

import (
	"bytes"
	"context"
	"encoding/json"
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
// Di antara dua langkah itu, jeda hening awal/akhir diperpanjang (lihat
// withSilence).
func (c *VoicevoxClient) Synthesize(ctx context.Context, text string) ([]byte, error) {
	sp := strconv.Itoa(c.speaker)

	q := url.Values{"text": {text}, "speaker": {sp}}
	query, err := c.post(ctx, "/audio_query?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("voicevox audio_query: %w", err)
	}
	if query, err = withSilence(query, silenceSeconds); err != nil {
		return nil, fmt.Errorf("voicevox audio_query: %w", err)
	}

	wav, err := c.post(ctx, "/synthesis?speaker="+sp, query)
	if err != nil {
		return nil, fmt.Errorf("voicevox synthesis: %w", err)
	}
	return wav, nil
}

// silenceSeconds = jeda hening sebelum dan sesudah ucapan. Bawaan VOICEVOX
// hanya 0,1 dtk; terlalu pendek untuk filter pembersih (dynaudnorm →
// silenceremove), yang lalu memotong kata pertama.
const silenceSeconds = 0.5

// withSilence mengubah prePhonemeLength/postPhonemeLength di JSON query.
// Di-decode ke map (bukan struct) supaya field lain yang tidak kita kenal
// tetap ikut terkirim apa adanya.
func withSilence(query []byte, sec float64) ([]byte, error) {
	var m map[string]any
	if err := json.Unmarshal(query, &m); err != nil {
		return nil, err
	}
	m["prePhonemeLength"] = sec
	m["postPhonemeLength"] = sec
	return json.Marshal(m)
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
