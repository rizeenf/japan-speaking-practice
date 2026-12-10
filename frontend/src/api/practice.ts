import { apiFetch } from './client'
import type { DrillCompletion } from './drills'
import type { Reward } from './progress'
import { extensionFor } from './speech'

export type MoraStatus = 'ok' | 'wrong' | 'missing'

export type MoraResult = {
  mora: string
  status: MoraStatus
  heard?: string
}

/** Respons POST /api/practice/score. Semua skor 0–100. */
export type ScoreResult = {
  transcript: string
  duration: number
  accuracy: number
  completeness: number
  fluency: number
  total: number
  target_kana: string
  heard_kana: string
  morae: MoraResult[]
  extra: number
}

/** Respons POST /api/practice/attempts: skor + info penyimpanan. */
export type AttemptResult = ScoreResult & {
  attempt_id: number
  /** skor terbaik materi ini sebelum attempt ini; null = attempt pertama / kalimat bebas */
  prev_best: number | null
  new_best: boolean
  reward: Reward
  /** daily drill yang baru selesai karena attempt ini; null = tidak ada */
  drill: DrillCompletion | null
}

/** Target = materi dari DB (teks diambil server) atau kalimat bebas. */
export type ScoreTarget = { materialId: number } | { text: string }

function scoreForm(audio: Blob, target: ScoreTarget): FormData {
  const form = new FormData()
  form.append('audio', audio, `recording.${extensionFor(audio.type)}`)
  if ('materialId' in target) form.append('material_id', String(target.materialId))
  else form.append('target', target.text)
  return form
}

/** Tamu: menilai saja, tidak disimpan. */
export function scoreAttempt(audio: Blob, target: ScoreTarget): Promise<ScoreResult> {
  return apiFetch<ScoreResult>('/api/practice/score', { method: 'POST', body: scoreForm(audio, target) })
}

/** User login: menilai dan menyimpan ke riwayat. */
export function createAttempt(audio: Blob, target: ScoreTarget): Promise<AttemptResult> {
  return apiFetch<AttemptResult>('/api/practice/attempts', { method: 'POST', body: scoreForm(audio, target) })
}

/** Satu baris tabel attempts (GET /api/practice/attempts). */
export type Attempt = {
  id: number
  material_id: number | null
  target: string
  transcript: string
  transcript_kana: string
  accuracy: number
  completeness: number
  fluency: number
  total: number
  stt_engine: string
  morae: MoraResult[]
  created_at: string
}

export async function listAttempts(): Promise<Attempt[]> {
  const res = await apiFetch<{ attempts: Attempt[] }>('/api/practice/attempts')
  return res.attempts
}

/** Skor terbaik per materi (GET /api/practice/best). */
export type MaterialBest = {
  material_id: number
  jlpt_level: number
  kind: string
  text: string
  ruby: string
  best_total: number
  attempts: number
  last_at: string
}

export async function listBest(): Promise<MaterialBest[]> {
  const res = await apiFetch<{ materials: MaterialBest[] }>('/api/practice/best')
  return res.materials
}

/** Ringkasan 7 hari terakhir (GET /api/practice/stats). */
export type PracticeStats = {
  attempts: number
  avg_total: number
  active_days: number
  /** hanya hari yang ada latihan; day = "YYYY-MM-DD" (zona waktu user) */
  days: { day: string; attempts: number; avg_total: number; best_total: number }[]
}

export function getStats(): Promise<PracticeStats> {
  return apiFetch<PracticeStats>('/api/practice/stats')
}
