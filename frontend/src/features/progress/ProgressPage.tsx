import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { getProgress, repairStreak, type Level, type ProgressSummary } from '../../api/progress'

export function LevelBar({ level }: { level: Level }) {
  return (
    <div className="level-bar">
      <div className="level-bar-head">
        <strong>Level {level.level}</strong>
        <span className="muted">
          {level.xp_in_level} / {level.xp_for_next} XP
        </span>
      </div>
      <progress max={level.xp_for_next} value={level.xp_in_level} aria-label={`Progres ke level ${level.level + 1}`} />
    </div>
  )
}

const dateFmt = new Intl.DateTimeFormat('id-ID', { weekday: 'long', day: 'numeric', month: 'long' })

/** "2026-12-09" → "Rabu, 9 Desember" (tanggal polos, tanpa geser zona waktu). */
function formatDay(day: string): string {
  const [y, m, d] = day.split('-').map(Number)
  return dateFmt.format(new Date(y, m - 1, d))
}

export function ProgressPage() {
  const { data, error, isPending } = useQuery({ queryKey: ['progress'], queryFn: getProgress })

  return (
    <main className="page">
      <h1>Progres</h1>
      {isPending && <p className="muted">Memuat…</p>}
      {error && (
        <p className="error" role="alert">
          {error.message}
        </p>
      )}
      {data && <ProgressBody data={data} />}
    </main>
  )
}

function ProgressBody({ data }: { data: ProgressSummary }) {
  return (
    <>
      <section className="card">
        <LevelBar level={data.level} />
        <p className="muted">Total {data.xp} XP. XP didapat dari skor terbaik per materi per hari.</p>
      </section>

      <section className="card stats" aria-label="Streak dan coin">
        <div>
          <span className="stat-number">🔥 {data.streak}</span>
          <span className="muted">hari streak</span>
        </div>
        <div>
          <span className="stat-number">{data.longest_streak}</span>
          <span className="muted">streak terpanjang</span>
        </div>
        <div>
          <span className="stat-number">🪙 {data.coins}</span>
          <span className="muted">coin</span>
        </div>
        <span className="stats-caption muted">
          {data.active_today ? 'Hari ini sudah latihan ✓' : 'Belum latihan hari ini'}
          {data.next_milestone &&
            ` · Streak ${data.next_milestone.days} hari pertama: +${data.next_milestone.coins} coin`}
        </span>
      </section>

      {data.repair && <RepairCard repair={data.repair} />}

      <h2>Badge</h2>
      <ul className="badges">
        {data.badges.map((b) => (
          <li key={b.code} className={`card badge ${b.earned_at ? 'badge-earned' : 'badge-locked'}`}>
            <span className="badge-icon" aria-hidden>
              {b.earned_at ? '🏅' : '🔒'}
            </span>
            <div>
              <strong>{b.name}</strong>
              <div className="muted">{b.description}</div>
              {b.earned_at && (
                <div className="muted badge-date">Didapat {new Date(b.earned_at).toLocaleDateString('id-ID')}</div>
              )}
            </div>
          </li>
        ))}
      </ul>
      <p className="muted credit">Zona waktu: {data.timezone}</p>
    </>
  )
}

function RepairCard({ repair }: { repair: NonNullable<ProgressSummary['repair']> }) {
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: repairStreak,
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ['progress'] }),
  })

  return (
    <section className="card repair">
      <strong>Streak bolong di {formatDay(repair.date)}</strong>
      <p className="muted">
        Tebus dengan {repair.cost} coin untuk memulihkan streak menjadi {repair.streak_after} hari. Kesempatan ini
        hilang setelah 48 jam.
      </p>
      <div>
        <button
          type="button"
          className="primary-btn"
          disabled={!repair.can_afford || mutation.isPending}
          onClick={() => mutation.mutate()}
        >
          {mutation.isPending ? 'Menambal…' : `Tambal (${repair.cost} coin)`}
        </button>
        {!repair.can_afford && <span className="muted"> Coin belum cukup.</span>}
      </div>
      {mutation.error && (
        <p className="error" role="alert">
          {mutation.error.message}
        </p>
      )}
    </section>
  )
}
