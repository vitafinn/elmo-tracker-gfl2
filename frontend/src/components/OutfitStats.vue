<script setup lang="ts">
import {computed, nextTick, reactive, ref, useTemplateRef, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import type {handler} from '../../wailsjs/go/models'
import {outfitHistoryMessages} from '../i18n/outfitHistory'
import {commonBannerDeadline, useBannerDeadlines, validBannerDate} from '../utils/bannerDeadlines'
import {matchesRecord} from '../utils/recordSearch'

type RecordMode = 'reward' | 'history'
type RewardView = {
  open: boolean
  openWhileFiltered?: boolean
  mode: RecordMode
  limit: number
  highlighted?: number
  rewardLimits: Partial<Record<number, number>>
}

const props = defineProps<{info: handler.OutfitInfo}>()
const {t, locale} = useI18n({useScope: 'local', messages: outfitHistoryMessages, fallbackLocale: 'en'})
const pageSize = 50
const views = reactive<Partial<Record<number, RewardView>>>({})
const historyRows = useTemplateRef<HTMLTableRowElement[]>('historyRows')
const searchInput = useTemplateRef<HTMLInputElement>('searchInput')
const query = ref('')
const category = ref<keyof typeof rewardCounts | ''>('')
const searchQuery = computed(() => query.value.trim())
const filtering = computed(() => Boolean(searchQuery.value || category.value))
const rewardCounts = {
  limited: 'limitedCount',
  rare: 'rareCount',
  normal: 'normalCount',
  unknown: 'unknownCount',
} as const

const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const number = computed(() => new Intl.NumberFormat(formatLocale.value))
const pullDate = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium', timeStyle: 'short'}))
const civilDate = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium'}))
const latest = computed(() => {
  let newest = 0
  for (const season of props.info.seasons ?? []) {
    for (const record of season.records ?? []) {
      if (validBannerDate(record.timestamp)) newest = Math.max(newest, record.timestamp)
    }
  }
  return newest
})

const {hasEnded, endingSoon, tone, remaining, localClosingTime} = useBannerDeadlines(() => (props.info.seasons ?? [])
  .filter(season => season.status === 'active')
  .map(season => season.endTime))

function savedPulls(count: number) {
  return t('outfit.savedPulls', {count: number.value.format(count)}, count)
}

function drops(count: number) {
  return t('outfit.dropCount', {count: number.value.format(count)}, count)
}

function pullTime(timestamp: number) {
  return validBannerDate(timestamp) ? pullDate.value.format(timestamp * 1000) : t('outfit.unknownPullTime')
}

function historicalSchedule(startTime: number, endTime: number, status: string) {
  const start = validBannerDate(startTime) ? civilDate.value.format(startTime * 1000) : ''
  const end = validBannerDate(endTime) ? civilDate.value.format(endTime * 1000) : ''
  if (start && end && endTime >= startTime) return start === end ? start : `${start} – ${end}`
  if (end) return t('outfit.closedOn', {date: end})
  if (start) return t('outfit.openedOn', {date: start})
  return status === 'unknown' ? '' : t('outfit.scheduleUnavailable')
}

const seasonData = computed(() => (props.info.seasons ?? []).map(season => ({
  ...season,
  records: [...(season.records ?? [])].sort((a, b) => b.accessNumber - a.accessNumber),
})))
const seasons = computed(() => seasonData.value.map(season => {
  const status = season.status === 'active' && hasEnded(season.endTime) ? 'expired' : season.status
  const title = season.themeName || season.name
  const outfitTitle = season.mainOutfit?.replace(/^outfit\s*[-–—:]\s*/i, '').trim()
  return {
    ...season,
    status,
    title,
    featuredName: outfitTitle === title ? '' : season.mainOutfit,
    canJumpToFeatured: season.mainOutfitAt > 0 && season.records.some(record => record.accessNumber === season.mainOutfitAt),
    schedule: historicalSchedule(season.startTime, season.endTime, status),
  }
}))
const activeSeasons = computed(() => seasons.value.filter(season => season.status === 'active'))
const sharedDeadline = computed(() => commonBannerDeadline(activeSeasons.value.map(season => season.endTime)))
const groups = computed(() => [
  {id: 'active', seasons: activeSeasons.value},
  {id: 'history', seasons: seasons.value.filter(season => season.status !== 'active' && season.totalCount > 0)},
])
const hasHistory = computed(() => seasonData.value.some(season => season.records.length))
const filtered = computed(() => Object.fromEntries(seasonData.value.map(season => {
  if (!filtering.value) return [season.id, season.records]
  const seasonMatches = matchesRecord(searchQuery.value, season.name, [season.themeName || '', season.dollName || ''])
  return [season.id, season.records.filter(record =>
    (!category.value || record.category === category.value) &&
    (seasonMatches || matchesRecord(searchQuery.value, record.name, record.searchNames)))]
})))
const matchingCount = computed(() => Object.values(filtered.value).reduce((total, records) => total + records.length, 0))
const visibleGroups = computed(() => groups.value.map(group => ({
  ...group,
  seasons: group.seasons.filter(season => !filtering.value || filtered.value[season.id].length).map(season => ({
    ...season,
    view: views[season.id],
    open: filtering.value ? views[season.id]?.openWhileFiltered !== false : views[season.id]?.open,
  })),
})))

function matchingPulls(shown: number, total: number) {
  return t('outfitHistory.matches', {shown: number.value.format(shown), total: number.value.format(total)})
}

const rewardItems = computed(() => Object.fromEntries(seasonData.value.map(season => {
  const items = new Map<number, handler.OutfitRecord[]>()
  if (views[season.id]?.mode === 'reward') {
    for (const record of filtered.value[season.id]) {
      const pulls = items.get(record.itemId)
      if (pulls) pulls.push(record)
      else items.set(record.itemId, [record])
    }
  }
  return [season.id, Array.from(items, ([id, pulls]) => ({id, pulls, reward: pulls[0]}))]
})))

function rewardView(id: number) {
  views[id] ??= {open: false, mode: 'reward', limit: pageSize, rewardLimits: {}}
  return views[id]
}

watch([searchQuery, category, seasonData], () => {
  for (const view of Object.values(views)) {
    if (!view) continue
    view.openWhileFiltered = undefined
    resetPage(view)
  }
  if (filtering.value) {
    for (const season of seasonData.value) {
      if (filtered.value[season.id].length) rewardView(season.id)
    }
  }
})

function toggleRewards(event: Event, id: number) {
  const {open} = event.currentTarget as HTMLDetailsElement
  const view = rewardView(id)
  if (filtering.value) view.openWhileFiltered = open
  else view.open = open
}

function clearFilters() {
  query.value = ''
  category.value = ''
  searchInput.value?.focus()
}

function resetPage(view: RewardView) {
  view.limit = pageSize
  view.highlighted = undefined
  view.rewardLimits = {}
}

function selectMode(view: RewardView, mode: RecordMode) {
  if (view.mode === mode) return
  view.mode = mode
  resetPage(view)
}

function toggleItem(event: Event, view: RewardView, itemId: number) {
  const {open} = event.currentTarget as HTMLDetailsElement
  if (open) view.rewardLimits[itemId] ??= pageSize
  else delete view.rewardLimits[itemId]
}

function focusResult(element?: HTMLElement) {
  element?.focus({preventScroll: true})
  element?.scrollIntoView({block: 'nearest', inline: 'nearest'})
}

async function showMore(event: MouseEvent, view: RewardView, itemId?: number) {
  const results = (event.currentTarget as HTMLElement).previousElementSibling
  const index = itemId === undefined ? view.limit : view.rewardLimits[itemId] ?? pageSize
  const selector = itemId !== undefined ? 'li' : view.mode === 'history' ? 'tbody tr' : 'details > summary'
  if (itemId === undefined) view.limit += pageSize
  else view.rewardLimits[itemId] = index + pageSize
  await nextTick()
  focusResult(results?.querySelectorAll<HTMLElement>(selector)[index])
}

async function jumpToSavedPull(season: Pick<handler.OutfitSeason, 'id' | 'records' | 'mainOutfitAt'>) {
  const isFeaturedPull = (record: handler.OutfitRecord) => record.accessNumber === season.mainOutfitAt
  let index = filtered.value[season.id].findIndex(isFeaturedPull)
  if (index < 0) {
    index = season.records.findIndex(isFeaturedPull)
    if (index < 0) return
    query.value = ''
    category.value = ''
    await nextTick()
  }

  const view = rewardView(season.id)
  if (filtering.value) view.openWhileFiltered = true
  else view.open = true
  selectMode(view, 'history')
  view.limit = Math.max(view.limit, Math.ceil((index + 1) / pageSize) * pageSize)
  view.highlighted = season.mainOutfitAt
  await nextTick()

  focusResult(historyRows.value?.find(row =>
    Number(row.dataset.seasonId) === season.id && Number(row.dataset.pullNumber) === season.mainOutfitAt))
}
</script>

<template>
  <div class="outfit-overview">
    <header class="outfit-overview-summary">
      <p class="outfit-total">{{ t('outfitHistory.fullHistory', {pulls: savedPulls(info.totalCount)}) }}</p>
      <p class="outfit-latest" v-if="latest">{{ t('outfit.latest', {date: pullTime(latest)}) }}</p>
    </header>

    <div v-if="hasHistory" class="outfit-history-search" role="search" :aria-label="t('outfitHistory.search')">
      <label class="outfit-search-label">
        <span>{{ t('outfitHistory.search') }}</span>
        <input ref="searchInput" v-model="query" type="search" :placeholder="t('outfitHistory.placeholder')" @keydown.esc.prevent="clearFilters">
      </label>
      <label class="outfit-category-label">
        <span>{{ t('outfit.category') }}</span>
        <select v-model="category">
          <option value="">{{ t('outfitHistory.allCategories') }}</option>
          <option v-for="(_, key) in rewardCounts" :key="key" :value="key">{{ t(`outfit.categories.${key}`) }}</option>
        </select>
      </label>
      <button v-if="filtering || query" type="button" class="action-button outfit-clear" @click="clearFilters">{{ t('recordSearch.clear') }}</button>
      <p class="outfit-search-status" role="status">
        <template v-if="filtering">{{ matchingCount ? matchingPulls(matchingCount, info.totalCount) : t('outfit.noMatches') }}</template>
      </p>
    </div>

    <p v-if="!groups.some(group => group.seasons.length)" class="outfit-empty">{{ t('outfit.empty') }}</p>
    <section v-for="group in visibleGroups" v-show="group.seasons.length" :key="group.id" class="outfit-group" :data-group="group.id">
      <header class="outfit-group-heading">
        <h2>{{ t(`outfit.groups.${group.id}`) }}</h2>
        <div v-if="group.id === 'active' && sharedDeadline !== undefined" class="outfit-shared-deadline">
          <p class="outfit-countdown" :data-ending-soon="endingSoon(sharedDeadline)" :data-deadline-tone="tone(sharedDeadline)">{{ t('poolHeadline.endsIn', {duration: remaining(sharedDeadline)}) }}</p>
          <time :datetime="new Date(sharedDeadline * 1000).toISOString()">{{ localClosingTime(sharedDeadline) }}</time>
        </div>
      </header>
      <article v-for="season in group.seasons" :key="season.id" class="outfit-season" :data-season-id="season.id" :data-status="season.status">
        <div class="outfit-season-summary" :class="{'outfit-season-summary-shared': group.id === 'active' && sharedDeadline !== undefined}">
          <header class="outfit-identity">
            <h3>{{ season.title }}<small v-if="season.dollName"> · {{ season.dollName }}</small></h3>
            <p v-if="season.name !== season.title">{{ season.name }}</p>
          </header>
          <div v-if="group.id === 'history' || sharedDeadline === undefined" class="outfit-schedule">
            <template v-if="season.status === 'active' && validBannerDate(season.endTime)">
              <p class="outfit-countdown" :data-ending-soon="endingSoon(season.endTime)" :data-deadline-tone="tone(season.endTime)">{{ t('poolHeadline.endsIn', {duration: remaining(season.endTime)}) }}</p>
              <time :datetime="new Date(season.endTime * 1000).toISOString()">{{ localClosingTime(season.endTime) }}</time>
            </template>
            <template v-else>
              <p v-if="season.status !== 'active'" class="outfit-status" :data-deadline-tone="season.status === 'expired' ? 'ended' : undefined">{{ t(`outfit.status.${season.status}`) }}</p>
              <p v-if="season.schedule">{{ season.schedule }}</p>
            </template>
          </div>
          <div class="outfit-season-pulls">
            <p class="outfit-pull-count">{{ filtering ? matchingPulls(filtered[season.id].length, season.totalCount) : savedPulls(season.totalCount) }}</p>
            <div class="outfit-featured" :data-recorded="season.mainOutfitAt > 0">
              <template v-if="season.mainOutfit">
                <p v-if="season.featuredName" class="outfit-featured-label">{{ t('outfit.featuredName', {name: season.featuredName}) }}</p>
                <div v-if="season.mainOutfitAt > 0" class="outfit-found">
                  <span><span aria-hidden="true">✓</span> {{ t('outfit.found') }}</span>
                  <button v-if="season.canJumpToFeatured" type="button" class="outfit-saved-pull" @click="jumpToSavedPull(season)">{{ t('outfit.savedPullLink', {count: number.format(season.mainOutfitAt)}) }}</button>
                </div>
                <p v-else-if="season.totalCount">{{ t('outfit.notObtained') }}</p>
              </template>
              <p v-else>{{ t('outfit.unknownMain') }}</p>
            </div>
          </div>
        </div>

        <details v-if="season.records.length" class="outfit-rewards" :open="season.open" @toggle="toggleRewards($event, season.id)">
          <summary>{{ t('outfit.details') }}</summary>
          <div v-if="season.open && season.view" class="outfit-reward-content">
            <p>{{ t('outfitHistory.fullSeason') }} · {{ t('outfit.note') }}</p>
            <dl class="outfit-reward-counts">
              <div v-for="(count, category) in rewardCounts" :key="category">
                <dt>{{ t(`outfit.categories.${category}`) }}</dt>
                <dd :data-category="category">{{ number.format(season[count]) }}</dd>
              </div>
            </dl>
            <div class="outfit-record-modes">
              <button type="button" :aria-pressed="season.view.mode === 'reward'" @click="selectMode(season.view, 'reward')">{{ t('outfit.byReward') }}</button>
              <button type="button" :aria-pressed="season.view.mode === 'history'" @click="selectMode(season.view, 'history')">{{ t('outfit.pullHistory') }}</button>
            </div>
            <template v-if="season.view.mode === 'reward'">
              <div class="outfit-reward-items">
                <details v-for="item in rewardItems[season.id].slice(0, season.view.limit)" :key="item.id" class="outfit-reward-item" :data-item-id="item.id" :open="!!season.view.rewardLimits[item.id]" @toggle="toggleItem($event, season.view, item.id)">
                  <summary><span :data-category="item.reward.category">{{ item.reward.name }}</span> <span class="outfit-drop-count">{{ drops(item.pulls.length) }}</span></summary>
                  <template v-if="season.view.rewardLimits[item.id]">
                    <ul class="outfit-item-pulls">
                      <li v-for="record in item.pulls.slice(0, season.view.rewardLimits[item.id])" :key="record.accessNumber" :data-pull-number="record.accessNumber" tabindex="-1">
                        <span>{{ t('outfit.savedPullLink', {count: number.format(record.accessNumber)}) }}</span>
                        <span>{{ pullTime(record.timestamp) }}</span>
                      </li>
                    </ul>
                    <button v-if="item.pulls.length > (season.view.rewardLimits[item.id] ?? 0)" type="button" class="action-button outfit-more outfit-item-more" @click="showMore($event, season.view, item.id)">{{ t('outfit.more') }}</button>
                  </template>
                </details>
              </div>
              <button v-if="rewardItems[season.id].length > season.view.limit" type="button" class="action-button outfit-more" @click="showMore($event, season.view)">{{ t('outfit.more') }}</button>
            </template>
            <template v-else>
              <table class="outfit-pulls-table">
                <thead><tr>
                  <th scope="col">{{ t('outfit.number') }}</th>
                  <th scope="col">{{ t('outfit.reward') }}</th>
                  <th scope="col">{{ t('outfit.category') }}</th>
                  <th scope="col">{{ t('outfit.time') }}</th>
                </tr></thead>
                <tbody><tr v-for="record in filtered[season.id].slice(0, season.view.limit)" :key="record.accessNumber" ref="historyRows"
                  :data-season-id="season.id" :data-pull-number="record.accessNumber"
                  :data-highlighted="record.accessNumber === season.view.highlighted"
                  tabindex="-1">
                  <td>{{ number.format(record.accessNumber) }}</td>
                  <td :data-category="record.category">{{ record.name }}</td>
                  <td>{{ t(`outfit.categories.${record.category}`) }}</td>
                  <td>{{ pullTime(record.timestamp) }}</td>
                </tr></tbody>
              </table>
              <button v-if="filtered[season.id].length > season.view.limit" type="button" class="action-button outfit-more" @click="showMore($event, season.view)">{{ t('outfit.more') }}</button>
            </template>
          </div>
        </details>
      </article>
    </section>
  </div>
</template>

<style scoped>
.outfit-overview {
  container-type: inline-size;
  display: grid;
  min-width: 0;
  gap: .9rem;
  color: var(--ui-muted);
  font-size: calc(.875rem * var(--text-scale));
  overflow-wrap: anywhere;
}
.outfit-overview :is(p, h2, h3, dl, dd, ul) { margin: 0 }
.outfit-overview-summary, .outfit-group-heading, .outfit-shared-deadline {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: .2rem 1rem;
}
.outfit-group-heading { justify-content: space-between }
.outfit-shared-deadline { gap: .15rem .6rem }
.outfit-total, .outfit-pull-count { color: var(--ui-text); font-weight: 650 }
.outfit-group { display: grid; gap: .45rem; min-width: 0 }
.outfit-group h2 { color: var(--ui-text); font-size: 1.08em; font-weight: 650 }
.outfit-season {
  min-width: 0;
  border: 1px solid var(--ui-border);
  border-radius: 8px;
  background: var(--ui-surface);
}
.outfit-season[data-status='active'] { border-inline-start: 3px solid var(--ui-success-border) }
.outfit-season-summary {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr) minmax(0, 1fr);
  gap: .35rem .9rem;
  padding: .65rem .8rem;
}
.outfit-season-summary-shared { grid-template-columns: minmax(0, 2.4fr) minmax(0, 1fr) }
.outfit-group[data-group='history'] .outfit-season-summary { padding-block: .45rem }
.outfit-identity h3 { color: var(--ui-text); font-size: 1.1em; font-weight: 700 }
.outfit-identity small { color: var(--ui-text); font-size: .92em; font-weight: 600 }
.outfit-group[data-group='history'] .outfit-identity h3 { font-size: 1em }
.outfit-featured-label { color: var(--ui-text); font-weight: 600 }
.outfit-found { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0 .55rem; color: var(--ui-success) }
.outfit-saved-pull {
  padding: 0;
  color: var(--ui-action);
  text-align: start;
  text-decoration: underline;
  text-underline-offset: .15em;
  cursor: pointer;
}
.outfit-countdown { color: var(--deadline-color,var(--ui-text)); font-weight: 650; font-variant-numeric: tabular-nums }
.outfit-status { font-weight: 650 }
.outfit-rewards { border-block-start: 1px solid var(--ui-border) }
.outfit-rewards > summary { padding: .3rem .8rem; cursor: pointer; color: var(--ui-action); font-weight: 600 }
.outfit-group[data-group='history'] .outfit-rewards > summary { padding-block: .2rem }
.outfit-overview :is(summary, button, input, select):focus-visible,
.outfit-overview :is(li, tr):focus { outline: 2px solid var(--ui-focus); outline-offset: -2px }
.outfit-reward-content { display: grid; gap: .65rem; padding: .35rem .8rem .8rem }
.outfit-reward-counts { display: flex; flex-wrap: wrap; gap: .35rem 1rem }
.outfit-reward-counts > div { display: flex; flex-wrap: wrap; gap: 0 .35rem }
.outfit-reward-counts dd { color: var(--ui-text); font-weight: 650 }
.outfit-record-modes, .outfit-history-search { display: flex; flex-wrap: wrap; gap: .4rem }
.outfit-history-search { align-items: end }
.outfit-history-search label { display: grid; gap: .25rem; min-width: 0 }
.outfit-search-label { flex: 1 1 14rem }
.outfit-category-label { flex: 0 1 auto }
.outfit-search-status { flex-basis: 100% }
.outfit-search-status:empty { flex-basis: 0 }
.outfit-record-modes button {
  padding: .25rem .55rem;
  border: 1px solid var(--ui-border);
  border-radius: 5px;
  color: var(--ui-action);
  cursor: pointer;
}
.outfit-record-modes button[aria-pressed='true'] { color: var(--ui-text); background: var(--ui-selected); border-color: var(--ui-action) }
.outfit-history-search input::-webkit-search-cancel-button { appearance: none }
.outfit-history-search :is(input, select) {
  min-width: 0;
  max-width: 100%;
  padding: .35rem .5rem;
  border: 1px solid var(--ui-border);
  border-radius: 5px;
  color: var(--ui-text);
  background: var(--ui-input);
}
.outfit-reward-item { border-block-start: 1px solid var(--ui-border) }
.outfit-reward-item > summary { padding: .35rem; color: var(--ui-text); cursor: pointer }
.outfit-drop-count { margin-inline-start: .4rem; color: var(--ui-muted) }
.outfit-item-pulls { list-style: none; padding-inline-start: 1.35rem }
.outfit-item-pulls li { display: flex; flex-wrap: wrap; gap: 0 .6rem; padding-block: .15rem }
.outfit-item-more { margin: .25rem 0 .35rem 1.35rem }
.outfit-pulls-table { width: 100%; table-layout: fixed; border-collapse: collapse; color: var(--ui-text) }
.outfit-pulls-table :is(th, td) { padding: .35rem; text-align: start; vertical-align: top }
.outfit-pulls-table th { background: var(--ui-raised) }
.outfit-pulls-table th:first-child { width: 15% }
.outfit-pulls-table th:nth-child(2) { width: 34% }
.outfit-pulls-table th:nth-child(3) { width: 20% }
.outfit-pulls-table td { border-block-start: 1px solid var(--ui-border) }
.outfit-pulls-table tr[data-highlighted='true'] { background: var(--ui-selected); outline: 2px solid var(--ui-action); outline-offset: -2px }
.outfit-pulls-table tr:focus { outline-color: var(--ui-focus) }
.outfit-reward-content [data-category='limited'] { color: var(--ui-warning) }
.outfit-reward-content [data-category='rare'] { color: #d9b8ff }
.outfit-reward-content [data-category='unknown'] { color: var(--ui-muted) }
.outfit-more { justify-self: start; max-width: 100%; white-space: normal }
@container (max-width: 36rem) {
  .outfit-season-summary { grid-template-columns: repeat(2, minmax(0, 1fr)) }
  .outfit-identity { grid-column: 1 / -1 }
  .outfit-season-summary-shared .outfit-identity { grid-column: auto }
}
@container (max-width: 22rem) {
  .outfit-group-heading { flex-direction: column; align-items: start }
  .outfit-season-summary { grid-template-columns: minmax(0, 1fr) }
}
</style>
