// Ikon garis kecil (inline SVG, tanpa library). Ukuran mengikuti font tombol.
const base = {
  viewBox: '0 0 24 24',
  width: '1.25em',
  height: '1.25em',
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth: 2,
  strokeLinecap: 'round',
  strokeLinejoin: 'round',
  'aria-hidden': true,
} as const

export const IconMic = () => (
  <svg {...base}>
    <rect x="9" y="3" width="6" height="11" rx="3" />
    <path d="M5 11a7 7 0 0 0 14 0M12 18v3" />
  </svg>
)

export const IconStop = () => (
  <svg {...base}>
    <rect x="6" y="6" width="12" height="12" rx="2" fill="currentColor" />
  </svg>
)

export const IconSpeaker = () => (
  <svg {...base}>
    <path d="M11 5 6 9H3v6h3l5 4z" fill="currentColor" />
    <path d="M15.5 8.5a5 5 0 0 1 0 7M18.5 5.5a9 9 0 0 1 0 13" />
  </svg>
)

export const IconPlay = () => (
  <svg {...base}>
    <path d="M7 4.5v15l12-7.5z" fill="currentColor" />
  </svg>
)

export const IconChevron = () => (
  <svg {...base}>
    <path d="m6 9 6 6 6-6" />
  </svg>
)

export const IconCheck = () => (
  <svg {...base}>
    <path d="m5 12 5 5 9-10" />
  </svg>
)

/** Lingkaran berputar untuk status "sedang diproses". */
export const Spinner = () => <span className="spinner" aria-hidden />

/** Tiga batang bergerak: tanda audio sedang diputar. */
export const EqBars = () => (
  <span className="eq" aria-hidden>
    <span />
    <span />
    <span />
  </span>
)
