export type MysteryBoxPeriod = 'lifetime' | 'month' | 'last30' | 'custom'
export type MysteryBoxRange = {startInclusive: number; endExclusive: number}

export function localDate(value: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return
  const date = new Date(`${value}T00:00:00`)
  const [year, month, day] = value.split('-').map(Number)
  if (date.getFullYear() === year && date.getMonth() === month - 1 && date.getDate() === day) return date
}

export function mysteryBoxRange(period: MysteryBoxPeriod, now: Date, from = '', through = ''): MysteryBoxRange | undefined {
  let start: Date | undefined
  let end: Date | undefined
  const year = now.getFullYear()
  const month = now.getMonth()
  const day = now.getDate()
  switch (period) {
    case 'lifetime': return
    case 'month':
      start = new Date(year, month, 1)
      end = new Date(year, month, day + 1)
      break
    case 'last30':
      start = new Date(year, month, day - 29)
      end = new Date(year, month, day + 1)
      break
    case 'custom':
      start = localDate(from)
      end = localDate(through)
      if (!start || !end || start > end) return
      end.setDate(end.getDate() + 1)
      end.setHours(0, 0, 0, 0)
      break
  }
  return {startInclusive: start.getTime() / 1000, endExclusive: end.getTime() / 1000}
}

export function mysteryBoxRangeLabel(range: MysteryBoxRange, formatter: Intl.DateTimeFormat) {
  const start = range.startInclusive * 1000
  const end = range.endExclusive * 1000 - 1
  const native = formatter as Intl.DateTimeFormat & {formatRange?: (from: number, through: number) => string}
  if (native.formatRange) return native.formatRange(start, end)
  const first = formatter.format(start)
  const last = formatter.format(end)
  return first === last ? first : `${first} – ${last}`
}
