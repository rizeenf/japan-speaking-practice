// Format furigana ringkas: 漢字{かな}. Contoh: '毎朝{まいあさ}コーヒー'.
// Bacaan berlaku untuk deretan kanji tepat sebelum kurung kurawal.
const PATTERN = /([々一-鿿]+)\{([^}]+)\}/g

export type FuriganaPart = { base: string; reading?: string }

export function parseFurigana(input: string): FuriganaPart[] {
  const parts: FuriganaPart[] = []
  let last = 0
  for (const m of input.matchAll(PATTERN)) {
    const start = m.index ?? 0
    if (start > last) parts.push({ base: input.slice(last, start) })
    parts.push({ base: m[1], reading: m[2] })
    last = start + m[0].length
  }
  if (last < input.length) parts.push({ base: input.slice(last) })
  return parts
}

export function stripFurigana(input: string): string {
  return input.replace(PATTERN, '$1')
}
