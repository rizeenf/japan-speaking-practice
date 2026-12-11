import { useCallback, useEffect, useRef, useState } from 'react'

export type RecorderStatus = 'idle' | 'requesting' | 'recording'

const PREFERRED_TYPES = ['audio/webm;codecs=opus', 'audio/webm', 'audio/mp4', 'audio/ogg;codecs=opus']

function pickMimeType(): string | undefined {
  return PREFERRED_TYPES.find((t) => MediaRecorder.isTypeSupported(t))
}

/** Getar singkat saat mic menyala/mati (Android; Safari tidak punya vibrate). */
function buzz() {
  if ('vibrate' in navigator) navigator.vibrate(15)
}

type Options = {
  maxSeconds: number
  onComplete: (audio: Blob) => void
}

/** Rekam audio dari mikrofon dengan MediaRecorder. Berhenti otomatis setelah maxSeconds. */
export function useRecorder({ maxSeconds, onComplete }: Options) {
  const [status, setStatus] = useState<RecorderStatus>('idle')
  const [elapsed, setElapsed] = useState(0)
  const [error, setError] = useState<string | null>(null)

  const recorderRef = useRef<MediaRecorder | null>(null)
  const timerRef = useRef<number | null>(null)
  const mountedRef = useRef(false)
  // Simpan callback terbaru di ref supaya onstop selalu memanggil versi terbaru.
  const onCompleteRef = useRef(onComplete)
  useEffect(() => {
    onCompleteRef.current = onComplete
  }, [onComplete])

  const clearTimer = () => {
    if (timerRef.current !== null) {
      window.clearInterval(timerRef.current)
      timerRef.current = null
    }
  }

  const stop = useCallback(() => {
    const rec = recorderRef.current
    if (rec && rec.state !== 'inactive') rec.stop()
  }, [])

  /** Mulai merekam. Resolve true kalau perekaman benar-benar sudah berjalan. */
  const start = useCallback(async (): Promise<boolean> => {
    setError(null)
    if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
      setError('Browser ini tidak mendukung perekaman audio.')
      return false
    }

    setStatus('requesting')
    let stream: MediaStream
    try {
      stream = await navigator.mediaDevices.getUserMedia({
        audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true },
      })
    } catch {
      setStatus('idle')
      setError('Izin mikrofon ditolak atau mikrofon tidak ditemukan.')
      return false
    }
    // Komponen sudah dilepas selagi menunggu izin mic: jangan mulai merekam.
    if (!mountedRef.current) {
      stream.getTracks().forEach((t) => t.stop())
      return false
    }

    const mimeType = pickMimeType()
    const rec = new MediaRecorder(stream, mimeType ? { mimeType } : undefined)
    const chunks: Blob[] = []

    rec.ondataavailable = (e) => {
      if (e.data.size > 0) chunks.push(e.data)
    }
    rec.onstop = () => {
      clearTimer()
      buzz()
      stream.getTracks().forEach((t) => t.stop()) // matikan indikator mic di browser
      recorderRef.current = null
      setStatus('idle')
      const blob = new Blob(chunks, { type: rec.mimeType })
      if (blob.size > 0) onCompleteRef.current(blob)
    }

    recorderRef.current = rec
    rec.start()
    buzz()
    setElapsed(0)
    setStatus('recording')

    const startedAt = Date.now()
    timerRef.current = window.setInterval(() => {
      const secs = (Date.now() - startedAt) / 1000
      setElapsed(secs)
      if (secs >= maxSeconds) stop()
    }, 100)
    return true
  }, [maxSeconds, stop])

  // Bersihkan kalau komponen di-unmount saat masih merekam.
  useEffect(() => {
    mountedRef.current = true
    return () => {
      mountedRef.current = false
      clearTimer()
      const rec = recorderRef.current
      if (rec && rec.state !== 'inactive') {
        rec.onstop = null
        rec.stop()
        rec.stream.getTracks().forEach((t) => t.stop())
      }
    }
  }, [])

  return { status, elapsed, error, start, stop }
}
