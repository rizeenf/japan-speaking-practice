import { useEffect, useRef } from 'react'

type Props = {
  /** audio VOICEVOX; null = materi tanpa audio (pakai suara browser) */
  originalSrc: string | null
  recordingUrl: string
  rate: number
}

/** Contoh dan rekaman user berdampingan, plus putar bergantian (contoh → kamu). */
export function CompareAudio({ originalSrc, recordingUrl, rate }: Props) {
  const originalRef = useRef<HTMLAudioElement>(null)
  const recordingRef = useRef<HTMLAudioElement>(null)
  // true = setelah contoh selesai, lanjut putar rekaman.
  const sequenceRef = useRef(false)

  // <audio> mengembalikan playbackRate ke defaultPlaybackRate setiap kali
  // dimuat ulang, jadi set keduanya.
  useEffect(() => {
    const a = originalRef.current
    if (!a) return
    a.defaultPlaybackRate = rate
    a.playbackRate = rate
  }, [rate, originalSrc])

  function playBoth() {
    const orig = originalRef.current
    const rec = recordingRef.current
    if (!orig || !rec) return
    rec.pause()
    sequenceRef.current = true
    orig.currentTime = 0
    void orig.play()
  }

  function onOriginalEnded() {
    if (!sequenceRef.current) return
    sequenceRef.current = false
    const rec = recordingRef.current
    if (!rec) return
    rec.currentTime = 0
    void rec.play()
  }

  return (
    <section className="card">
      <h2>Bandingkan</h2>
      <div className="compare">
        {originalSrc ? (
          <figure>
            <figcaption className="muted">Contoh ({rate}x)</figcaption>
            <audio ref={originalRef} controls preload="auto" src={originalSrc} onEnded={onOriginalEnded} />
          </figure>
        ) : (
          <p className="muted">Materi ini belum punya audio contoh untuk dibandingkan.</p>
        )}
        <figure>
          <figcaption className="muted">Rekamanmu</figcaption>
          <audio
            ref={recordingRef}
            controls
            src={recordingUrl}
            // diputar manual → batalkan urutan otomatis
            onPlay={() => (sequenceRef.current = false)}
          />
        </figure>
      </div>
      {originalSrc && (
        <button type="button" className="link-btn" onClick={playBoth}>
          ▶ Putar bergantian (contoh → kamu)
        </button>
      )}
    </section>
  )
}
