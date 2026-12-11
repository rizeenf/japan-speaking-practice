import { useEffect, useRef, type ReactNode } from 'react'

import { audioSrc, type Material } from '../../api/materials'
import { EqBars, IconSpeaker } from '../../components/icons'
import { useSamplePlayer } from '../../hooks/useSamplePlayer'

type ButtonProps = {
  playing: boolean
  disabled?: boolean
  onClick: () => void
  children: ReactNode
}

/** Tombol contoh suara. Saat diputar berubah jadi "Hentikan contoh" dengan animasi equalizer. */
export function SampleButton({ playing, disabled = false, onClick, children }: ButtonProps) {
  return (
    <button type="button" className={`sample-btn${playing ? ' is-playing' : ''}`} onClick={onClick} disabled={disabled}>
      {playing ? <EqBars /> : <IconSpeaker />}
      <span>{playing ? 'Hentikan contoh' : children}</span>
    </button>
  )
}

type Props = {
  material: Material
  disabled?: boolean
  /** Dilaporkan ke parent supaya tombol rekam dikunci selama contoh berbunyi. */
  onPlayingChange?: (playing: boolean) => void
}

/**
 * Contoh ucapan untuk satu materi. Pakai audio VOICEVOX dari server; kalau
 * tidak ada atau gagal dimuat, jatuh ke speechSynthesis bawaan browser.
 * Parent memberi key={material.id}, jadi pemutar dibuat ulang saat materi berganti.
 */
export function SampleAudio({ material, disabled = false, onPlayingChange }: Props) {
  const sample = useSamplePlayer(audioSrc(material), material.text)

  const onPlayingRef = useRef(onPlayingChange)
  useEffect(() => {
    onPlayingRef.current = onPlayingChange
  })
  useEffect(() => {
    onPlayingRef.current?.(sample.playing)
  }, [sample.playing])
  useEffect(() => () => onPlayingRef.current?.(false), [])

  return (
    <SampleButton
      playing={sample.playing}
      disabled={disabled && !sample.playing}
      onClick={() => (sample.playing ? sample.stop() : void sample.play(1))}
    >
      Dengar contoh{sample.browserVoice && ' (suara browser)'}
    </SampleButton>
  )
}
