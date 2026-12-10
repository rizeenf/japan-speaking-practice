import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link } from 'react-router'

import { listMaterials, type MaterialKind } from '../../api/materials'
import { listBest } from '../../api/practice'
import { extensionFor } from '../../api/speech'
import { Furigana } from '../../components/Furigana'
import { Recorder } from '../../components/Recorder'
import { useLocalStorage } from '../../hooks/useLocalStorage'
import { useAuth } from '../auth/AuthContext'
import { AttemptFeedback } from './AttemptFeedback'
import { KINDS, LEVELS, visibleKind } from './options'
import { SampleAudio } from './SampleAudio'
import { useScoring } from './useScoring'
import { VOICEVOX_CREDIT } from './voicevox'

export function TranscribePage() {
  const [level, setLevel] = useLocalStorage('practiceLevel', 5)
  const [storedKind, setKind] = useLocalStorage<MaterialKind>('practiceKind', 'sentence')
  const kind = visibleKind(storedKind)
  const [index, setIndex] = useState(0)
  const [audio, setAudio] = useState<Blob | null>(null)
  const [audioUrl, setAudioUrl] = useState<string | null>(null)
  const { result, error, loading, submit, reset } = useScoring()
  const [showFurigana, setShowFurigana] = useLocalStorage('showFurigana', true)
  const { user } = useAuth()

  const materials = useQuery({
    queryKey: ['materials', level, kind],
    queryFn: () => listMaterials(level, kind),
    staleTime: 5 * 60 * 1000, // materi jarang berubah
  })
  const list = materials.data ?? []
  const total = list.length
  const material = total > 0 ? list[Math.min(index, total - 1)] : undefined

  // Skor terbaik per materi; hanya untuk user login.
  const best = useQuery({ queryKey: ['best'], queryFn: listBest, enabled: !!user })
  const materialBest = material && best.data?.find((b) => b.material_id === material.id)

  // Lepas object URL lama supaya tidak bocor memori.
  useEffect(() => {
    return () => {
      if (audioUrl) URL.revokeObjectURL(audioUrl)
    }
  }, [audioUrl])

  function resetAttempt() {
    setAudio(null)
    setAudioUrl(null)
    reset()
  }

  async function handleRecorded(recorded: Blob) {
    if (!material) return
    setAudio(recorded)
    setAudioUrl(URL.createObjectURL(recorded))
    await submit(recorded, { materialId: material.id })
  }

  function goTo(next: number) {
    setIndex((next + total) % total)
    resetAttempt()
  }

  function changeFilter(nextLevel: number, nextKind: MaterialKind) {
    setLevel(nextLevel)
    setKind(nextKind)
    setIndex(0)
    resetAttempt()
  }

  return (
    <main className="page">
      <h1>Latihan bicara</h1>
      <p className="muted">Dengarkan contoh, baca dengan suara jelas, lalu lihat skor dan mora mana yang perlu diperbaiki.</p>
      {!user && (
        <p className="muted">
          Mode tamu: skor tidak disimpan. <Link to="/login">Masuk</Link> untuk menyimpan riwayat.
        </p>
      )}

      <div className="filter-row">
        <label>
          Level{' '}
          <select value={level} onChange={(e) => changeFilter(Number(e.target.value), kind)} disabled={loading}>
            {LEVELS.map((l) => (
              <option key={l} value={l}>N{l}</option>
            ))}
          </select>
        </label>
        <label>
          Jenis{' '}
          <select value={kind} onChange={(e) => changeFilter(level, e.target.value as MaterialKind)} disabled={loading}>
            {KINDS.map((k) => (
              <option key={k.value} value={k.value}>{k.label}</option>
            ))}
          </select>
        </label>
      </div>

      {materials.isPending && <p className="muted">Memuat materi…</p>}
      {materials.isError && (
        <p className="error" role="alert">
          {materials.error.message}
        </p>
      )}
      {materials.isSuccess && !material && (
        <p className="muted">Belum ada materi untuk pilihan ini. Jalankan <code>go run ./cmd/seed</code> di backend.</p>
      )}

      {material && (
        <>
          <section className="card">
            <div className="card-header">
              <p className="muted">
                {index + 1} / {total}
                {material.tags.length > 0 && ` · fokus: ${material.tags.join(', ')}`}
              </p>
              <label className="switch">
                <input type="checkbox" checked={showFurigana} onChange={(e) => setShowFurigana(e.target.checked)} />
                Furigana
              </label>
            </div>
            <p className="target" lang="ja">
              <Furigana text={material.ruby} show={showFurigana} />
            </p>
            <p className="muted">{material.meaning_id}</p>
            {materialBest && (
              <p className="muted">
                Skor terbaikmu: <strong>{Math.round(materialBest.best_total)}</strong> ({materialBest.attempts}× latihan)
              </p>
            )}
            <SampleAudio key={material.id} material={material} />
            <div className="nav-row">
              <button type="button" className="link-btn" onClick={() => goTo(index - 1)} disabled={loading}>
                ← Sebelumnya
              </button>
              <button type="button" className="link-btn" onClick={() => goTo(index + 1)} disabled={loading}>
                Berikutnya →
              </button>
            </div>
          </section>

          <Recorder onRecorded={handleRecorded} busy={loading} />
        </>
      )}

      {loading && <p aria-live="polite">Menilai ucapan…</p>}

      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}

      {result && <AttemptFeedback result={result} />}

      {audio && audioUrl && material && (
        <section className="card">
          <h2>Rekamanmu</h2>
          <audio controls src={audioUrl} />
          <a className="link-btn" href={audioUrl} download={`material-${material.id}.${extensionFor(audio.type)}`}>
            Simpan rekaman
          </a>
        </section>
      )}

      <footer className="credit muted">Contoh suara: {VOICEVOX_CREDIT}</footer>
    </main>
  )
}
