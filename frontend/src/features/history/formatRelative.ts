const rtf = new Intl.RelativeTimeFormat('id-ID', { numeric: 'auto' })

const MINUTE = 60
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR

/** "baru saja", "5 menit yang lalu", "kemarin"; lebih dari seminggu → tanggal. */
export function formatRelative(date: Date, now: Date): string {
  const sec = Math.round((now.getTime() - date.getTime()) / 1000)
  if (sec < 45) return 'baru saja'
  if (sec < HOUR) return rtf.format(-Math.round(sec / MINUTE), 'minute')
  if (sec < DAY) return rtf.format(-Math.round(sec / HOUR), 'hour')
  if (sec < 7 * DAY) return rtf.format(-Math.round(sec / DAY), 'day')
  return date.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
}
