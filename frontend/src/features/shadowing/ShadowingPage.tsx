import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link } from 'react-router'

import { audioSrc, listMaterials, type Material, type MaterialKind } from '../../api/materials'
import { Furigana } from '../../components/Furigana'
import { useLocalStorage } from '../../hooks/useLocalStorage'
import { useRecorder } from '../../hooks/useRecorder'
import { useAuth } from '../auth/AuthContext'
import { AttemptFeedback } from '../practice/AttemptFeedback'
import { KINDS, LEVELS, visibleKind } from '../practice/options'
import { useScoring } from '../practice/useScoring'
import { VOICEVOX_CREDIT } from '../practice/voicevox'
import { CompareAudio } from './CompareAudio'
import { useSamplePlayer } from './useSamplePlayer'

/** repeat = dengar dulu lalu ulangi; together = bicara bersamaan dengan contoh. */
type Mode = 'repeat' | 'together'

const RATES = [0.75, 1]

/**
 * Batas rekam otomatis (detik) dari durasi contoh. Mode repeat diberi ruang
 * 1,5× karena user biasanya lebih lambat dari contoh.
 */
function recordLimit(duration: number | null, rate: number, mode: Mode): number {
  if (duration === null || !Number.isFinite(duration)) return 15
  const sample = duration / rate
  const secs = mode === 'repeat' ? sample * 1.5 + 2 : sample + 2
  return Math.min(30, Math.max(4, Math.ceil(secs)))
}

export function ShadowingPage() {
  const [level, setLevel] = useLocalStorage('shadowLevel', 5)
  const [storedKind, setKind] = useLocalStorage<MaterialKind>('shadowKind', 'sentence')
  const kind = visibleKind(storedKind)
  const [rate, setRate] = useLocalStorage('shadowRate', 1)
  const [mode, setMode] = useLocalStorage<Mode>('shadowMode', 'repeat')
  const [showText, setShowText] = useLocalStorage('shadowShowText', false)
  const [showFurigana, setShowFurigana] = useLocalStorage('showFurigana', true)
  const [index, setIndex] = useState(0)
  const { user } = useAuth()

  const materials = useQuery({
    queryKey: ['materials', level, kind],
    queryFn: () => listMaterials(level, kind),
    staleTime: 5 * 60 * 1000,
  })
  const list = materials.data ?? []
  const total = list.length
  const material = total > 0 ? list[Math.min(index, total - 1)] : undefined

  function changeFilter(nextLevel: number, nextKind: MaterialKind) {
    setLevel(nextLevel)
    setKind(nextKind)
    setIndex(0)
  }

  return (
    <main className="page">
      <h1>Shadowing</h1>
      <p className="muted">Dengarkan contoh lalu tirukan sedekat mungkin: irama, panjang bunyi, dan jedanya.</p>
      {!user && (
        <p className="muted">
          Mode tamu: skor tidak disimpan. <Link to="/login">Masuk</Link> untuk menyimpan riwayat.
        </p>
      )}

      {/* Pengaturan diringkas jadi satu baris; dibuka kalau mau diubah. */}
      <details className="settings">
        <summary>
          <span aria-hidden>⚙</span> N{level} · {KINDS.find((k) => k.value === kind)?.label} · {rate}x ·{' '}
          {mode === 'repeat' ? 'Dengar → ulangi' : 'Bersamaan'}
        </summary>
      <div className="filter-row">
        <label>
          Level{' '}
          <select value={level} onChange={(e) => changeFilter(Number(e.target.value), kind)}>
            {LEVELS.map((l) => (
              <option key={l} value={l}>N{l}</option>
            ))}
          </select>
        </label>
        <label>
          Jenis{' '}
          <select value={kind} onChange={(e) => changeFilter(level, e.target.value as MaterialKind)}>
            {KINDS.map((k) => (
              <option key={k.value} value={k.value}>{k.label}</option>
            ))}
          </select>
        </label>
        <label>
          Kecepatan{' '}
          <select value={rate} onChange={(e) => setRate(Number(e.target.value))}>
            {RATES.map((r) => (
              <option key={r} value={r}>{r}x</option>
            ))}
          </select>
        </label>
      </div>

      <fieldset className="mode-picker">
        <legend className="muted">Mode</legend>
        <label>
          <input type="radio" name="mode" checked={mode === 'repeat'} onChange={() => setMode('repeat')} />
          Dengar → ulangi
        </label>
        <label>
          <input type="radio" name="mode" checked={mode === 'together'} onChange={() => setMode('together')} />
          Bersamaan <span className="muted">(pakai headphone)</span>
        </label>
      </fieldset>
      </details>

      {materials.isPending && <p className="muted">Memuat materi…</p>}
      {materials.isError && (
        <p className="error" role="alert">
          {materials.error.message}
        </p>
      )}
      {materials.isSuccess && !material && <p className="muted">Belum ada materi untuk pilihan ini.</p>}

      {material && (
        <ShadowingRound
          // key per materi: semua state (rekaman, skor, pemutar) reset saat ganti materi
          key={material.id}
          material={material}
          rate={rate}
          mode={mode}
          position={`${index + 1} / ${total}`}
          showText={showText}
          onShowText={setShowText}
          showFurigana={showFurigana}
          onShowFurigana={setShowFurigana}
          onPrev={() => setIndex((index - 1 + total) % total)}
          onNext={() => setIndex((index + 1) % total)}
        />
      )}

      <footer className="credit muted">Contoh suara: {VOICEVOX_CREDIT}</footer>
    </main>
  )
}

type RoundProps = {
  material: Material
  rate: number
  mode: Mode
  position: string
  showText: boolean
  onShowText: (v: boolean) => void
  showFurigana: boolean
  onShowFurigana: (v: boolean) => void
  onPrev: () => void
  onNext: () => void
}

/** Satu putaran shadowing untuk satu materi: putar → rekam → skor → bandingkan. */
function ShadowingRound({ material, rate, mode, position, showText, onShowText, showFurigana, onShowFurigana, onPrev, onNext }: RoundProps) {
  const src = audioSrc(material)
  const sample = useSamplePlayer(src, material.text)
  const { result, error, loading, submit, reset } = useScoring()
  const [recordingUrl, setRecordingUrl] = useState<string | null>(null)

  const maxSeconds = recordLimit(sample.duration, rate, mode)
  const recorder = useRecorder({ maxSeconds, onComplete: handleRecorded })

  const isRecording = recorder.status === 'recording'
  const listening = sample.playing && recorder.status === 'idle'
  const busy = sample.playing || recorder.status !== 'idle' || loading

  // Lepas object URL lama supaya tidak bocor memori.
  useEffect(() => {
    return () => {
      if (recordingUrl) URL.revokeObjectURL(recordingUrl)
    }
  }, [recordingUrl])

  async function handleRecorded(blob: Blob) {
    sample.stop() // mode bersamaan: contoh mungkin masih berbunyi
    setRecordingUrl(URL.createObjectURL(blob))
    await submit(blob, { materialId: material.id })
  }

  async function startRound() {
    reset()
    setRecordingUrl(null)
    if (mode === 'repeat') {
      // Mic baru dinyalakan setelah contoh selesai, jadi suara contoh tidak ikut terekam.
      if (await sample.play(rate)) await recorder.start()
    } else if (await recorder.start()) {
      void sample.play(rate)
    }
  }

  return (
    <>
      <section className="card">
        <div className="card-header">
          <p className="muted">
            {position}
            {material.tags.length > 0 && ` · fokus: ${material.tags.join(', ')}`}
          </p>
          <span className="switches">
            <label className="switch">
              <input type="checkbox" checked={showText} onChange={(e) => onShowText(e.target.checked)} />
              Teks
            </label>
            {showText && (
              <label className="switch">
                <input type="checkbox" checked={showFurigana} onChange={(e) => onShowFurigana(e.target.checked)} />
                Furigana
              </label>
            )}
          </span>
        </div>

        {showText ? (
          <>
            <p className="target" lang="ja">
              <Furigana text={material.ruby} show={showFurigana} />
            </p>
            <p className="muted">{material.meaning_id}</p>
          </>
        ) : (
          <p className="muted">Teks disembunyikan: coba tirukan dari pendengaran dulu. Centang "Teks" kalau perlu melihatnya.</p>
        )}

        <button type="button" className="link-btn" onClick={() => void sample.play(rate)} disabled={busy}>
          🔊 Dengar saja ({rate}x){sample.browserVoice && ' · suara browser'}
        </button>

        <div className="nav-row">
          <button type="button" className="link-btn" onClick={onPrev} disabled={busy}>
            ← Sebelumnya
          </button>
          <button type="button" className="link-btn" onClick={onNext} disabled={busy}>
            Berikutnya →
          </button>
        </div>
      </section>

      <div className="recorder">
        {isRecording ? (
          <>
            <button type="button" className="record-btn is-recording" onClick={recorder.stop} aria-pressed>
              Selesai
            </button>
            <span className="recorder-time" aria-live="polite">
              <strong>Ucapkan sekarang!</strong> {recorder.elapsed.toFixed(1)} / {maxSeconds} detik
            </span>
          </>
        ) : listening ? (
          <>
            <button type="button" className="record-btn" onClick={sample.stop}>
              Batal
            </button>
            <span className="recorder-time" aria-live="polite">
              Dengarkan… mic menyala setelah contoh selesai.
            </span>
          </>
        ) : (
          <button
            type="button"
            className="record-btn"
            onClick={() => void startRound()}
            disabled={busy}
          >
            {recorder.status === 'requesting' ? 'Meminta izin mic…' : '▶ Mulai shadowing'}
          </button>
        )}
        {recorder.error && (
          <p className="error" role="alert">
            {recorder.error}
          </p>
        )}
      </div>
      {mode === 'together' && !recordingUrl && (
        <p className="muted">Mode bersamaan: rekaman dan contoh mulai bersamaan. Pakai headphone supaya suara contoh tidak ikut terekam.</p>
      )}

      {recordingUrl && <CompareAudio originalSrc={sample.browserVoice ? null : src} recordingUrl={recordingUrl} rate={rate} />}

      {loading && <p aria-live="polite">Menilai ucapan…</p>}
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      {result && <AttemptFeedback result={result} />}
    </>
  )
}
