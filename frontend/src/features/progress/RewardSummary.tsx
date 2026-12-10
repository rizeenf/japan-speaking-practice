import type { Reward } from '../../api/progress'
import { LevelBar } from './ProgressPage'

/** Ringkasan XP/level/streak/badge setelah attempt tersimpan. */
export function RewardSummary({ reward }: { reward: Reward }) {
  return (
    <section className="card reward" aria-live="polite">
      <div className="reward-chips">
        <span className={reward.xp > 0 ? 'chip chip-good' : 'chip'}>
          {reward.xp > 0 ? `+${reward.xp} XP` : '+0 XP'}
        </span>
        <span className="chip">🔥 {reward.streak} hari</span>
        {reward.coins > 0 && <span className="chip chip-good">+{reward.coins} coin</span>}
      </div>
      {reward.xp === 0 && (
        <p className="muted">XP hari ini untuk materi ini sudah diambil dari skor terbaikmu. Lampaui skor itu untuk XP tambahan.</p>
      )}
      {reward.streak_extended && <p>Streak hari ini aman! 🔥</p>}
      {reward.leveled_up && <p className="best-banner">Naik ke level {reward.level.level}! 🎉</p>}
      {reward.new_badges.map((b) => (
        <p key={b.code} className="best-banner">
          🏅 Badge baru: {b.name}
        </p>
      ))}
      <LevelBar level={reward.level} />
    </section>
  )
}
