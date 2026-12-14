import {computed, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'

const minute = 60_000
const hour = 60 * minute
const day = 24 * hour
const deadlineThresholds = [
  ['red', hour],
  ['coral', 6 * hour],
  ['orange', day],
  ['gold', 3 * day],
  ['blue', 7 * day],
] as const

export function validBannerDate(seconds: number) {
  return Number.isSafeInteger(seconds) && seconds > 0 && seconds < 253402300800
}

export function commonBannerDeadline(ends: readonly number[], minimum = 2) {
  const end = ends[0]
  if (ends.length >= minimum && validBannerDate(end) && ends.every(value => value === end)) return end
}

// The in-game schedule includes the entire final second.
const cutoff = (end: number) => (end + 1) * 1000

export function deadlineTone(end: number, now: number) {
  if (!validBannerDate(end)) return 'normal'
  const remaining = cutoff(end) - now
  if (remaining <= 0) return 'ended'
  return deadlineThresholds.find(([, threshold]) => remaining <= threshold)?.[0] ?? 'normal'
}

export function useBannerDeadlines(endTimes: () => readonly number[]) {
  const {t, locale} = useI18n()
  const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
  const closingDate = computed(() => new Intl.DateTimeFormat(formatLocale.value, {
    year: 'numeric', month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit',
    second: '2-digit', timeZoneName: 'short',
  }))
  const units = computed(() => {
    const format = (unit: string) => new Intl.NumberFormat(formatLocale.value, {style: 'unit', unit, unitDisplay: 'narrow'})
    return {day: format('day'), hour: format('hour'), minute: format('minute')}
  })
  const now = ref(Date.now())
  watch(endTimes, (ends, _previous, onCleanup) => {
    const cutoffs = ends.filter(validBannerDate).map(cutoff)
    let timer: ReturnType<typeof setTimeout> | undefined
    function update() {
      now.value = Date.now()
      let delay = Infinity
      for (const time of cutoffs) {
        const remaining = time - now.value
        if (remaining <= 0) continue
        const nextMinute = remaining < minute ? remaining : remaining % minute + 1
        delay = Math.min(delay, nextMinute, remaining)
        for (const [, threshold] of deadlineThresholds) {
          if (remaining > threshold) delay = Math.min(delay, remaining - threshold)
        }
      }
      if (Number.isFinite(delay)) timer = setTimeout(update, delay)
    }
    onCleanup(() => clearTimeout(timer))
    update()
  }, {immediate: true})

  function remaining(end: number) {
    const minutes = Math.floor((cutoff(end) - now.value) / minute)
    if (minutes < 1) return t('poolHeadline.lessThanMinute')
    const days = Math.floor(minutes / 1440)
    const hours = Math.floor(minutes / 60) % 24
    const rest = minutes % 60
    const format = units.value
    if (days) return hours ? `${format.day.format(days)} ${format.hour.format(hours)}` : format.day.format(days)
    if (hours) return rest ? `${format.hour.format(hours)} ${format.minute.format(rest)}` : format.hour.format(hours)
    return format.minute.format(rest)
  }

  return {
    hasEnded: (end: number) => validBannerDate(end) && now.value >= cutoff(end),
    endingSoon: (end: number) => {
      const time = cutoff(end) - now.value
      return validBannerDate(end) && time > 0 && time <= day
    },
    tone: (end: number) => deadlineTone(end, now.value),
    remaining,
    localClosingTime: (end: number) => closingDate.value.format(end * 1000),
  }
}
