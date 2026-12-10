import { apiFetch } from './client'
import type { Material } from './materials'

export type DrillItem = {
  material: Material
  /** skor terbaik hari ini; null = belum dikerjakan */
  best_today: number | null
  passed: boolean
}

/** Drill harian (GET /api/drills/today). Sama untuk semua user di level dan tanggal itu. */
export type Drill = {
  /** "YYYY-MM-DD", zona waktu user */
  date: string
  level: number
  /** skor minimal supaya satu item lulus */
  pass_score: number
  /** hadiah coin kalau selesai (sekali per hari) */
  coins: number
  done: number
  total: number
  completed: boolean
  coins_earned: number
  /** false = coin drill hari ini sudah diambil (dari level mana pun) */
  reward_available: boolean
  items: DrillItem[]
}

/** Drill yang baru selesai karena satu attempt (bagian dari respons attempt). */
export type DrillCompletion = { level: number; date: string; coins: number }

export function getTodayDrill(level: number): Promise<Drill> {
  return apiFetch<Drill>(`/api/drills/today?level=${level}`)
}
