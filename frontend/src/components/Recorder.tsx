import { useEffect, useRef, type ReactNode } from 'react'

import { useRecorder } from '../hooks/useRecorder'
import { IconMic, IconSpeaker, IconStop, Spinner } from './icons'

type Props = {
  onRecorded: (audio: Blob) => void
  disabled?: boolean
  /** Label tombol saat `disabled` karena hal lain, misalnya contoh suara sedang diputar. */
  blockedLabel?: string
  /** true selama rekaman sedang dinilai server (label tombol berubah) */
  busy?: boolean
  maxSeconds?: number
  /** Dipanggil saat mic mulai/berhenti dipakai (minta izin atau merekam). */
  onActiveChange?: (active: boolean) => void
}

export function Recorder({ onRecorded, disabled = false, blockedLabel, busy = false, maxSeconds = 30, onActiveChange }: Props) {
  const { status, elapsed, error, start, stop } = useRecorder({ maxSeconds, onComplete: onRecorded })
  const recording = status === 'recording'
  const active = status !== 'idle'

  // Callback disimpan di ref supaya effect tidak jalan ulang tiap render parent.
  const onActiveRef = useRef(onActiveChange)
  useEffect(() => {
    onActiveRef.current = onActiveChange
  })
  useEffect(() => {
    onActiveRef.current?.(active)
  }, [active])
  useEffect(() => () => onActiveRef.current?.(false), [])

  let icon: ReactNode = <IconMic />
  let label = 'Mulai rekam'
  if (recording) {
    icon = <IconStop />
    label = 'Berhenti'
  } else if (busy) {
    icon = <Spinner />
    label = 'Menilai ucapan…'
  } else if (status === 'requesting') {
    icon = <Spinner />
    label = 'Meminta izin mic…'
  } else if (disabled && blockedLabel) {
    icon = <IconSpeaker />
    label = blockedLabel
  }

  return (
    <div className="recorder">
      <button
        type="button"
        className={`record-btn${recording ? ' is-recording' : ''}${busy ? ' is-busy' : ''}`}
        onClick={recording ? stop : () => void start()}
        // Tombol berhenti selalu bisa ditekan.
        disabled={!recording && (disabled || busy || status === 'requesting')}
      >
        {icon}
        <span>{label}</span>
      </button>

      {recording && <RecordStatus elapsed={elapsed} maxSeconds={maxSeconds} />}

      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
    </div>
  )
}

/** Bar waktu rekam (terisi sampai batas otomatis) + titik merah berkedip. */
export function RecordStatus({ elapsed, maxSeconds, children }: { elapsed: number; maxSeconds: number; children?: ReactNode }) {
  const pct = Math.min(100, (elapsed / maxSeconds) * 100)
  return (
    <div className="record-status">
      <div className="record-progress" aria-hidden>
        <span style={{ width: `${pct}%` }} />
      </div>
      <span className="recorder-time">
        {children && <span aria-live="polite">{children} </span>}
        <span className="rec-dot" aria-hidden />
        <span role="timer">
          {elapsed.toFixed(1)} / {maxSeconds} detik
        </span>
      </span>
    </div>
  )
}
