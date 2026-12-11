import { useEffect, useRef, useState, type SyntheticEvent } from 'react'

import { EqBars, IconPlay } from '../../components/icons'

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
  // true selama urutan contoh → rekaman berjalan (tombol jadi "Hentikan").
  const [sequencing, setSequencing] = useState(false)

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
    setSequencing(true)
    orig.currentTime = 0
    orig.play().catch(stopSequence)
  }

  function stopSequence() {
    sequenceRef.current = false
    setSequencing(false)
    originalRef.current?.pause()
    recordingRef.current?.pause()
  }

  function onOriginalEnded() {
    if (!sequenceRef.current) return
    sequenceRef.current = false
    const rec = recordingRef.current
    if (!rec) return
    rec.currentTime = 0
    rec.play().catch(stopSequence)
  }

  // Contoh dijeda manual di tengah urutan → batalkan urutannya.
  // (Saat selesai normal, event pause juga muncul tapi `ended` sudah true.)
  function onOriginalPause(e: SyntheticEvent<HTMLAudioElement>) {
    if (sequenceRef.current && !e.currentTarget.ended) stopSequence()
  }

  return (
    <section className="card">
      <h2>Bandingkan</h2>
      <div className="compare">
        {originalSrc ? (
          <figure>
            <figcaption className="muted">Contoh ({rate}x)</figcaption>
            <audio
              ref={originalRef}
              controls
              preload="auto"
              src={originalSrc}
              onEnded={onOriginalEnded}
              onPause={onOriginalPause}
            />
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
            // diputar manual (bukan bagian urutan) → batalkan urutan otomatis
            onPlay={() => (sequenceRef.current = false)}
            onPause={() => setSequencing(false)}
            onEnded={() => setSequencing(false)}
          />
        </figure>
      </div>
      {originalSrc && (
        <button
          type="button"
          className={`sample-btn${sequencing ? ' is-playing' : ''}`}
          onClick={sequencing ? stopSequence : playBoth}
        >
          {sequencing ? <EqBars /> : <IconPlay />}
          <span>{sequencing ? 'Hentikan' : 'Putar bergantian (contoh → kamu)'}</span>
        </button>
      )}
    </section>
  )
}
