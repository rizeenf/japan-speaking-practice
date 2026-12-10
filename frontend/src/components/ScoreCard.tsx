import { useEffect, useRef } from 'react'

import type { MoraResult, ScoreResult } from '../api/practice'

const STATUS_LABEL: Record<MoraResult['status'], string> = {
  ok: 'benar',
  wrong: 'salah',
  missing: 'terlewat',
}

function verdict(total: number): string {
  if (total >= 90) return 'Luar biasa!'
  if (total >= 70) return 'Bagus, sedikit lagi.'
  if (total >= 40) return 'Lumayan, coba ulangi.'
  return 'Coba lagi pelan-pelan.'
}

type Props = { result: ScoreResult }

export function ScoreCard({ result }: Props) {
  const mistakes = result.morae.filter((m) => m.status !== 'ok').length
  const ref = useRef<HTMLElement>(null)

  // Hasil baru → bawa ke layar. Di ponsel kartu skor ada di bawah lipatan,
  // jadi tanpa ini user tidak melihat hasilnya setelah berhenti merekam.
  useEffect(() => {
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    ref.current?.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' })
  }, [result])

  return (
    <section ref={ref} className="card score-card" aria-labelledby="score-title">
      <h2 id="score-title">Skor</h2>
      <div className="score-total">
        <span className="score-number">{Math.round(result.total)}</span>
        <span className="muted">/ 100 · {verdict(result.total)}</span>
      </div>

      <dl className="score-parts">
        <ScorePart label="Akurasi" value={result.accuracy} />
        <ScorePart label="Kelengkapan" value={result.completeness} />
        <ScorePart label="Kelancaran" value={result.fluency} />
      </dl>

      <h2>Per mora</h2>
      <p className="mora-row" lang="ja">
        {result.morae.map((m, i) => (
          <span
            key={i}
            className={`mora mora-${m.status}`}
            title={m.status === 'wrong' ? `terdengar: ${m.heard}` : STATUS_LABEL[m.status]}
          >
            {m.mora}
            {m.status === 'wrong' && <small className="mora-heard">{m.heard}</small>}
          </span>
        ))}
      </p>
      <p className="muted mora-legend">
        <span className="mora mora-ok">ア</span> benar · <span className="mora mora-wrong">ア</span> salah (di bawahnya
        yang terdengar) · <span className="mora mora-missing">ア</span> terlewat
        {result.extra > 0 && ` · ${result.extra} mora tambahan`}
      </p>
      {mistakes === 0 && result.extra === 0 && <p>Semua mora terucap dengan benar.</p>}

      <h2>Yang terdengar</h2>
      <p className="transcript" lang="ja">
        {result.transcript || <span className="muted">(tidak ada ucapan terdeteksi)</span>}
      </p>
      <p className="muted">Durasi: {result.duration.toFixed(1)} detik</p>
    </section>
  )
}

function ScorePart({ label, value }: { label: string; value: number }) {
  return (
    <div className="score-part">
      <dt className="muted">{label}</dt>
      <dd>
        <meter min={0} max={100} low={40} high={70} optimum={100} value={value} />
        <span className="score-part-value">{Math.round(value)}</span>
      </dd>
    </div>
  )
}
