import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link } from 'react-router'

import { listMaterials, type MaterialKind } from '../../api/materials'
import { createAttempt, listBest, scoreAttempt, type AttemptResult, type ScoreResult } from '../../api/practice'
import { extensionFor } from '../../api/speech'
import { Furigana } from '../../components/Furigana'
import { Recorder } from '../../components/Recorder'
import { ScoreCard } from '../../components/ScoreCard'
import { RewardSummary } from '../progress/RewardSummary'
import { useLocalStorage } from '../../hooks/useLocalStorage'
import { useAuth } from '../auth/AuthContext'
import { SampleAudio } from './SampleAudio'
import { VOICEVOX_CREDIT } from './voicevox'

const LEVELS = [5, 4, 3, 2, 1]
const KINDS: { value: MaterialKind; label: string }[] = [
  { value: 'sentence', label: 'Kalimat' },
  { value: 'word', label: 'Kata' },
  { value: 'minimal_pair', label: 'Pasangan minimal' },
]

export function TranscribePage() {
  const [level, setLevel] = useLocalStorage('practiceLevel', 5)
  const [kind, setKind] = useLocalStorage<MaterialKind>('practiceKind', 'sentence')
  const [index, setIndex] = useState(0)
  const [audio, setAudio] = useState<Blob | null>(null)
  const [audioUrl, setAudioUrl] = useState<string | null>(null)
  const [result, setResult] = useState<ScoreResult | AttemptResult | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [showFurigana, setShowFurigana] = useLocalStorage('showFurigana', true)
  const { user } = useAuth()
  const queryClient = useQueryClient()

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
    setResult(null)
    setError(null)
  }

  async function handleRecorded(recorded: Blob) {
    if (!material) return
    setAudio(recorded)
    setAudioUrl(URL.createObjectURL(recorded))
    setResult(null)
    setError(null)
    setLoading(true)
    try {
      const target = { materialId: material.id }
      if (user) {
        setResult(await createAttempt(recorded, target))
        // Attempt baru tersimpan: tandai cache riwayat/statistik basi supaya di-fetch ulang.
        for (const key of ['attempts', 'best', 'stats', 'progress', 'drill']) void queryClient.invalidateQueries({ queryKey: [key] })
      } else {
        setResult(await scoreAttempt(recorded, target))
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Terjadi kesalahan.')
    } finally {
      setLoading(false)
    }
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

          <Recorder onRecorded={handleRecorded} disabled={loading} />
        </>
      )}

      {audio && audioUrl && material && (
        <section className="card">
          <h2>Rekamanmu</h2>
          <audio controls src={audioUrl} />
          <a className="link-btn" href={audioUrl} download={`material-${material.id}.${extensionFor(audio.type)}`}>
            Simpan rekaman
          </a>
        </section>
      )}

      {loading && <p aria-live="polite">Menilai ucapan…</p>}

      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}

      {result && 'attempt_id' in result && (
        <p className={result.new_best ? 'best-banner' : 'muted'} aria-live="polite">
          {result.new_best
            ? result.prev_best === null
              ? 'Tersimpan. Ini skor pertamamu untuk materi ini.'
              : `Rekor baru! Sebelumnya ${Math.round(result.prev_best)}.`
            : `Tersimpan. Skor terbaikmu tetap ${Math.round(result.prev_best ?? 0)}.`}
        </p>
      )}

      {result && 'drill' in result && result.drill && (
        <p className="best-banner" aria-live="polite">
          🎯 Drill harian N{result.drill.level} selesai!{result.drill.coins > 0 && ` +${result.drill.coins} coin`}
        </p>
      )}

      {result && 'reward' in result && <RewardSummary reward={result.reward} />}

      {result && <ScoreCard result={result} />}

      <footer className="credit muted">Contoh suara: {VOICEVOX_CREDIT}</footer>
    </main>
  )
}
