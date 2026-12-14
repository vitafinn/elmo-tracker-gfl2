<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import type {handler} from '../../wailsjs/go/models'
import {useBannerDeadlines, validBannerDate, commonBannerDeadline} from '../utils/bannerDeadlines'
import {filteredHistoryMessages} from '../i18n/filteredHistory'

type Pity = {pulls: number; hasFiveStar: boolean; estimated: boolean; overview?: handler.PityOverview}
type Banner = {id: number; name: string}
type ActiveBanner = Banner & {subtitle?: string; endTime: number; totalCount: number; progress?: Pity; featured?: string}

const props = defineProps<{poolType?: number; info?: handler.PoolInfo}>()
const emit = defineEmits<{
  'view-banner': [banner: Banner, trigger: HTMLElement]
  'view-pull': [record: handler.DisplayRecord, trigger: HTMLElement]
}>()
const {t, locale} = useI18n({useScope: 'local', messages: filteredHistoryMessages})
const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const date = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium', timeStyle: 'short'}))
const calendarDate = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium'}))
const number = computed(() => new Intl.NumberFormat(formatLocale.value))
const selector = computed(() => [6, 7, -6, -7].includes(props.poolType ?? 0))
const sharedPool = computed(() => props.poolType === 3 || props.poolType === 4)
const pityTitle = computed(() => t(sharedPool.value ? 'poolHeadline.sharedPity' : 'poolHeadline.pity'))
const lineupTitle = computed(() => {
  if (props.poolType === 3) return t('poolHeadline.featuredDolls')
  if (props.poolType === 4) return t('poolHeadline.featuredWeapons')
  return t('poolHeadline.banners')
})
const newestPull = computed(() => props.info?.latestPull ?? 0)
const lastFiveStar = computed(() => sharedPool.value
  ? props.info?.recordList?.find(record => record.PoolType === props.poolType)
  : undefined)
const activeBanners = computed<ActiveBanner[]>(() => {
  const info = props.info
  if (!info) return []
  if (selector.value) {
    return (info.bannerPeriods ?? []).filter(banner => banner.status === 'active').map(banner => ({
      ...banner,
      subtitle: validBannerDate(banner.startTime) ? t('poolHeadline.openedOn', {date: calendarDate.value.format(banner.startTime * 1000)}) : undefined,
      progress: {pulls: banner.tailCount, hasFiveStar: banner.rank5Count > 0, estimated: banner.pityEstimated, overview: banner.pity},
    }))
  }
  return (info.activeBanners ?? []).map(banner => ({
    ...banner,
    featured: props.poolType === 4 ? banner.pity?.featured : undefined,
  }))
})
const lastFiveStarBanner = computed(() => {
  const record = lastFiveStar.value
  if (!record) return ''
  const name = record.BannerName || activeBanners.value.find(banner => banner.id === record.BannerID)?.name
  if (!name) return record.BannerID > 0 ? t('selector.banner', {id: record.BannerID}) : ''
  return name.trim().normalize('NFKC') === record.Name?.trim().normalize('NFKC') ? '' : name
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

const deadlines = computed(() => activeBanners.value.map(banner => banner.endTime))
const {hasEnded, endingSoon, tone, remaining, localClosingTime} = useBannerDeadlines(() => deadlines.value)
const summaryDeadline = computed(() => commonBannerDeadline(deadlines.value, sharedPool.value ? 1 : 2))
const hasRecordedTail = (banner: ActiveBanner) => banner.totalCount > 0 && (banner.progress?.pulls ?? 0) > 0
const allTailsExpire = computed(() => activeBanners.value.every(hasRecordedTail))
const lineupEnded = computed(() => activeBanners.value.every(banner => hasEnded(banner.endTime)))
const bannerLabel = (banner: Banner) => {
  const id = t('selector.banner', {id: banner.id})
  if (!banner.name) return id
  return activeBanners.value.some(other => other.id !== banner.id && other.name === banner.name) ? banner.name + ' · ' + id : banner.name
}

function countdownLabel(end: number, pityExpires: boolean) {
  return t(pityExpires ? 'poolHeadline.pityExpiresIn' : 'poolHeadline.endsIn', {duration: remaining(end)})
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
  <div v-if="activeBanners.length || poolPity || lastFiveStar || validBannerDate(newestPull)" class="pool-headline">
    <div v-if="activeBanners.length || poolPity || lastFiveStar" :class="{'banner-overview': activeBanners.length || poolType === 1, 'standard-summary':poolType === 1}">
      <div v-if="poolPity || lastFiveStar || summaryDeadline" :class="{
        'banner-summary': activeBanners.length,
        'two-metrics': (poolPity || lastFiveStar) && summaryDeadline,
        'shared-overview': sharedPool,
      }">
        <div v-if="poolPity" class="banner-metric pity-metric">
            <template v-if="activeBanners.length || poolType === 1">
              <p class="metric-label">{{ pityTitle }}</p>
              <template v-if="poolPity.overview?.cap">
                <p class="metric-value pity-value">
                  <strong>{{ number.format(poolPity.pulls) }}</strong><span> / {{ number.format(poolPity.overview.cap) }}</span>
                </p>
                <meter class="pity-meter" :aria-label="pityTitle" :value="poolPity.pulls" :max="poolPity.overview.cap" min="0" />
              </template>
              <p v-else class="pity-recorded">{{ pityLabel(poolPity) }}</p>
            </template>
            <p v-else class="recorded-pity">{{ pityTitle }} <strong>{{ pityLabel(poolPity) }}</strong></p>
            <p v-if="pityDetail(poolPity)" :class="{'pity-estimate': !poolPity.overview?.cap}">{{ pityDetail(poolPity) }}</p>
            <p v-if="featuredLabel(sharedFeatured)" :class="{'featured-guaranteed': sharedFeatured === 'guaranteed'}">
              {{ featuredLabel(sharedFeatured) }}
            </p>
        </div>
        <div v-if="lastFiveStar" class="last-five-star">
            <p class="metric-label">{{ t('poolHeadline.lastFiveStar') }}</p>
            <p><strong>{{ lastFiveStar.Name || t('recordedPulls.unknownReward') }}</strong></p>
            <span v-if="lastFiveStarBanner">{{ t('recordedPulls.banner') }} · {{ lastFiveStarBanner }}</span>
            <time v-if="validBannerDate(lastFiveStar.Timestamp)">{{ calendarDate.format(lastFiveStar.Timestamp * 1000) }}</time>
            <button type="button" class="pull-action" :aria-label="`${t('poolHeadline.viewPull')} · ${lastFiveStar.Name}`"
              @click="emit('view-pull', lastFiveStar, $event.currentTarget as HTMLElement)">
              {{ t('poolHeadline.viewPull') }}
            </button>
        </div>
        <slot v-if="poolType === 1" name="totals"/>
        <div v-if="summaryDeadline" class="banner-metric deadline-metric">
          <p class="metric-label">{{ t('poolHeadline.deadline') }}</p>
          <p class="metric-value countdown" :class="{'ending-soon': endingSoon(summaryDeadline), 'deadline-ended': hasEnded(summaryDeadline)}" :data-deadline-tone="tone(summaryDeadline)">
            {{ hasEnded(summaryDeadline) ? t('poolHeadline.ended') : countdownLabel(summaryDeadline, allTailsExpire) }}
          </p>
          <time :datetime="new Date(summaryDeadline * 1000).toISOString()">{{ localClosingTime(summaryDeadline) }}</time>
        </div>
      </div>
      <section v-if="activeBanners.length" class="banner-lineup" :aria-label="lineupEnded ? t('poolHeadline.ended') : lineupTitle">
        <h2 class="lineup-title">{{ lineupEnded ? t('poolHeadline.ended') : lineupTitle }}</h2>
        <ul class="active-banners" :class="{'compact-lineup': sharedPool && summaryDeadline}" role="list">
          <li v-for="banner in activeBanners" :key="banner.id" :class="{'banner-ended': hasEnded(banner.endTime)}">
            <strong class="banner-name">{{ bannerLabel(banner) }}</strong>
            <div v-if="banner.subtitle" class="banner-subtitle">
              <span class="banner-period">{{ banner.subtitle }}</span>
            </div>
            <div v-if="!summaryDeadline && validBannerDate(banner.endTime)" class="banner-deadline">
              <time v-if="hasEnded(banner.endTime)" :data-deadline-tone="tone(banner.endTime)" :datetime="new Date(banner.endTime * 1000).toISOString()">
                {{ t('poolHeadline.endedAt', {date: localClosingTime(banner.endTime)}) }}
              </time>
              <template v-else>
                <span class="banner-countdown" :class="{'ending-soon': endingSoon(banner.endTime)}" :data-deadline-tone="tone(banner.endTime)">
                  {{ countdownLabel(banner.endTime, hasRecordedTail(banner)) }}
                </span>
                <time :datetime="new Date(banner.endTime * 1000).toISOString()">{{ localClosingTime(banner.endTime) }}</time>
              </template>
            </div>
            <div v-if="banner.progress && banner.totalCount > 0 && !hasEnded(banner.endTime)" class="banner-pity">
              <p class="recorded-pity">{{ pityTitle }} <strong>{{ pityLabel(banner.progress) }}</strong></p>
              <p v-if="pityDetail(banner.progress)" :class="{'pity-estimate': !banner.progress.overview?.cap}">{{ pityDetail(banner.progress) }}</p>
              <p v-if="featuredLabel(banner.progress.overview?.featured)" :class="{'featured-guaranteed': banner.progress.overview?.featured === 'guaranteed'}">
                {{ featuredLabel(banner.progress.overview?.featured) }}
              </p>
            </div>
            <span v-else-if="!hasEnded(banner.endTime) && featuredLabel(banner.featured)" :class="{'featured-guaranteed': banner.featured === 'guaranteed'}">
              {{ featuredLabel(banner.featured) }}
            </span>
            <p v-if="sharedPool">{{ t('historyFilters.bannerCount', {count: number.format(banner.totalCount)}) }}</p>
            <template v-if="selector || sharedPool">
              <button v-if="banner.totalCount > 0 || sharedPool" type="button" class="pull-action"
                :aria-label="`${t('poolHeadline.viewBannerPulls')} · ${bannerLabel(banner)}`"
                @click="emit('view-banner', {id: banner.id, name: bannerLabel(banner)}, $event.currentTarget as HTMLElement)">
                {{ t('poolHeadline.viewBannerPulls') }}
              </button>
              <p v-else-if="selector">{{ t('poolHeadline.noPulls') }}</p>
            </template>
          </li>
        </ul>
      </section>
    </div>
    <p v-if="poolType !== 1 && validBannerDate(newestPull)" class="latest-pull">{{ t('poolHeadline.latest', {date: date.format(newestPull * 1000)}) }}</p>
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
.standard-summary > div:first-child { display:grid; grid-template-columns:minmax(0,1fr) minmax(0,1.9fr); align-items:center; gap:1rem; padding:var(--card-padding) }
.standard-summary .pity-value strong { font-size:2.2rem; color:var(--ui-text) }
.standard-summary .pity-metric { padding-inline-end:1rem; border-inline-end:1px solid var(--ui-border) }
.standard-summary .pity-meter { width:100%; margin-block:.25rem }
@container (max-width:38rem) {
  .standard-summary > div:first-child { grid-template-columns:minmax(0,1fr) }
  .standard-summary .pity-metric { padding:0 0 .8rem; border:0; border-block-end:1px solid var(--ui-border) }
}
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
.metric-value { color:var(--deadline-color,var(--ui-text)); font-weight:650; font-variant-numeric:tabular-nums; line-height:1.16 }
.pity-value { font-size:2rem; letter-spacing:-.025em }
.pity-value strong { font-weight:inherit }
.pity-value span { color:var(--ui-muted); font-size:.6em; letter-spacing:0 }
.pity-recorded { color:var(--ui-text); font-size:1.15rem; font-weight:650 }
.countdown { font-size:1.35rem }
.banner-deadline { display:flex; flex-wrap:wrap; gap:0 .45rem }
.banner-countdown { color:var(--deadline-color,var(--ui-text)); font-weight:650; font-variant-numeric:tabular-nums }
.pity-estimate { color:var(--ui-warning) }
.last-five-star { display:grid; align-content:start; justify-items:start; gap:.25rem; min-width:0 }
.last-five-star strong { font-size:1.18rem }
.shared-overview,.banner-summary.shared-overview.two-metrics {
  display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,10.5rem),1fr)); gap:.85rem 1.25rem;
}
.shared-overview .pity-metric { padding:0 }
.shared-overview > :not(:first-child) { padding-inline-start:1rem; border-inline-start:1px solid var(--ui-border) }
@container (max-width:35rem) {
  .shared-overview,.banner-summary.shared-overview.two-metrics { grid-template-columns:repeat(2,minmax(0,1fr)) }
  .shared-overview > .deadline-metric:last-child:nth-child(3) { grid-column:1/-1; border:0; border-top:1px solid var(--ui-border); padding:.65rem 0 0 }
}
.last-five-star strong { color:var(--ui-text) }
.pull-action {
  justify-self:start;
  padding:.12rem 0;
  border:0;
  background:transparent;
  color:var(--ui-action);
  font:inherit;
  text-align:start;
  text-decoration:underline;
  text-underline-offset:.15em;
  cursor:pointer;
}
.pull-action:focus-visible { outline:2px solid var(--ui-focus); outline-offset:2px }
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
  border-inline-start:3px solid var(--ui-success-border);
  border-radius:7px;
  background:var(--ui-surface);
}
/* With one selector period the name, counter and deadline can sit side by side. */
@container (min-width:36rem) {
  .active-banners li:only-child:has(.banner-pity) {
    grid-template-columns:minmax(0,1fr) minmax(0,1.25fr);
    align-items:start;
    column-gap:1.25rem;
    padding:.75rem .9rem;
  }
  .active-banners li:only-child:has(.banner-pity) > :is(.banner-name,.banner-subtitle,.pull-action) { grid-column:1 }
  .active-banners li:only-child .banner-pity { grid-column:2; grid-row:1 / span 2; margin:0 }
  .active-banners li:only-child:has(.banner-pity) .banner-deadline { grid-column:2; grid-row:3; align-self:end }
  .active-banners li:only-child:has(.banner-pity) .pull-action { grid-row:3; align-self:end }
}
.active-banners li.banner-ended { border-inline-start-color:var(--ui-border); background:transparent }
.banner-name, .recorded-pity strong { color:var(--ui-text) }
.banner-name { font-size:.95rem }
.banner-subtitle { display:grid; gap:.08rem; font-size:.8rem }
.banner-ended .banner-name { color:var(--ui-muted) }
.featured-guaranteed { color:var(--ui-success); font-weight:600 }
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
