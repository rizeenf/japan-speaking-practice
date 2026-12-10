import { ApiError, apiFetch } from './client'
import type { Material } from './materials'
import type { ScoreResult } from './practice'
import { extensionFor } from './speech'

export type PlacementItem = {
  material: Material
  /** skor terakhir soal ini; null = belum dijawab */
  score: number | null
}

export type PlacementLevel = {
  level: number
  /** rata-rata; soal yang belum dijawab dihitung 0 */
  avg: number
  answered: number
  total: number
  passed: boolean
}

export type Placement = {
  id: number
  per_level: number
  pass_score: number
  finished: boolean
  /** null sampai tes selesai */
  result_level: number | null
  /** urut N5 → N1 */
  items: PlacementItem[]
  levels: PlacementLevel[]
}

export type PlacementAnswer = ScoreResult & { placement: Placement }

/** Tes terakhir; null kalau belum pernah ikut. */
export async function getLatestPlacement(): Promise<Placement | null> {
  try {
    return await apiFetch<Placement>('/api/placement/latest')
  } catch (e) {
    if (e instanceof ApiError && e.status === 404) return null
    throw e
  }
}

export function startPlacement(): Promise<Placement> {
  return apiFetch<Placement>('/api/placement', { method: 'POST' })
}

export function answerPlacement(testId: number, materialId: number, audio: Blob): Promise<PlacementAnswer> {
  const form = new FormData()
  form.append('audio', audio, `recording.${extensionFor(audio.type)}`)
  form.append('material_id', String(materialId))
  return apiFetch<PlacementAnswer>(`/api/placement/${testId}/answers`, { method: 'POST', body: form })
}

export function finishPlacement(testId: number): Promise<Placement> {
  return apiFetch<Placement>(`/api/placement/${testId}/finish`, { method: 'POST' })
}
