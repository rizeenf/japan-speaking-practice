import { API_URL, apiFetch } from './client'

export type MaterialKind = 'sentence' | 'word' | 'minimal_pair'

/** Satu materi latihan (GET /api/materials). */
export type Material = {
  id: number
  jlpt_level: number
  kind: MaterialKind
  text: string
  /** teks dengan furigana 漢字{かな} */
  ruby: string
  kana: string
  meaning_id: string
  /** path relatif ke API, mis. /audio/12.wav; tidak ada kalau belum digenerate */
  audio_url?: string
  tags: string[]
}

export async function listMaterials(level: number, kind: MaterialKind): Promise<Material[]> {
  const params = new URLSearchParams({ level: String(level), kind })
  const res = await apiFetch<{ materials: Material[] }>(`/api/materials?${params}`)
  return res.materials
}

export function audioSrc(m: Material): string | null {
  return m.audio_url ? `${API_URL}${m.audio_url}` : null
}
