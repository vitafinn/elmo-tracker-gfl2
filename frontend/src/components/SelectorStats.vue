<script setup lang="ts">
import {computed, nextTick, ref, useId} from 'vue'
import {useI18n} from 'vue-i18n'
import type {handler} from '../../wailsjs/go/models'
import {bannerPeriodsMessages} from '../i18n/bannerPeriods'
import {validBannerDate} from '../utils/bannerDeadlines'

const props = defineProps<{info: handler.PoolInfo; bannerId?: number; detailed?: boolean}>()
const emit = defineEmits<{choose: [period: {id: number; name: string} | undefined]}>()
const {t, locale} = useI18n({useScope: 'local', messages: bannerPeriodsMessages, fallbackLocale: 'en'})
const {t: globalText} = useI18n({useScope: 'global'})

const comparisonId = useId()
const open = ref(false)
const controls = ref<HTMLElement>()
const allBanners = ref<HTMLButtonElement>()
const picker = ref<HTMLButtonElement>()
const comparison = ref<HTMLElement>()
const periods = computed(() => props.info.bannerPeriods ?? [])
const selected = computed(() => periods.value.find(period => period.id === props.bannerId))
const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const shortDate = computed(() => new Intl.DateTimeFormat(formatLocale.value, {
  year: 'numeric', month: 'short', day: 'numeric',
}))
const fullDate = computed(() => new Intl.DateTimeFormat(formatLocale.value, {
  year: 'numeric', month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit', second: '2-digit',
}))
const integer = computed(() => new Intl.NumberFormat(formatLocale.value))
const decimal = computed(() => new Intl.NumberFormat(formatLocale.value, {
  minimumFractionDigits: 1, maximumFractionDigits: 1,
}))
const percent = computed(() => new Intl.NumberFormat(formatLocale.value, {
  style: 'percent', maximumFractionDigits: 2,
}))

const count = (value: number) => integer.value.format(value)
const average = (value: number, drops: number) => drops ? decimal.value.format(value) : '—'
const date = (seconds: number, formatter: Intl.DateTimeFormat) => validBannerDate(seconds)
  ? formatter.format(seconds * 1000) : globalText('selector.unknownDate')
const periodId = (id: number) => globalText('selector.banner', {id})

function dateInterval(period: handler.BannerPeriod, formatter: Intl.DateTimeFormat) {
  const {startTime, endTime} = period
  const hasStart = validBannerDate(startTime)
  const hasEnd = validBannerDate(endTime)
  if (hasStart && hasEnd && startTime <= endTime) {
    const rangeFormatter = formatter as Intl.DateTimeFormat & {
      formatRange?: (start: number, end: number) => string
    }
    if (typeof rangeFormatter.formatRange === 'function') {
      return rangeFormatter.formatRange(startTime * 1000, endTime * 1000)
    }
    const start = formatter.format(startTime * 1000)
    const end = formatter.format(endTime * 1000)
    return start === end ? start : `${start} – ${end}`
  }
  if (hasStart && !hasEnd) return t('bannerPeriods.startOnly', {date: date(startTime, formatter)})
  if (!hasStart && hasEnd) return t('bannerPeriods.endOnly', {date: date(endTime, formatter)})
  return t('bannerPeriods.datesUnknown')
}

const shortIntervals = computed(() => periods.value.map(period => dateInterval(period, shortDate.value)))
const pickerLabel = computed(() => {
  if (props.bannerId === undefined) return t('bannerPeriods.choose')
  const id = periodId(props.bannerId)
  if (!selected.value) return id
  const period = selected.value
  const interval = shortIntervals.value[periods.value.indexOf(period)]
  const duplicate = shortIntervals.value.indexOf(interval) !== shortIntervals.value.lastIndexOf(interval)
  if (period.status === 'unknown' || !validBannerDate(period.startTime) || !validBannerDate(period.endTime)
    || period.startTime > period.endTime || duplicate) {
    return `${interval} · ${id}`
  }
  return interval
})

function statusLabel(period: handler.BannerPeriod) {
  if (period.status === 'active') return globalText('selector.status.active')
  if (period.status === 'expired') return t('bannerPeriods.ended')
  return t('bannerPeriods.statusUnknown')
}

function pityLabel(period: handler.BannerPeriod) {
  const label = period.status === 'active' ? 'active' : period.status === 'expired' ? 'expired' : 'pending'
  return `${globalText(`selector.${label}`)} ${count(period.tailCount)}`
}

function uncertaintyBadges(period: handler.BannerPeriod) {
  const badges: string[] = []
  if (period.pityEstimated) badges.push(t('bannerPeriods.estimated'))
  if (period.unknownRankCount) badges.push(t('bannerPeriods.unknownRanks', {count: count(period.unknownRankCount)}))
  if (period.unknownOutcomes) badges.push(t('bannerPeriods.unknownOutcomes', {count: count(period.unknownOutcomes)}))
  return badges
}

const fiveStarRate = (period: handler.BannerPeriod) => period.totalCount
  ? percent.value.format(period.rank5Count / period.totalCount) : '—'

function fiveStars(period: handler.BannerPeriod) {
  return t('bannerPeriods.fiveStars', {count: count(period.rank5Count), rate: fiveStarRate(period)})
}

function chanceRolls(period: handler.BannerPeriod) {
  if (!period.targetAttempts) return globalText('selector.noAttempts')
  return t('bannerPeriods.chanceRolls', {
    wins: count(period.targetWins), attempts: count(period.targetAttempts),
    rate: percent.value.format(period.targetWins / period.targetAttempts),
  })
}

async function closeComparison(control = picker.value) {
  open.value = false
  await nextTick()
  control?.focus({preventScroll: true})
  controls.value?.scrollIntoView({block: 'nearest', inline: 'nearest'})
}

async function toggleComparison() {
  if (open.value) {
    await closeComparison()
    return
  }
  open.value = true
  await nextTick()
  const panel = comparison.value
  const firstChoice = panel?.querySelector<HTMLButtonElement>('.banner-period[aria-pressed="true"]')
    ?? panel?.querySelector<HTMLButtonElement>('.banner-period')
  firstChoice?.focus({preventScroll: true})
  if (panel && firstChoice) {
    panel.scrollTop = Math.max(0, firstChoice.offsetTop - (panel.querySelector('header')?.offsetHeight ?? 0))
  }
  panel?.scrollIntoView({block: 'nearest', inline: 'nearest'})
}

// The active-banner shortcut uses this even if the same period was already selected.
defineExpose({focusPicker: () => closeComparison()})

function movePeriod(event: KeyboardEvent) {
  if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return
  if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return
  const panel = comparison.value
  if (!panel) return
  const choices = Array.from(panel.querySelectorAll<HTMLButtonElement>('button.banner-period'))
  const index = choices.indexOf(event.target as HTMLButtonElement)
  if (index < 0) return
  event.preventDefault()
  const last = choices.length - 1
  const next = event.key === 'Home' ? 0 : event.key === 'End' ? last
    : Math.min(last, Math.max(0, index + (event.key === 'ArrowDown' ? 1 : -1)))
  const choice = choices[next]
  choice.focus({preventScroll: true})
  const top = choice.offsetTop - (panel.querySelector('header')?.offsetHeight ?? 0)
  if (top < panel.scrollTop) panel.scrollTop = top
  else if (choice.offsetTop + choice.offsetHeight > panel.scrollTop + panel.clientHeight) {
    panel.scrollTop = choice.offsetTop + choice.offsetHeight - panel.clientHeight
  }
}

function clearPeriod() {
  emit('choose', undefined)
  void closeComparison(allBanners.value)
}

function choosePeriod(period: handler.BannerPeriod) {
  emit('choose', {id: period.id, name: period.name})
  void closeComparison()
}

function escapeComparison(event: KeyboardEvent) {
  if (!open.value) return
  event.stopPropagation()
  event.preventDefault()
  void closeComparison()
}
</script>

<template>
  <div class="banner-scope" @keydown.esc="escapeComparison">
    <div class="banner-scope-line">
      <div ref="controls" class="banner-scope-controls" role="group" :aria-label="t('bannerPeriods.scope')">
        <button ref="allBanners" type="button" class="banner-scope-all" :aria-pressed="bannerId === undefined" @click="clearPeriod">
          {{ t('bannerPeriods.all') }}
        </button>
        <button ref="picker" type="button" class="banner-scope-picker" :aria-pressed="bannerId !== undefined"
          :aria-label="bannerId === undefined ? undefined : t('bannerPeriods.change', {period: pickerLabel})"
          :aria-expanded="open" :aria-controls="comparisonId" :title="t('bannerPeriods.comparison')" @click="toggleComparison">
          <span>{{ pickerLabel }}</span><span aria-hidden="true">{{ open ? '▴' : '▾' }}</span>
        </button>
      </div>
      <div v-if="selected" class="banner-scope-totals" aria-live="polite">
        <strong>{{ t('bannerPeriods.totals') }}</strong>
        <span>{{ t('bannerPeriods.pullCount', {count: count(selected.totalCount)}) }}</span>
        <span>{{ fiveStars(selected) }}</span>
        <span :class="{'period-active': selected.status === 'active'}">{{ pityLabel(selected) }}</span>
        <span v-for="badge in uncertaintyBadges(selected)" :key="badge" class="period-warning">{{ badge }}</span>
      </div>
    </div>

    <div v-if="selected && detailed && !open" class="period-recorded">
      <span>{{ selected.name ? selected.name + ' · ' : '' }}{{ periodId(selected.id) }}</span>
      <span v-if="validBannerDate(selected.startTime) || validBannerDate(selected.endTime)">{{ dateInterval(selected, fullDate) }}</span>
      <span v-if="selected.lastTimestamp">{{ globalText('selector.lastRecorded') }} · {{ date(selected.lastTimestamp, fullDate) }}</span>
      <span v-if="selected.status === 'active' && selected.tailCount > 0">{{ globalText('selector.syncNote') }}</span>
    </div>
    <section v-show="open" :id="comparisonId" ref="comparison" class="banner-comparison" :class="{'compare-detailed': detailed}" :aria-label="t('bannerPeriods.comparison')">
      <template v-if="open">
        <p v-if="!periods.length" class="period-note">{{ t('bannerPeriods.empty') }}</p>
        <template v-else>
          <header class="period-columns" aria-hidden="true">
            <span>{{ globalText('recordedPulls.banner') }}</span>
            <span>{{ t('bannerPeriods.pulls') }}</span>
            <span>5★</span>
            <span>{{ t('bannerPeriods.pity') }}</span>
            <template v-if="detailed">
              <span :title="globalText('selector.average')">{{ t('bannerPeriods.average') }}</span>
              <span :title="globalText('selector.spent')">{{ t('bannerPeriods.spent') }}</span>
              <span :title="globalText('selector.winRate')">{{ t('bannerPeriods.wins') }}</span>
            </template>
          </header>
          <ul class="banner-periods" role="list" @keydown="movePeriod">
            <li v-for="(period, index) in periods" :key="period.id">
              <button type="button" class="banner-period period-columns" :aria-pressed="period.id === bannerId"
                :title="dateInterval(period, fullDate)" @click="choosePeriod(period)">
                <span class="period-heading">
                  <strong>{{ shortIntervals[index] }}</strong>
                  <span class="period-note">{{ period.name ? period.name + ' · ' : '' }}{{ periodId(period.id) }}</span>
                </span>
                <span><span class="sr-only">{{ globalText('gacha.statistic.totalCount') }} </span>{{ count(period.totalCount) }}</span>
                <span><span class="sr-only">{{ globalText('gacha.statistic.rank5Data') }} </span>{{ count(period.rank5Count) }}
                  <span class="period-note">{{ fiveStarRate(period) }}</span>
                </span>
                <span :class="{'period-active': period.status === 'active'}">
                  <span class="sr-only">{{ globalText('poolHeadline.pity') }} </span>{{ period.pityEstimated ? '≈' : '' }}{{ count(period.tailCount) }}
                  <span class="period-note">{{ statusLabel(period) }}</span>
                </span>
                <template v-if="detailed">
                  <span><span class="sr-only">{{ globalText('selector.average') }} </span>{{ average(period.rank5Avg, period.rank5Count) }}</span>
                  <span><span class="sr-only">{{ globalText('selector.spent') }} </span>{{ average(period.rank5Spent, period.rank5Count) }}</span>
                  <span :title="chanceRolls(period)">
                    <span class="sr-only">{{ chanceRolls(period) }}</span>
                    <span v-if="period.targetAttempts" aria-hidden="true">{{ count(period.targetWins) }}/{{ count(period.targetAttempts) }}
                      <span class="period-note">{{ percent.format(period.targetWins / period.targetAttempts) }}</span>
                    </span>
                    <span v-else aria-hidden="true">—</span>
                  </span>
                </template>
                <span class="period-arrow" aria-hidden="true">{{ period.id === bannerId ? '✓' : '›' }}</span>
                <span v-if="period.unknownRankCount || period.unknownOutcomes || period.pityEstimated" class="period-warning period-issues">
                  {{ uncertaintyBadges(period).join(' · ') }}
                </span>
              </button>
            </li>
          </ul>
        </template>
      </template>
    </section>
  </div>
</template>

<style scoped>
.banner-scope { min-width:0; font-variant-numeric:tabular-nums; font-size:.92rem; line-height:1.4 }
.banner-scope-line,.banner-scope-totals { display:flex; flex-wrap:wrap; align-items:center; gap:.45rem 1rem }
.banner-scope-controls {
  display:inline-flex; align-items:stretch; min-width:0; max-width:100%; gap:2px;
  padding:3px; border:1px solid var(--ui-control-border); border-radius:10px; background:var(--ui-input);
}
.banner-scope-controls button,.banner-period {
  color:var(--ui-text); overflow-wrap:anywhere; cursor:pointer;
}
.banner-scope-controls button {
  display:flex; align-items:center; justify-content:center; gap:.5rem;
  min-height:36px; min-width:0; padding:.25rem .75rem; border:1px solid transparent; border-radius:6px;
}
.banner-scope-all { flex:none }
.banner-scope-picker { flex:1; min-inline-size:min(10rem,100%); justify-content:space-between }
.banner-scope-controls button:hover,.banner-period:hover { background:var(--ui-raised); color:var(--ui-action) }
.banner-scope-controls button[aria-pressed=true] {
  border-color:var(--ui-action); background:var(--ui-selected); font-weight:650;
}
.banner-scope-controls button:focus-visible,.banner-period:focus-visible { outline:2px solid var(--ui-focus); outline-offset:-2px }
.banner-scope-totals { flex:1 1 24rem; gap:.25rem .85rem; color:var(--ui-muted); font-size:.87rem; overflow-wrap:anywhere }
.banner-scope-totals strong { font-weight:600; color:var(--ui-text) }
.period-active,.period-active .period-note { color:var(--ui-success) }
.period-warning { color:var(--ui-warning) }
.banner-comparison {
  position:relative; margin-top:.5rem; border:1px solid var(--ui-border); border-radius:10px;
  background:var(--ui-surface); max-block-size:min(26rem,44vh); overflow:auto; scroll-padding-block-start:3rem;
}
.banner-comparison > p { padding:1rem }
.period-columns {
  display:grid; grid-template-columns:minmax(0,2.2fr) minmax(0,.8fr) minmax(0,1fr) minmax(0,1.15fr) 1rem;
  width:100%; padding:.6rem .9rem; text-align:end; align-items:center; gap:.35rem .8rem; overflow-wrap:anywhere;
}
.compare-detailed .period-columns {
  grid-template-columns:minmax(0,2.6fr) minmax(0,.75fr) minmax(0,.85fr) minmax(0,1fr) repeat(2,minmax(0,1.05fr)) minmax(0,.9fr) 1rem;
}
.period-columns > :first-child { text-align:start }
header.period-columns { position:sticky; inset-block-start:0; z-index:1; background:var(--ui-raised); color:var(--ui-muted); font-size:.85rem }
.banner-periods { list-style:none; margin:0; padding:0 }
.banner-period { border-block-start:1px solid var(--ui-border); font-variant-numeric:tabular-nums }
.banner-period[aria-pressed=true] { background:var(--ui-selected) }
.period-heading strong { font-weight:600 }
.period-note,.period-recorded,.period-issues { display:block; font-size:.83rem }
.period-note,.period-recorded { color:var(--ui-muted) }
.period-arrow { color:var(--ui-action); font-size:1.15rem }
.period-issues { grid-column:1 / -1; text-align:start }
.period-recorded { margin-top:.4rem; overflow-wrap:anywhere; display:flex; flex-wrap:wrap; align-items:baseline; gap:.25rem 1rem }
@container pool-page (max-width:52rem) {
  .compare-detailed .period-columns { padding-inline:.5rem; column-gap:.45rem; font-size:.84rem }
  .compare-detailed .period-note { font-size:.78rem }
}
@container pool-page (max-width:44rem) {
  .period-columns { gap:.35rem .5rem; padding:.55rem .6rem }
  .banner-scope-totals { flex-basis:100% }
}
</style>
