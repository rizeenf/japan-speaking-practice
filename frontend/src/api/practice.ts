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
}

export function scoreAttempt(audio: Blob, target: string): Promise<ScoreResult> {
  const form = new FormData()
  form.append('audio', audio, `recording.${extensionFor(audio.type)}`)
  form.append('target', target)
  return apiFetch<ScoreResult>('/api/practice/score', { method: 'POST', body: form })
}
