import type { AttemptResult, ScoreResult } from '../../api/practice'
import { ScoreCard } from '../../components/ScoreCard'
import { RewardSummary } from '../progress/RewardSummary'

/** Hasil penilaian: info simpan/rekor (login), drill selesai, ScoreCard, lalu reward. */
export function AttemptFeedback({ result }: { result: ScoreResult | AttemptResult }) {
  return (
    <>
      {'attempt_id' in result && (
        <p className={result.new_best ? 'best-banner' : 'muted'} aria-live="polite">
          {result.new_best
            ? result.prev_best === null
              ? 'Tersimpan. Ini skor pertamamu untuk materi ini.'
              : `Rekor baru! Sebelumnya ${Math.round(result.prev_best)}.`
            : `Tersimpan. Skor terbaikmu tetap ${Math.round(result.prev_best ?? 0)}.`}
        </p>
      )}

      {'drill' in result && result.drill && (
        <p className="best-banner" aria-live="polite">
          🎯 Drill harian N{result.drill.level} selesai!{result.drill.coins > 0 && ` +${result.drill.coins} coin`}
        </p>
      )}

      <ScoreCard result={result} />

      {'reward' in result && <RewardSummary reward={result.reward} />}
    </>
  )
}
