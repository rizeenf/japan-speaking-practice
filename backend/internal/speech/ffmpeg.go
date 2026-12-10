// Package speech berisi semua yang berhubungan dengan audio:
// konversi ffmpeg, client STT (whisper, reazon), dan client VOICEVOX.
package speech

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

// cleanFilter membersihkan rekaman mic sebelum dikirim ke whisper.
// Filter dijalankan berurutan (dipisah koma):
//   - adelay: sisipkan 0,25 detik hening di AWAL. Tanpa bantalan ini, rekaman
//     yang langsung berisi suara (user bicara begitu mic menyala) kehilangan
//     kata pertamanya: afftdn/dynaudnorm butuh "pemanasan" di awal audio,
//     sehingga suku kata pertama melemah lalu ikut dipotong silenceremove.
//     Hening berlebih dibuang lagi oleh silenceremove di bawah.
//   - highpass/lowpass: buang dengung rendah (AC, kipas) dan desis tinggi;
//     suara manusia ada di sekitar 80–7600 Hz.
//   - afftdn: kurangi noise latar yang konstan, dibuat lembut supaya suara tidak cempreng.
//   - dynaudnorm: samakan volume, supaya rekaman yang pelan tetap terbaca.
//     Harus SEBELUM silenceremove: kalau dibalik, suku kata pelan di ujung
//     kalimat (mis. ね) ikut dianggap hening dan terpotong.
//   - silenceremove + areverse: potong hening di AWAL, lalu balik audionya,
//     potong lagi (= hening di AKHIR), dan balik ke urutan semula.
//     Jeda di tengah kalimat tidak disentuh karena nanti dipakai untuk skor fluency.
//     start_silence=0.3 menyisakan 0.3 detik hening sebagai bantalan.
const cleanFilter = "adelay=250:all=1," +
	"highpass=f=80,lowpass=f=7600," +
	"afftdn=nr=10:nf=-40," +
	"dynaudnorm=f=150:g=15," +
	trimStart + ",areverse," + trimStart + ",areverse"

const trimStart = "silenceremove=start_periods=1:start_threshold=-50dB:start_silence=0.3"

// ConvertToWAV mengubah file audio apa pun (webm/opus, mp3, wav 24 kHz, dll)
// menjadi WAV 16 kHz mono 16-bit, format yang diharapkan whisper.cpp,
// sekaligus membersihkan audionya (lihat cleanFilter).
//
// ctx dipakai supaya proses ffmpeg ikut dimatikan kalau request dibatalkan
// atau melewati timeout (exec.CommandContext akan kill prosesnya).
func ConvertToWAV(ctx context.Context, inPath, outPath string) error {
	return convert(ctx, inPath, outPath, cleanFilter)
}

// ConvertToWAVRaw sama seperti ConvertToWAV tapi tanpa pembersihan.
// Dipakai untuk membandingkan hasil saat uji akurasi.
func ConvertToWAVRaw(ctx context.Context, inPath, outPath string) error {
	return convert(ctx, inPath, outPath, "")
}

func convert(ctx context.Context, inPath, outPath, filter string) error {
	args := []string{
		"-y",                 // timpa file output kalau sudah ada
		"-loglevel", "error", // hanya tampilkan error
		"-i", inPath,
	}
	if filter != "" {
		args = append(args, "-af", filter)
	}
	args = append(args,
		"-ar", "16000", // sample rate 16 kHz
		"-ac", "1", // mono
		"-c:a", "pcm_s16le", // 16-bit PCM
		outPath,
	)

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// %w membungkus error asli supaya pemanggil masih bisa memeriksanya
		// dengan errors.Is / errors.As, sambil menambah konteks.
		return fmt.Errorf("ffmpeg: %w: %s", err, stderr.String())
	}
	return nil
}
