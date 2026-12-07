import { parseFurigana } from './parseFurigana'

type Props = {
  text: string // format 漢字{かな}
  show: boolean
}

/**
 * Tampilkan teks Jepang dengan furigana (<ruby>).
 * Saat show=false, furigana hanya disembunyikan (bukan dihapus) supaya
 * tinggi baris tidak berubah dan teks tidak "melompat" saat toggle.
 */
export function Furigana({ text, show }: Props) {
  return (
    <span className={show ? undefined : 'furigana-hidden'}>
      {parseFurigana(text).map((p, i) =>
        p.reading ? (
          <ruby key={i}>
            {p.base}
            <rp>(</rp>
            <rt>{p.reading}</rt>
            <rp>)</rp>
          </ruby>
        ) : (
          <span key={i}>{p.base}</span>
        ),
      )}
    </span>
  )
}
