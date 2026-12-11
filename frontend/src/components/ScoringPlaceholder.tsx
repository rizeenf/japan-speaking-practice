import { Spinner } from './icons'

/** Pengganti kartu skor selama rekaman dinilai server. */
export function ScoringPlaceholder() {
  return (
    <section className="card scoring-placeholder" aria-live="polite">
      <Spinner />
      <span>Menilai ucapan…</span>
    </section>
  )
}
