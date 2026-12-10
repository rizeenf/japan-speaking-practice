import type { MaterialKind } from '../../api/materials'

export const LEVELS = [5, 4, 3, 2, 1]

// Pasangan minimal disembunyikan di semua fitur: ASR belum bisa menilainya
// dengan adil (audio VOICEVOX sendiri hanya 12/50 ≥ 90, lihat Status fase 7).
// Materinya tetap ada di DB; tambahkan lagi di sini kalau penilaiannya sudah benar.
export const KINDS: { value: MaterialKind; label: string }[] = [
  { value: 'sentence', label: 'Kalimat' },
  { value: 'word', label: 'Kata' },
]

/** Jenis dari localStorage bisa saja yang sudah disembunyikan → kembali ke kalimat. */
export function visibleKind(kind: MaterialKind): MaterialKind {
  return KINDS.some((k) => k.value === kind) ? kind : 'sentence'
}
