import type { MaterialKind } from '../../api/materials'

export const LEVELS = [5, 4, 3, 2, 1]

export const KINDS: { value: MaterialKind; label: string }[] = [
  { value: 'sentence', label: 'Kalimat' },
  { value: 'word', label: 'Kata' },
  { value: 'minimal_pair', label: 'Pasangan minimal' },
]
