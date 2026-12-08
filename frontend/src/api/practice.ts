import { apiFetch } from './client'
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
  /** ada kalau user login dan attempt tersimpan */
  attempt_id?: number
}

/** Target = materi dari DB (teks diambil server) atau kalimat bebas. */
export type ScoreTarget = { materialId: number } | { text: string }

export function scoreAttempt(audio: Blob, target: ScoreTarget): Promise<ScoreResult> {
  const form = new FormData()
  form.append('audio', audio, `recording.${extensionFor(audio.type)}`)
  if ('materialId' in target) form.append('material_id', String(target.materialId))
  else form.append('target', target.text)
  return apiFetch<ScoreResult>('/api/practice/score', { method: 'POST', body: form })
}

/** Satu baris tabel attempts (GET /api/practice/attempts). */
export type Attempt = {
  id: number
  target: string
  transcript: string
  transcript_kana: string
  accuracy: number
  completeness: number
  fluency: number
  total: number
  stt_engine: string
  created_at: string
}

export async function listAttempts(): Promise<Attempt[]> {
  const res = await apiFetch<{ attempts: Attempt[] }>('/api/practice/attempts')
  return res.attempts
}
