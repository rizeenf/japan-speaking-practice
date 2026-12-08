import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link } from 'react-router'

import { scoreAttempt, type ScoreResult } from '../../api/practice'
import { extensionFor } from '../../api/speech'
import { Furigana } from '../../components/Furigana'
import { Recorder } from '../../components/Recorder'
import { ScoreCard } from '../../components/ScoreCard'
import { useLocalStorage } from '../../hooks/useLocalStorage'
import { useAuth } from '../auth/AuthContext'
import { EVAL_SENTENCES } from './evalSentences'

export function TranscribePage() {
  const [index, setIndex] = useState(0)
  const [audio, setAudio] = useState<Blob | null>(null)
  const [audioUrl, setAudioUrl] = useState<string | null>(null)
  const [result, setResult] = useState<ScoreResult | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [showFurigana, setShowFurigana] = useLocalStorage('showFurigana', true)
  const { user } = useAuth()
  const queryClient = useQueryClient()

  const sentence = EVAL_SENTENCES[index]
  const total = EVAL_SENTENCES.length

  // Lepas object URL lama supaya tidak bocor memori.
  useEffect(() => {
    return () => {
      if (audioUrl) URL.revokeObjectURL(audioUrl)
    }
  }, [audioUrl])

  async function handleRecorded(recorded: Blob) {
    setAudio(recorded)
    setAudioUrl(URL.createObjectURL(recorded))
    setResult(null)
    setError(null)
    setLoading(true)
    try {
      const res = await scoreAttempt(recorded, sentence.text)
      setResult(res)
      // Attempt baru tersimpan: tandai cache riwayat basi supaya di-fetch ulang.
      if (res.attempt_id) void queryClient.invalidateQueries({ queryKey: ['attempts'] })
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Terjadi kesalahan.')
    } finally {
      setLoading(false)
    }
  }

  function goTo(next: number) {
    setIndex((next + total) % total)
    setAudio(null)
    setAudioUrl(null)
    setResult(null)
    setError(null)
  }

  return (
    <main className="page">
      <h1>Latihan bicara</h1>
      <p className="muted">Baca kalimat di bawah dengan suara jelas, lalu lihat skor dan mora mana yang perlu diperbaiki.</p>
      {!user && (
        <p className="muted">
          Mode tamu: skor tidak disimpan. <Link to="/login">Masuk</Link> untuk menyimpan riwayat.
        </p>
      )}

      <section className="card">
        <div className="card-header">
          <p className="muted">
            Kalimat {index + 1} / {total} · fokus: {sentence.focus}
          </p>
          <label className="switch">
            <input type="checkbox" checked={showFurigana} onChange={(e) => setShowFurigana(e.target.checked)} />
            Furigana
          </label>
        </div>
        <p className="target" lang="ja">
          <Furigana text={sentence.ruby} show={showFurigana} />
        </p>
        <p className="muted">{sentence.meaning}</p>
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

      {audio && audioUrl && (
        <section className="card">
          <h2>Rekamanmu</h2>
          <audio controls src={audioUrl} />
          <a className="link-btn" href={audioUrl} download={`${sentence.id}.${extensionFor(audio.type)}`}>
            Simpan rekaman ({sentence.id}.{extensionFor(audio.type)})
          </a>
        </section>
      )}

      {loading && <p aria-live="polite">Menilai ucapan… (bisa sampai 10–20 detik)</p>}

      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}

      {result && <ScoreCard result={result} />}
    </main>
  )
}
