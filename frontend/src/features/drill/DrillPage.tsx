import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'

import { getTodayDrill, type Drill } from '../../api/drills'
import { createAttempt, type AttemptResult } from '../../api/practice'
import { Furigana } from '../../components/Furigana'
import { Recorder } from '../../components/Recorder'
import { ScoreCard } from '../../components/ScoreCard'
import { ScoringPlaceholder } from '../../components/ScoringPlaceholder'
import { Select } from '../../components/Select'
import { useLocalStorage } from '../../hooks/useLocalStorage'
import { ScoreBadge } from '../history/HistoryPage'
import { LEVEL_OPTIONS } from '../practice/options'
import { SampleAudio } from '../practice/SampleAudio'
import { VOICEVOX_CREDIT } from '../practice/voicevox'
import { RewardSummary } from '../progress/RewardSummary'

function rewardText(d: Drill): string {
  if (d.completed) return d.coins_earned > 0 ? `Drill selesai! +${d.coins_earned} coin 🪙` : 'Drill selesai!'
  if (d.reward_available) return `Capai skor ≥ ${d.pass_score} di semua kalimat untuk +${d.coins} coin.`
  return 'Coin drill hari ini sudah diambil dari level lain. Drill ini tetap memberi XP.'
}

export function DrillPage() {
  const [level, setLevel] = useLocalStorage('drillLevel', 5)
  const [showFurigana, setShowFurigana] = useLocalStorage('showFurigana', true)
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [audioUrl, setAudioUrl] = useState<string | null>(null)
  const [result, setResult] = useState<AttemptResult | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [samplePlaying, setSamplePlaying] = useState(false)
  const [micActive, setMicActive] = useState(false)
  const queryClient = useQueryClient()
  // Selama contoh berbunyi, mic menyala, atau skor dihitung: kalimat tidak boleh berganti.
  const locked = loading || micActive || samplePlaying

  const drill = useQuery({ queryKey: ['drill', level], queryFn: () => getTodayDrill(level) })
  const items = drill.data?.items ?? []
  // Default: item pertama yang belum lulus, supaya user langsung lanjut.
  const current =
    items.find((i) => i.material.id === selectedId) ?? items.find((i) => !i.passed) ?? items[0]

  useEffect(() => {
    return () => {
      if (audioUrl) URL.revokeObjectURL(audioUrl)
    }
  }, [audioUrl])

  function select(id: number | null) {
    setSelectedId(id)
    setAudioUrl(null)
    setResult(null)
    setError(null)
  }

  async function handleRecorded(recorded: Blob) {
    if (!current) return
    // Kunci pilihan ke item ini: setelah refetch, default "belum lulus"
    // bisa berpindah, padahal hasil yang tampil milik item ini.
    setSelectedId(current.material.id)
    setAudioUrl(URL.createObjectURL(recorded))
    setResult(null)
    setError(null)
    setLoading(true)
    try {
      setResult(await createAttempt(recorded, { materialId: current.material.id }))
      for (const key of ['drill', 'attempts', 'best', 'stats', 'progress']) void queryClient.invalidateQueries({ queryKey: [key] })
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Terjadi kesalahan.')
    } finally {
      setLoading(false)
    }
  }

  const nextUnpassed = items.find((i) => !i.passed && i.material.id !== current?.material.id)

  return (
    <main className="page">
      <h1>Drill harian</h1>
      <p className="muted">Set kalimat hari ini, sama untuk semua orang di level yang sama. Berganti setiap tengah malam.</p>

      <div className="filter-row">
        <Select
          label="Level"
          value={level}
          options={LEVEL_OPTIONS}
          onChange={(l) => {
            setLevel(l)
            select(null)
          }}
          disabled={locked}
        />
        {drill.data && <span>{drill.data.date}</span>}
      </div>

      {drill.isPending && <p className="muted">Memuat drill…</p>}
      {drill.isError && (
        <p className="error" role="alert">
          {drill.error.message}
        </p>
      )}

      {drill.data && (
        <section className="card" aria-label="Kemajuan drill">
          <div className="level-bar-head">
            <strong>
              {drill.data.done} / {drill.data.total} lulus
            </strong>
            <span className="muted">ambang {drill.data.pass_score}</span>
          </div>
          <progress className="drill-progress" max={drill.data.total} value={drill.data.done} />
          <p className={drill.data.completed ? 'best-banner' : 'muted'}>{rewardText(drill.data)}</p>
        </section>
      )}

      {current && (
        <>
          <section className="card">
            <div className="card-header">
              <p className="muted">{current.material.tags.length > 0 && `fokus: ${current.material.tags.join(', ')}`}</p>
              <label className="switch">
                <input type="checkbox" checked={showFurigana} onChange={(e) => setShowFurigana(e.target.checked)} />
                Furigana
              </label>
            </div>
            <p className="target" lang="ja">
              <Furigana text={current.material.ruby} show={showFurigana} />
            </p>
            <p className="muted">{current.material.meaning_id}</p>
            <SampleAudio
              key={current.material.id}
              material={current.material}
              disabled={loading || micActive}
              onPlayingChange={setSamplePlaying}
            />
          </section>

          <Recorder
            onRecorded={handleRecorded}
            busy={loading}
            disabled={samplePlaying}
            blockedLabel="Contoh sedang diputar…"
            onActiveChange={setMicActive}
          />
        </>
      )}

      {loading && <ScoringPlaceholder />}
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}

      {result?.drill && (
        <p className="best-banner" aria-live="polite">
          🎯 Drill N{result.drill.level} selesai!{result.drill.coins > 0 && ` +${result.drill.coins} coin`}
        </p>
      )}
      {result && <ScoreCard result={result} />}
      {result && nextUnpassed && (
        <button type="button" className="primary-btn next-btn" onClick={() => select(nextUnpassed.material.id)} disabled={locked}>
          Kalimat berikutnya →
        </button>
      )}
      {result && <RewardSummary reward={result.reward} />}

      {audioUrl && (
        <section className="card">
          <h2>Rekamanmu</h2>
          <audio controls src={audioUrl} />
        </section>
      )}

      {items.length > 0 && <h2>Semua kalimat drill</h2>}
      {items.length > 0 && (
        <ol className="drill-list">
          {items.map((it, i) => (
            <li key={it.material.id}>
              <button
                type="button"
                className="drill-item"
                aria-current={it.material.id === current?.material.id}
                onClick={() => select(it.material.id)}
                disabled={locked}
              >
                <span className="drill-num">{it.passed ? '✓' : i + 1}</span>
                <span className="drill-text" lang="ja">{it.material.text}</span>
                {it.best_today !== null && <ScoreBadge total={it.best_today} />}
              </button>
            </li>
          ))}
        </ol>
      )}

      <footer className="credit muted">Contoh suara: {VOICEVOX_CREDIT}</footer>
    </main>
  )
}
