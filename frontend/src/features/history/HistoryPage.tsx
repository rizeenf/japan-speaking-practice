import { useQuery } from '@tanstack/react-query'

import { listAttempts } from '../../api/practice'
import { formatRelative } from './formatRelative'

/** Ambang sama dengan verdict di ScoreCard. */
function scoreTone(total: number): 'good' | 'fair' | 'poor' {
  if (total >= 90) return 'good'
  if (total >= 70) return 'fair'
  return 'poor'
}

export function HistoryPage() {
  // useQuery: fetch + cache + status loading/error. queryKey dipakai juga
  // untuk invalidasi setelah attempt baru (lihat TranscribePage).
  const { data, isPending, error, dataUpdatedAt } = useQuery({ queryKey: ['attempts'], queryFn: listAttempts })
  // Acuan "sekarang" = waktu data terakhir diambil (stabil antar render).
  const now = new Date(dataUpdatedAt)

  return (
    <main className="page">
      <h1>Riwayat latihan</h1>
      {isPending && <p className="muted">Memuat…</p>}
      {error && <p className="error">{error.message}</p>}
      {data && data.length === 0 && <p className="muted">Belum ada latihan. Coba rekam satu kalimat dulu.</p>}
      {data && data.length > 0 && (
        <>
          <p className="muted">{data.length} latihan terakhir</p>
          <ul className="history">
            {data.map((a) => {
              const created = new Date(a.created_at)
              const total = Math.round(a.total)
              return (
                <li key={a.id} className="card history-item">
                  <div className="history-text">
                    <p className="history-target" lang="ja">{a.target}</p>
                    <p className="muted" lang="ja">
                      Terdengar: {a.transcript || '(tidak ada ucapan)'}
                    </p>
                    <time className="muted history-time" dateTime={a.created_at} title={created.toLocaleString('id-ID')}>
                      {formatRelative(created, now)}
                    </time>
                  </div>
                  <span className={`score-badge score-${scoreTone(a.total)}`} aria-label={`Skor ${total} dari 100`}>
                    {total}
                  </span>
                </li>
              )
            })}
          </ul>
        </>
      )}
    </main>
  )
}
