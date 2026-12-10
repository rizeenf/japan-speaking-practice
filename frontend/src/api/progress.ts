import { apiFetch } from './client'

export type Level = {
  level: number
  /** XP yang sudah terkumpul di level ini */
  xp_in_level: number
  /** XP yang dibutuhkan untuk naik dari level ini */
  xp_for_next: number
}

export type Badge = { code: string; name: string; description: string }

/** Perubahan progres dari satu attempt atau tambal streak. */
export type Reward = {
  xp: number
  total_xp: number
  level: Level
  leveled_up: boolean
  /** coin didapat (milestone streak) */
  coins: number
  total_coins: number
  streak: number
  /** true = attempt pertama hari ini */
  streak_extended: boolean
  new_badges: Badge[]
}

export type ProgressSummary = {
  xp: number
  level: Level
  coins: number
  streak: number
  longest_streak: number
  active_today: boolean
  today: string
  timezone: string
  next_milestone: { days: number; coins: number } | null
  /** null = tidak ada hari bolong yang bisa ditambal */
  repair: { date: string; cost: number; can_afford: boolean; streak_after: number } | null
  badges: (Badge & { earned_at: string | null })[]
}

export function getProgress(): Promise<ProgressSummary> {
  return apiFetch<ProgressSummary>('/api/progress')
}

export function repairStreak(): Promise<Reward & { date: string }> {
  return apiFetch('/api/progress/repair-streak', { method: 'POST' })
}
