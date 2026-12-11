import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { Link } from 'react-router'

import {
  answerPlacement,
  finishPlacement,
  getLatestPlacement,
  startPlacement,
  type Placement,
  type PlacementAnswer,
} from '../../api/placement'
import { Furigana } from '../../components/Furigana'
import { Recorder } from '../../components/Recorder'
import { ScoreCard } from '../../components/ScoreCard'
import { ScoringPlaceholder } from '../../components/ScoringPlaceholder'
import { useLocalStorage } from '../../hooks/useLocalStorage'
import { useAuth } from '../auth/AuthContext'
import { ScoreBadge } from '../history/HistoryPage'

/** Level hasil tes dipakai sebagai pilihan awal di halaman lain. */
const LEVEL_KEYS = ['practiceLevel', 'shadowLevel', 'drillLevel']

function applyLevel(level: number) {
  for (const key of LEVEL_KEYS) {
    try {
      localStorage.setItem(key, JSON.stringify(level))
    } catch {
      // localStorage tidak tersedia; abaikan.
    }
  }
}

function LevelTable({ p }: { p: Placement }) {
  return (
    <table className="placement-levels">
      <thead>
        <tr>
          <th>Level</th>
          <th>Rata-rata</th>
          <th>Dijawab</th>
          <th />
        </tr>
      </thead>
      <tbody>
        {p.levels.map((l) => (
          <tr key={l.level}>
            <td>N{l.level}</td>
            <td>{Math.round(l.avg)}</td>
            <td>
              {l.answered}/{l.total}
            </td>
            <td>{l.passed ? '✓' : ''}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

export function PlacementPage() {
  const { setJlptLevel } = useAuth()
  const queryClient = useQueryClient()
  const [showFurigana, setShowFurigana] = useLocalStorage('showFurigana', true)
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [result, setResult] = useState<PlacementAnswer | null>(null)
  const [micActive, setMicActive] = useState(false)

  const latest = useQuery({ queryKey: ['placement'], queryFn: getLatestPlacement })
  const setPlacement = (p: Placement) => queryClient.setQueryData(['placement'], p)

  const start = useMutation({
    mutationFn: startPlacement,
    onSuccess: (p) => {
      setSelectedId(null)
      setResult(null)
      setPlacement(p)
    },
  })
  const answer = useMutation({
    mutationFn: (v: { testId: number; materialId: number; audio: Blob }) =>
      answerPlacement(v.testId, v.materialId, v.audio),
    onSuccess: (res) => {
      setResult(res)
      setPlacement(res.placement)
    },
  })
  const finish = useMutation({
    mutationFn: finishPlacement,
    onSuccess: (p) => {
      setPlacement(p)
      setResult(null)
      if (p.result_level !== null) {
        setJlptLevel(p.result_level)
        applyLevel(p.result_level)
      }
    },
  })

  const busy = start.isPending || answer.isPending || finish.isPending
  // Saat mic menyala, soal tidak boleh berganti dan tes tidak boleh diselesaikan.
  const locked = busy || micActive
  const error = start.error ?? answer.error ?? finish.error
  const p = latest.data

  if (latest.isPending) return <main className="page"><p className="muted">Memuat…</p></main>

  // --- Belum pernah ikut, atau tes terakhir sudah selesai ---
  if (!p || p.finished) {
    return (
      <main className="page">
        <h1>Tes level</h1>
        {p?.finished && p.result_level !== null ? (
          <section className="card">
            <p className="best-banner">Level awalmu: N{p.result_level}</p>
            <p className="muted">Level ini dipakai sebagai pilihan awal di Latihan, Shadowing, dan Drill.</p>
            <LevelTable p={p} />
            <p>
              <Link to="/drill">Mulai drill N{p.result_level} →</Link>
            </p>
          </section>
        ) : (
          <section className="card">
            <p>
              Baca keras-keras beberapa kalimat dari N5 sampai N1. Sebuah level lulus kalau rata-rata skornya ≥ 70;
              level awalmu adalah level tertinggi yang lulus berurutan dari N5.
            </p>
            <p className="muted">
              Tidak ada contoh suara di tes ini. Kamu boleh berhenti kapan saja kalau kalimatnya sudah terlalu sulit
              (soal yang belum dijawab dihitung 0). Tes ini tidak memberi XP.
            </p>
          </section>
        )}
        <button type="button" className="primary-btn" onClick={() => start.mutate()} disabled={busy}>
          {start.isPending ? 'Menyiapkan…' : p ? 'Ulangi tes' : 'Mulai tes'}
        </button>
        {latest.isError && <p className="error" role="alert">{latest.error.message}</p>}
        {error && <p className="error" role="alert">{error.message}</p>}
      </main>
    )
  }

  // --- Tes sedang berjalan ---
  const items = p.items
  const answered = items.filter((i) => i.score !== null).length
  const current = items.find((i) => i.material.id === selectedId) ?? items.find((i) => i.score === null)
  const currentIndex = current ? items.indexOf(current) : -1
  // Level yang soalnya sudah dijawab semua tapi rata-ratanya < ambang:
  // soal berikutnya lebih sulit, jadi tawarkan berhenti.
  const failedLevel = p.levels.find((l) => l.answered === l.total && !l.passed && l.level > (current?.material.jlpt_level ?? 0))

  function handleRecorded(audio: Blob) {
    if (!current || !p) return
    setSelectedId(current.material.id) // tetap di soal ini sampai user menekan "Lanjut"
    setResult(null)
    answer.mutate({ testId: p.id, materialId: current.material.id, audio })
  }

  function next() {
    setSelectedId(null)
    setResult(null)
  }

  function handleFinish() {
    if (!p) return
    const left = items.length - answered
    if (left > 0 && !window.confirm(`${left} soal belum dijawab dan akan dihitung 0. Selesaikan tes?`)) return
    finish.mutate(p.id)
  }

  return (
    <main className="page">
      <h1>Tes level</h1>
      <div className="level-bar-head">
        <strong>
          {answered} / {items.length} soal
        </strong>
        {current && <span className="muted">N{current.material.jlpt_level}</span>}
      </div>
      <progress className="drill-progress" max={items.length} value={answered} />

      <ol className="drill-list placement-list">
        {items.map((it, i) => (
          <li key={it.material.id}>
            <button
              type="button"
              className="drill-item"
              aria-current={it.material.id === current?.material.id}
              onClick={() => {
                setSelectedId(it.material.id)
                setResult(null)
              }}
              disabled={locked}
            >
              <span className="drill-num">{i + 1}</span>
              <span className="drill-text">N{it.material.jlpt_level}</span>
              {it.score !== null && <ScoreBadge total={it.score} />}
            </button>
          </li>
        ))}
      </ol>

      {failedLevel && (
        <p className="muted" aria-live="polite">
          Rata-rata N{failedLevel.level} di bawah {p.pass_score}, jadi level di atasnya tidak dihitung lagi. Silakan
          selesaikan tes sekarang.
        </p>
      )}

      {current && (
        <>
          <section className="card">
            <div className="card-header">
              <p className="muted">
                Soal {currentIndex + 1} · N{current.material.jlpt_level}
              </p>
              <label className="switch">
                <input type="checkbox" checked={showFurigana} onChange={(e) => setShowFurigana(e.target.checked)} />
                Furigana
              </label>
            </div>
            <p className="target" lang="ja">
              <Furigana text={current.material.ruby} show={showFurigana} />
            </p>
            <p className="muted">{current.material.meaning_id}</p>
          </section>
          <Recorder
            key={current.material.id}
            onRecorded={handleRecorded}
            disabled={busy}
            busy={answer.isPending}
            onActiveChange={setMicActive}
          />
        </>
      )}
      {!current && <p>Semua soal sudah dijawab. Selesaikan tes untuk melihat level awalmu.</p>}

      {answer.isPending && <ScoringPlaceholder />}
      {error && <p className="error" role="alert">{error.message}</p>}

      {result && (
        <>
          <ScoreCard result={result} />
          {items.some((i) => i.score === null) && (
            <button type="button" className="primary-btn next-btn" onClick={next} disabled={locked}>
              Soal berikutnya →
            </button>
          )}
        </>
      )}

      <button
        type="button"
        className={current ? 'secondary-btn' : 'primary-btn'}
        onClick={handleFinish}
        disabled={locked}
      >
        {finish.isPending ? 'Menghitung…' : 'Selesaikan tes'}
      </button>
    </main>
  )
}
