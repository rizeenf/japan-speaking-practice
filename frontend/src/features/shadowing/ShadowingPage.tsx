import { useQuery } from '@tanstack/react-query'
import { useEffect, useState, type ReactNode } from 'react'
import { Link } from 'react-router'

import { audioSrc, listMaterials, type Material, type MaterialKind } from '../../api/materials'
import { Furigana } from '../../components/Furigana'
import { EqBars, IconPlay, IconSpeaker, IconStop, Spinner } from '../../components/icons'
import { RecordStatus } from '../../components/Recorder'
import { ScoringPlaceholder } from '../../components/ScoringPlaceholder'
import { Segmented } from '../../components/Segmented'
import { Select, type SelectOption } from '../../components/Select'
import { useLocalStorage } from '../../hooks/useLocalStorage'
import { useRecorder } from '../../hooks/useRecorder'
import { useSamplePlayer } from '../../hooks/useSamplePlayer'
import { useAuth } from '../auth/AuthContext'
import { AttemptFeedback } from '../practice/AttemptFeedback'
import { KINDS, LEVEL_OPTIONS, visibleKind } from '../practice/options'
import { SampleButton } from '../practice/SampleAudio'
import { useScoring } from '../practice/useScoring'
import { VOICEVOX_CREDIT } from '../practice/voicevox'
import { CompareAudio } from './CompareAudio'

/** repeat = dengar dulu lalu ulangi; together = bicara bersamaan dengan contoh. */
type Mode = 'repeat' | 'together'

const RATE_OPTIONS: SelectOption<number>[] = [
  { value: 0.75, label: '0.75x', hint: 'lebih lambat' },
  { value: 1, label: '1x', hint: 'normal' },
]

const MODE_OPTIONS: SelectOption<Mode>[] = [
  { value: 'repeat', label: 'Dengar → ulangi' },
  { value: 'together', label: 'Bersamaan', hint: 'pakai headphone' },
]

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
  const [roundBusy, setRoundBusy] = useState(false)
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
        <div className="settings-body">
          <div className="filter-row">
            <Select label="Level" value={level} options={LEVEL_OPTIONS} onChange={(l) => changeFilter(l, kind)} disabled={roundBusy} />
            <Select label="Jenis" value={kind} options={KINDS} onChange={(k) => changeFilter(level, k)} disabled={roundBusy} />
          </div>
          <Segmented label="Kecepatan" value={rate} options={RATE_OPTIONS} onChange={setRate} disabled={roundBusy} />
          <Segmented label="Mode" value={mode} options={MODE_OPTIONS} onChange={setMode} disabled={roundBusy} />
        </div>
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
          onBusyChange={setRoundBusy}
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
  /** true selama contoh berbunyi / mic menyala / skor dihitung (pengaturan dikunci). */
  onBusyChange: (busy: boolean) => void
}

/** Satu putaran shadowing untuk satu materi: putar → rekam → skor → bandingkan. */
function ShadowingRound({
  material,
  rate,
  mode,
  position,
  showText,
  onShowText,
  showFurigana,
  onShowFurigana,
  onPrev,
  onNext,
  onBusyChange,
}: RoundProps) {
  const src = audioSrc(material)
  const sample = useSamplePlayer(src, material.text)
  const { result, error, loading, submit, reset } = useScoring()
  const [recordingUrl, setRecordingUrl] = useState<string | null>(null)
  // true = contoh diputar lewat "Dengar saja" (bukan bagian dari putaran rekam).
  const [preview, setPreview] = useState(false)

  const maxSeconds = recordLimit(sample.duration, rate, mode)
  const recorder = useRecorder({ maxSeconds, onComplete: handleRecorded })

  const isRecording = recorder.status === 'recording'
  const micIdle = recorder.status === 'idle'
  const previewing = preview && sample.playing
  const listening = sample.playing && !preview && micIdle
  const busy = sample.playing || !micIdle || loading

  useEffect(() => {
    onBusyChange(busy)
  }, [busy, onBusyChange])
  useEffect(() => () => onBusyChange(false), [onBusyChange])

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
    setPreview(false)
    if (mode === 'repeat') {
      // Mic baru dinyalakan setelah contoh selesai, jadi suara contoh tidak ikut terekam.
      if (await sample.play(rate)) await recorder.start()
    } else if (await recorder.start()) {
      void sample.play(rate)
    }
  }

  async function togglePreview() {
    if (previewing) {
      sample.stop()
      return
    }
    setPreview(true)
    await sample.play(rate)
    setPreview(false)
  }

  // Tombol utama bar bawah: ikon + label mengikuti status saat ini.
  let startIcon: ReactNode = <IconPlay />
  let startLabel = 'Mulai shadowing'
  if (loading) {
    startIcon = <Spinner />
    startLabel = 'Menilai ucapan…'
  } else if (recorder.status === 'requesting') {
    startIcon = <Spinner />
    startLabel = 'Meminta izin mic…'
  } else if (previewing) {
    startIcon = <IconSpeaker />
    startLabel = 'Contoh sedang diputar…'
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
          <p className="muted">Teks disembunyikan: coba tirukan dari pendengaran dulu. Nyalakan "Teks" kalau perlu melihatnya.</p>
        )}

        <SampleButton playing={previewing} disabled={busy && !previewing} onClick={() => void togglePreview()}>
          Dengar saja ({rate}x){sample.browserVoice && ' · suara browser'}
        </SampleButton>

        <div className="nav-row">
          <button type="button" className="secondary-btn" onClick={onPrev} disabled={busy}>
            ← Sebelumnya
          </button>
          <button type="button" className="secondary-btn" onClick={onNext} disabled={busy}>
            Berikutnya →
          </button>
        </div>
      </section>

      <div className="recorder">
        {isRecording ? (
          <>
            <button type="button" className="record-btn is-recording" onClick={recorder.stop}>
              <IconStop />
              <span>Selesai</span>
            </button>
            <RecordStatus elapsed={recorder.elapsed} maxSeconds={maxSeconds}>
              <strong>Ucapkan sekarang!</strong>
            </RecordStatus>
          </>
        ) : listening ? (
          <>
            <button type="button" className="record-btn is-listening" onClick={sample.stop}>
              <EqBars />
              <span>Batal</span>
            </button>
            <span className="recorder-time" aria-live="polite">
              Dengarkan… mic menyala setelah contoh selesai.
            </span>
          </>
        ) : (
          <button
            type="button"
            className={`record-btn${loading ? ' is-busy' : ''}`}
            onClick={() => void startRound()}
            disabled={busy}
          >
            {startIcon}
            <span>{startLabel}</span>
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

      {loading && <ScoringPlaceholder />}
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      {result && <AttemptFeedback result={result} />}

      {recordingUrl && <CompareAudio originalSrc={sample.browserVoice ? null : src} recordingUrl={recordingUrl} rate={rate} />}
    </>
  )
}
