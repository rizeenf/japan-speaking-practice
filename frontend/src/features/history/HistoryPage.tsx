import { useQuery } from '@tanstack/react-query'

import { getStats, listAttempts, listBest, type Attempt, type MaterialBest } from '../../api/practice'
import { Furigana } from '../../components/Furigana'
import { useLocalStorage } from '../../hooks/useLocalStorage'
import { formatRelative } from './formatRelative'

/** Ambang sama dengan verdict di ScoreCard. */
function scoreTone(total: number): 'good' | 'fair' | 'poor' {
  if (total >= 90) return 'good'
  if (total >= 70) return 'fair'
  return 'poor'
}

export function ScoreBadge({ total }: { total: number }) {
  const rounded = Math.round(total)
  return (
    <span className={`score-badge score-${scoreTone(total)}`} aria-label={`Skor ${rounded} dari 100`}>
      {rounded}
    </span>
  )
}

type Tab = 'recent' | 'best'

export function HistoryPage() {
  const [tab, setTab] = useLocalStorage<Tab>('historyTab', 'recent')

  return (
    <main className="page">
      <h1>Riwayat latihan</h1>
      <StatsCard />
      <div className="tabs" role="tablist">
        <button type="button" role="tab" aria-selected={tab === 'recent'} onClick={() => setTab('recent')}>
          Terbaru
        </button>
        <button type="button" role="tab" aria-selected={tab === 'best'} onClick={() => setTab('best')}>
          Skor terbaik per materi
        </button>
      </div>
      {tab === 'recent' ? <RecentList /> : <BestList />}
    </main>
  )
}

function StatsCard() {
  const { data } = useQuery({ queryKey: ['stats'], queryFn: getStats })
  if (!data) return null
  return (
    <section className="card stats" aria-label="Ringkasan 7 hari terakhir">
      <div>
        <span className="stat-number">{data.attempts > 0 ? Math.round(data.avg_total) : '–'}</span>
        <span className="muted">rata-rata skor</span>
      </div>
      <div>
        <span className="stat-number">{data.attempts}</span>
        <span className="muted">latihan</span>
      </div>
      <div>
        <span className="stat-number">{data.active_days}/7</span>
        <span className="muted">hari aktif</span>
      </div>
      <p className="muted stats-caption">7 hari terakhir</p>
    </section>
  )
}

function RecentList() {
  // useQuery: fetch + cache + status loading/error. queryKey dipakai juga
  // untuk invalidasi setelah attempt baru (lihat TranscribePage).
  const { data, isPending, error, dataUpdatedAt } = useQuery({ queryKey: ['attempts'], queryFn: listAttempts })
  // Acuan "sekarang" = waktu data terakhir diambil (stabil antar render).
  const now = new Date(dataUpdatedAt)

  if (isPending) return <p className="muted">Memuat…</p>
  if (error) return <p className="error">{error.message}</p>
  if (data.length === 0) return <p className="muted">Belum ada latihan. Coba rekam satu kalimat dulu.</p>

  return (
    <>
      <p className="muted">{data.length} latihan terakhir</p>
      <ul className="history">
        {data.map((a) => (
          <AttemptItem key={a.id} attempt={a} now={now} />
        ))}
      </ul>
    </>
  )
}

function AttemptItem({ attempt: a, now }: { attempt: Attempt; now: Date }) {
  const created = new Date(a.created_at)
  const hasMistake = a.morae.some((m) => m.status !== 'ok')
  return (
    <li className="card history-item">
      <div className="history-text">
        <p className="history-target" lang="ja">{a.target}</p>
        {/* Attempt lama (sebelum fase 5) tidak punya data mora. */}
        {hasMistake && (
          <p className="mora-row mora-row-small" lang="ja">
            {a.morae.map((m, i) => (
              <span key={i} className={`mora mora-${m.status}`} title={m.status === 'wrong' ? `terdengar: ${m.heard}` : undefined}>
                {m.mora}
              </span>
            ))}
          </p>
        )}
        <p className="muted" lang="ja">
          Terdengar: {a.transcript || '(tidak ada ucapan)'}
        </p>
        <time className="muted history-time" dateTime={a.created_at} title={created.toLocaleString('id-ID')}>
          {formatRelative(created, now)}
        </time>
      </div>
      <ScoreBadge total={a.total} />
    </li>
  )
}

function BestList() {
  const { data, isPending, error, dataUpdatedAt } = useQuery({ queryKey: ['best'], queryFn: listBest })
  const now = new Date(dataUpdatedAt)

  if (isPending) return <p className="muted">Memuat…</p>
  if (error) return <p className="error">{error.message}</p>
  if (data.length === 0) return <p className="muted">Belum ada materi yang dilatih.</p>

  return (
    <>
      <p className="muted">{data.length} materi pernah dilatih</p>
      <ul className="history">
        {data.map((b) => (
          <BestItem key={b.material_id} best={b} now={now} />
        ))}
      </ul>
    </>
  )
}

function BestItem({ best: b, now }: { best: MaterialBest; now: Date }) {
  const last = new Date(b.last_at)
  return (
    <li className="card history-item">
      <div className="history-text">
        <p className="history-target" lang="ja">
          <Furigana text={b.ruby || b.text} show />
        </p>
        <p className="muted history-time">
          N{b.jlpt_level} · {b.attempts}× latihan · terakhir {formatRelative(last, now)}
        </p>
      </div>
      <ScoreBadge total={b.best_total} />
    </li>
  )
}
