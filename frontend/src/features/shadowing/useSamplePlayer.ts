import { useCallback, useEffect, useRef, useState } from 'react'

/**
 * Pemutar contoh ucapan untuk shadowing. play(rate) resolve true saat audio
 * selesai sampai akhir, false kalau dihentikan (stop, unmount, atau gagal).
 *
 * Pakai audio VOICEVOX dari server; kalau tidak ada / gagal dimuat, jatuh ke
 * speechSynthesis browser (durasi tidak diketahui → duration null).
 * Komponen pemakai sebaiknya diberi key per materi supaya hook ini dibuat ulang.
 */
export function useSamplePlayer(src: string | null, text: string) {
  const audioRef = useRef<HTMLAudioElement | null>(null)
  const failedRef = useRef(!src)
  const finishRef = useRef<((completed: boolean) => void) | null>(null)
  const [duration, setDuration] = useState<number | null>(null)
  const [browserVoice, setBrowserVoice] = useState(!src)
  const [playing, setPlaying] = useState(false)

  const finish = useCallback((completed: boolean) => {
    const f = finishRef.current
    finishRef.current = null
    setPlaying(false)
    f?.(completed)
  }, [])

  const fallBack = useCallback(() => {
    failedRef.current = true
    setBrowserVoice(true)
    setDuration(null)
  }, [])

  useEffect(() => {
    if (!src) return
    const a = new Audio()
    a.preload = 'auto'
    a.onloadedmetadata = () => setDuration(a.duration)
    a.onerror = fallBack
    a.onended = () => finish(true)
    a.src = src
    audioRef.current = a
    return () => {
      a.pause()
      a.onended = null
      audioRef.current = null
      window.speechSynthesis?.cancel()
      finish(false)
    }
  }, [src, fallBack, finish])

  const speakWithBrowser = useCallback(
    (rate: number) => {
      if (!('speechSynthesis' in window)) {
        finish(false)
        return
      }
      window.speechSynthesis.cancel()
      // cancel() memicu onerror utterance LAMA secara async; abaikan event
      // yang bukan milik pemutaran yang sedang berjalan.
      const mine = finishRef.current
      const done = (completed: boolean) => {
        if (finishRef.current === mine) finish(completed)
      }
      const u = new SpeechSynthesisUtterance(text)
      u.lang = 'ja-JP'
      u.rate = 0.9 * rate
      u.onend = () => done(true)
      u.onerror = () => done(false)
      window.speechSynthesis.speak(u)
    },
    [text, finish],
  )

  const play = useCallback(
    (rate: number) =>
      new Promise<boolean>((resolve) => {
        finish(false) // hentikan pemutaran sebelumnya yang belum selesai
        finishRef.current = resolve
        setPlaying(true)

        const a = audioRef.current
        if (!a || failedRef.current) {
          speakWithBrowser(rate)
          return
        }
        a.pause()
        a.currentTime = 0
        // preservesPitch (default true) menjaga nada tetap saat diperlambat.
        a.defaultPlaybackRate = rate
        a.playbackRate = rate
        a.play().catch(() => {
          fallBack()
          speakWithBrowser(rate)
        })
      }),
    [finish, fallBack, speakWithBrowser],
  )

  const stop = useCallback(() => {
    audioRef.current?.pause()
    window.speechSynthesis?.cancel()
    finish(false)
  }, [finish])

  return { play, stop, playing, duration, browserVoice }
}
