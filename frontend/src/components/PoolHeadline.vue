<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import type {handler} from '../../wailsjs/go/models'

type Pity = {pulls: number; hasFiveStar: boolean; estimated: boolean; overview?: handler.PityOverview}
type ActiveBanner = {id: number; name: string; subtitle?: string; dollName?: string; endTime: number; progress?: Pity; featured?: string}

const props = defineProps<{poolType?: number; info?: handler.PoolInfo; outfit?: handler.OutfitInfo}>()
const {t, locale} = useI18n()
const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const date = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium', timeStyle: 'short'}))
const calendarDate = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium'}))
const validDate = (seconds: number) => Number.isFinite(seconds) && seconds > 0 && seconds < 253402300800
const deadlineDate = computed(() => new Intl.DateTimeFormat(formatLocale.value, {
  year: 'numeric', month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit', timeZoneName: 'short',
}))
const number = computed(() => new Intl.NumberFormat(formatLocale.value))
const duration = computed(() => {
  const format = (unit: string) => new Intl.NumberFormat(formatLocale.value, {style: 'unit', unit, unitDisplay: 'narrow'})
  return {day: format('day'), hour: format('hour'), minute: format('minute')}
})
const selector = computed(() => [6, 7, -6, -7].includes(props.poolType ?? 0))
const sharedPool = computed(() => props.poolType === 3 || props.poolType === 4)
const pityTitle = computed(() => t(sharedPool.value ? 'poolHeadline.sharedPity' : 'poolHeadline.pity'))
const lineupTitle = computed(() => {
  if (props.outfit) return t('poolHeadline.outfitSeasons')
  if (props.poolType === 3) return t('poolHeadline.featuredDolls')
  if (props.poolType === 4) return t('poolHeadline.featuredWeapons')
  return t('poolHeadline.banners')
})
const newestPull = computed(() => {
  if (props.info) return props.info.latestPull
  let latest = 0
  for (const season of props.outfit?.seasons ?? []) {
    for (const record of season.records ?? []) latest = Math.max(latest, record.timestamp || 0)
  }
  return latest
})
const activeBanners = computed<ActiveBanner[]>(() => {
  if (props.outfit) {
    return (props.outfit.seasons ?? []).filter(season => season.status === 'active').map(season => ({
      id: season.id,
      name: season.themeName || season.name,
      dollName: season.dollName,
      subtitle: season.themeName && season.themeName !== season.name ? season.name : undefined,
      endTime: season.endTime,
    }))
  }
  const info = props.info
  if (!info) return []
  if (selector.value) {
    return (info.bannerPeriods ?? []).filter(banner => banner.status === 'active').map(banner => ({
      ...banner,
      subtitle: validDate(banner.startTime) ? t('poolHeadline.openedOn', {date: calendarDate.value.format(banner.startTime * 1000)}) : undefined,
      progress: {pulls: banner.tailCount, hasFiveStar: banner.rank5Count > 0, estimated: banner.pityEstimated, overview: banner.pity},
    }))
  }
  return (info.activeBanners ?? []).map(banner => ({
    ...banner,
    featured: props.poolType === 4 ? banner.pity?.featured : undefined,
  }))
})
const poolPity = computed<Pity | undefined>(() => {
  const info = props.info
  const type = props.poolType
  if (!info || (!info.totalCount && !activeBanners.value.length) || ![1, 2, 3, 4, 5].includes(type ?? 0)) return
  return {
    pulls: info.storedCount,
    hasFiveStar: info.rank5Count > 0,
    estimated: info.pityEstimated,
    overview: sharedPool.value || type === 1 ? info.pity : undefined,
  }
})

const now = ref(Date.now())
// Game schedules include the final second.
const cutoff = (end: number) => (end + 1) * 1000
const ended = (end: number) => validDate(end) && now.value >= cutoff(end)
const deadlines = computed(() => activeBanners.value.map(banner => banner.endTime).filter(validDate))
const summaryDeadline = computed(() => {
  const ends = deadlines.value
  if (ends.length < (sharedPool.value ? 1 : 2) || ends.length !== activeBanners.value.length) return
  if (ends.every(end => end === ends[0])) return ends[0]
})
watch(deadlines, (ends, _previous, onCleanup) => {
  let timer: ReturnType<typeof setTimeout> | undefined
  const update = () => {
    now.value = Date.now()
    const nextCutoff = Math.min(...ends.map(cutoff).filter(time => time > now.value))
    if (nextCutoff < Infinity) timer = setTimeout(update, Math.min(60_000, nextCutoff - now.value))
  }
  onCleanup(() => clearTimeout(timer))
  update()
}, {immediate: true})

function deadlineLabel(end: number) {
  const minutes = Math.floor((cutoff(end) - now.value) / 60_000)
  if (minutes < 1) return t('poolHeadline.lessThanMinute')
  const days = Math.floor(minutes / 1440)
  const hours = Math.floor(minutes / 60) % 24
  const units = duration.value
  if (days) return hours ? `${units.day.format(days)} ${units.hour.format(hours)}` : units.day.format(days)
  const remainder = minutes % 60
  if (hours) return remainder ? `${units.hour.format(hours)} ${units.minute.format(remainder)}` : units.hour.format(hours)
  return units.minute.format(remainder)
}
function deadlineText(end: number) {
  const dateText = deadlineDate.value.format(end * 1000)
  if (ended(end)) return t('poolHeadline.endedAt', {date: dateText})
  const remaining = deadlineLabel(end)
  return `${t(selector.value ? 'poolHeadline.pityExpiresIn' : 'poolHeadline.endsIn', {duration: remaining})} · ${dateText}`
}

const pityLabel = (pity: Pity) => {
  if (pity.overview?.cap) return `${number.value.format(pity.pulls)} / ${number.value.format(pity.overview.cap)}`
  if (pity.overview?.uncertainty === 'noPulls') return t('poolHeadline.noPulls')
  return t(pity.hasFiveStar ? 'poolHeadline.sinceFiveStar' : 'poolHeadline.pullsRecorded', {count: number.value.format(pity.pulls)})
}
const pityDetail = (pity: Pity) => {
  const overview = pity.overview
  if (overview?.cap) return t('poolHeadline.remaining', {count: number.value.format(overview.cap - pity.pulls)})
  switch (overview?.uncertainty) {
    case 'noReset': return t('poolHeadline.noReset')
    case 'unknownRarity': return t('poolHeadline.unknownRaritySinceReset')
    case 'invalidHistory':
    case 'outsideCap': return t('poolHeadline.uncertain')
    default: return pity.estimated ? t('poolHeadline.estimated') : ''
  }
}
const featuredLabel = (status?: string) => {
  switch (status) {
    case 'guaranteed': return t(selector.value ? 'poolHeadline.targetGuaranteed' : 'poolHeadline.featuredGuaranteed')
    case 'reset': return t('poolHeadline.guaranteeReset')
    case 'unknown': return t('poolHeadline.guaranteeUnknown')
    default: return ''
  }
}
const sharedFeatured = computed(() => props.poolType === 3 ? poolPity.value?.overview?.featured : undefined)
</script>

<template>
  <div v-if="activeBanners.length || poolPity || validDate(newestPull)" class="pool-headline">
    <div v-if="activeBanners.length" class="banner-overview">
      <div v-if="poolPity || summaryDeadline" class="banner-summary" :class="{'two-metrics': poolPity && summaryDeadline}">
        <div v-if="poolPity" class="banner-metric pity-metric">
          <p class="metric-label">{{ pityTitle }}</p>
          <template v-if="poolPity.overview?.cap">
            <p class="metric-value pity-value">
              <strong>{{ number.format(poolPity.pulls) }}</strong><span> / {{ number.format(poolPity.overview.cap) }}</span>
            </p>
            <meter class="pity-meter" :aria-label="pityTitle" :value="poolPity.pulls" :max="poolPity.overview.cap" min="0" />
          </template>
          <p v-else class="pity-recorded">{{ pityLabel(poolPity) }}</p>
          <p v-if="pityDetail(poolPity)" :class="{'pity-estimate': !poolPity.overview?.cap}">{{ pityDetail(poolPity) }}</p>
          <p v-if="featuredLabel(sharedFeatured)" :class="{'featured-guaranteed': sharedFeatured === 'guaranteed'}">
            {{ featuredLabel(sharedFeatured) }}
          </p>
        </div>
        <div v-if="summaryDeadline" class="banner-metric deadline-metric">
          <p class="metric-label">{{ t(selector ? 'poolHeadline.pityDeadline' : 'poolHeadline.deadline') }}</p>
          <p class="metric-value countdown" :class="{'ending-soon': !ended(summaryDeadline) && cutoff(summaryDeadline) - now <= 86_400_000}">
            {{ ended(summaryDeadline) ? t('poolHeadline.ended') : deadlineLabel(summaryDeadline) }}
          </p>
          <time :datetime="new Date(summaryDeadline * 1000).toISOString()">{{ deadlineDate.format(summaryDeadline * 1000) }}</time>
        </div>
      </div>
      <section class="banner-lineup" :aria-label="lineupTitle">
        <h2 class="lineup-title">{{ lineupTitle }}</h2>
        <ul class="active-banners" :class="{'compact-lineup': sharedPool && summaryDeadline}" role="list">
          <li v-for="banner in activeBanners" :key="banner.id" :class="{'banner-ended': ended(banner.endTime)}">
            <strong class="banner-name">{{ banner.name || t('selector.banner', {id: banner.id}) }}</strong>
            <div v-if="banner.dollName || banner.subtitle" class="banner-subtitle">
              <span v-if="banner.dollName" class="banner-doll">{{ banner.dollName }}</span>
              <span v-if="banner.subtitle" class="banner-period">{{ banner.subtitle }}</span>
            </div>
            <template v-if="!summaryDeadline">
              <time v-if="validDate(banner.endTime)" :datetime="new Date(banner.endTime * 1000).toISOString()">
                <template v-if="outfit && !ended(banner.endTime)">
                  <span class="outfit-countdown">{{ t('poolHeadline.endsIn', {duration: deadlineLabel(banner.endTime)}) }}</span>
                  <span class="outfit-end-date">{{ deadlineDate.format(banner.endTime * 1000) }}</span>
                </template>
                <template v-else>{{ deadlineText(banner.endTime) }}</template>
              </time>
              <span v-else class="banner-status">{{ t('poolHeadline.active') }}</span>
            </template>
            <div v-if="banner.progress && !ended(banner.endTime)" class="banner-pity">
              <p class="recorded-pity">{{ pityTitle }} <strong>{{ pityLabel(banner.progress) }}</strong></p>
              <p v-if="pityDetail(banner.progress)" :class="{'pity-estimate': !banner.progress.overview?.cap}">{{ pityDetail(banner.progress) }}</p>
              <p v-if="featuredLabel(banner.progress.overview?.featured)" :class="{'featured-guaranteed': banner.progress.overview?.featured === 'guaranteed'}">
                {{ featuredLabel(banner.progress.overview?.featured) }}
              </p>
            </div>
            <span v-else-if="!ended(banner.endTime) && featuredLabel(banner.featured)" :class="{'featured-guaranteed': banner.featured === 'guaranteed'}">
              {{ featuredLabel(banner.featured) }}
            </span>
          </li>
        </ul>
      </section>
    </div>
    <p v-else-if="poolPity" class="recorded-pity">
      {{ pityTitle }} <strong>{{ pityLabel(poolPity) }}</strong>
      <span v-if="pityDetail(poolPity)" :class="{'pity-estimate': !poolPity.overview?.cap}">{{ pityDetail(poolPity) }}</span>
      <span v-if="featuredLabel(sharedFeatured)">{{ featuredLabel(sharedFeatured) }}</span>
    </p>
    <p v-if="validDate(newestPull)" class="latest-pull">{{ t('poolHeadline.latest', {date: date.format(newestPull * 1000)}) }}</p>
  </div>
</template>

<style scoped>
.pool-headline {
  container-type:inline-size;
  display:grid;
  gap:.5rem;
  min-width:0;
  color:var(--ui-muted);
  font-size:.875rem;
  overflow-wrap:anywhere;
}
.pool-headline p { margin:0 }
.banner-overview {
  overflow:hidden;
  border:1px solid var(--ui-border);
  border-radius:12px;
  background:var(--ui-surface);
}
.banner-summary { display:grid; padding:1rem 1.15rem }
.banner-summary.two-metrics { grid-template-columns:minmax(0, 1.35fr) minmax(0, 1fr) }
.banner-metric { display:grid; align-content:start; justify-items:start; min-width:0; gap:.2rem }
.two-metrics .pity-metric { padding-inline-end:1rem }
.two-metrics .deadline-metric { padding-inline-start:1.15rem; border-inline-start:1px solid var(--ui-border) }
.metric-label, .lineup-title { color:var(--ui-muted); font-size:.85rem; font-weight:650 }
.metric-value { color:var(--ui-text); font-weight:650; font-variant-numeric:tabular-nums; line-height:1.16 }
.pity-value { font-size:2rem; letter-spacing:-.025em }
.pity-value strong { font-weight:inherit }
.pity-value span { color:var(--ui-muted); font-size:.6em; letter-spacing:0 }
.pity-recorded { color:var(--ui-text); font-size:1.15rem; font-weight:650 }
.countdown { font-size:1.65rem; color:var(--ui-action) }
.countdown.ending-soon, .pity-estimate { color:var(--ui-warning) }
.banner-metric time { margin-block-start:.2rem }
.pity-meter {
  appearance:none;
  display:block;
  inline-size:min(100%, 20rem);
  block-size:6px;
  margin:.2rem 0 .3rem;
}
.pity-meter::-webkit-meter-bar { background:var(--ui-input); border:1px solid var(--ui-border); border-radius:999px }
.pity-meter::-webkit-meter-optimum-value { background:var(--ui-action); border-radius:999px }
.banner-lineup { padding:.75rem 1.15rem .9rem; background:var(--ui-input) }
.banner-summary + .banner-lineup { border-block-start:1px solid var(--ui-border) }
.lineup-title { margin:0 0 .45rem }
.active-banners { display:grid; grid-template-columns:repeat(auto-fit, minmax(min(100%, 14rem), 1fr)); gap:.45rem; margin:0; padding:0 }
.active-banners.compact-lineup { grid-template-columns:repeat(auto-fit, minmax(min(100%, 9rem), 1fr)) }
.active-banners li {
  display:grid;
  align-content:start;
  min-width:0;
  gap:.18rem;
  padding:.45rem .65rem;
  border:1px solid var(--ui-border);
  border-radius:7px;
  background:var(--ui-surface);
}
.active-banners li.banner-ended { background:transparent }
.banner-name, .recorded-pity strong { color:var(--ui-text) }
.banner-name { font-size:.95rem }
.banner-subtitle { display:grid; gap:.08rem; font-size:.8rem }
.banner-doll { color:var(--ui-text); font-weight:600 }
.outfit-countdown { display:block; margin-block-start:.3rem; color:var(--ui-action); font-variant-numeric:tabular-nums }
.outfit-end-date { display:block; font-size:.8rem }
.banner-ended :is(.banner-name, .banner-doll) { color:var(--ui-muted) }
.banner-status, .featured-guaranteed { color:var(--ui-success); font-weight:600 }
.banner-pity { display:grid; gap:.12rem; margin-block-start:.14rem }
.recorded-pity { display:flex; flex-wrap:wrap; align-items:baseline; gap:0 .5rem }
.latest-pull { padding-inline:.12rem }
@container (max-width: 30rem) {
  .banner-summary.two-metrics { grid-template-columns:minmax(0, 1fr) }
  .two-metrics .pity-metric { padding-inline-end:0; padding-block-end:.65rem }
  .two-metrics .deadline-metric { border-inline-start:0; border-block-start:1px solid var(--ui-border); padding:.65rem 0 0 }
}
@container (max-width: 20rem) {
  .active-banners.compact-lineup { grid-template-columns:minmax(0, 1fr) }
}
</style>
