import { useRecorder } from '../hooks/useRecorder'

type Props = {
  onRecorded: (audio: Blob) => void
  disabled?: boolean
  /** true selama rekaman sedang dinilai server (label tombol berubah) */
  busy?: boolean
  maxSeconds?: number
}

export function Recorder({ onRecorded, disabled = false, busy = false, maxSeconds = 30 }: Props) {
  const { status, elapsed, error, start, stop } = useRecorder({ maxSeconds, onComplete: onRecorded })
  const recording = status === 'recording'

  return (
    <div className="recorder">
      <button
        type="button"
        className={`record-btn${recording ? ' is-recording' : ''}`}
        onClick={recording ? stop : start}
        disabled={disabled || busy || status === 'requesting'}
        aria-pressed={recording}
      >
        {recording ? 'Berhenti' : busy ? 'Menilai ucapan…' : status === 'requesting' ? 'Meminta izin mic…' : 'Mulai rekam'}
      </button>

      {recording && (
        <span className="recorder-time" aria-live="polite">
          {elapsed.toFixed(1)} / {maxSeconds} detik
        </span>
      )}

      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
    </div>
  )
}
