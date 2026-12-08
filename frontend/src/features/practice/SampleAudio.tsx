import { useEffect, useRef, useState } from 'react'

import { audioSrc, type Material } from '../../api/materials'

/**
 * Tombol putar contoh ucapan. Pakai audio VOICEVOX dari server; kalau
 * tidak ada atau gagal dimuat, jatuh ke speechSynthesis bawaan browser.
 */
export function SampleAudio({ material }: { material: Material }) {
  const src = audioSrc(material)
  const audioRef = useRef<HTMLAudioElement | null>(null)
  const [failed, setFailed] = useState(false)

  // Parent memberi key={material.id}, jadi komponen ini dibuat ulang (state
  // ikut reset) saat materi berganti. Saat dilepas, hentikan suara yang masih jalan.
  useEffect(() => {
    return () => {
      audioRef.current?.pause()
      window.speechSynthesis?.cancel()
    }
  }, [])

  function speakWithBrowser() {
    if (!('speechSynthesis' in window)) return
    window.speechSynthesis.cancel()
    const u = new SpeechSynthesisUtterance(material.text)
    u.lang = 'ja-JP'
    u.rate = 0.9
    window.speechSynthesis.speak(u)
  }

  function play() {
    if (!src || failed) {
      speakWithBrowser()
      return
    }
    audioRef.current ??= new Audio()
    const a = audioRef.current
    if (a.src !== src) a.src = src
    a.currentTime = 0
    a.play().catch(() => {
      setFailed(true)
      speakWithBrowser()
    })
  }

  return (
    <button type="button" className="link-btn" onClick={play}>
      🔊 Dengar contoh{(!src || failed) && ' (suara browser)'}
    </button>
  )
}
