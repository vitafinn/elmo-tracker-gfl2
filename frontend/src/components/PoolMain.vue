<script setup lang="ts">
import {ref,shallowRef,computed,nextTick,onScopeDispose,watch} from 'vue';
import RecordSearch from './RecordSearch.vue';
import {readPreference, writePreference} from '../utils/workspacePreferences'
import BannerTargets from './BannerTargets.vue';
import PullDistribution from './PullDistribution.vue';
import StandardStats from './StandardStats.vue'
import StarterSummary from './StarterSummary.vue'
import HistoryPager from './HistoryPager.vue'
import {ClipboardSetText} from '../../wailsjs/runtime/runtime';
import {useRecordedPulls} from '../utils/recordSearch';
import {GetBannerTargets, GetItemHistory} from '../../wailsjs/go/handler/App';
import {supportsBannerTargets, type BannerTarget} from '../utils/bannerTargets';
import {eligibleReviewPull, findReviewBanner, indexReviewBanners, isRecordedPullId, isSelectorReviewPool, type ReviewCatalog} from '../utils/pullReview';
import {exportFilteredHistory, getFilteredHistory, historyDateBounds, type HistoryFilter, type HistoryPull} from '../utils/filteredHistory';
import {filteredHistoryMessages} from '../i18n/filteredHistory';
import {historyLayoutMessages} from '../i18n/historyLayout';
import {canOpenPull,oddsFor,openPullRow,outcomeKey} from '../utils/itemHistory';
import {useI18n} from 'vue-i18n';
import {handler} from '../../wailsjs/go/models';
import CharacterDetails from './CharacterDetails.vue';
import RewardIcon, {hasBundledRewardArtwork} from './RewardIcon.vue';
import GridPortraitControl from './GridPortraitControl.vue';
import {usePoolStore} from "../store/poolStore.ts";
import PoolStatistic from "./PoolStatistic.vue";
import SelectorStats from "./SelectorStats.vue";
import OutfitStats from "./OutfitStats.vue";
import MysteryBoxStats from './MysteryBoxStats.vue';
import MysteryBoxDolls from './MysteryBoxDolls.vue';
import PoolHeadline from './PoolHeadline.vue';
import PullTiming from './PullTiming.vue';
import {useUserStore} from '../store/userStore';
import {defaultPortraitSize, useThemeStore} from '../store/themeStore';
import {timingEstimate} from '../utils/luck';
import {mysteryBoxRange, mysteryBoxRangeLabel, type MysteryBoxRange} from '../utils/mysteryBoxRange';

const poolStore = usePoolStore()
const users = useUserStore()
const theme = useThemeStore()
const portraitSize = computed(() => hasBundledRewardArtwork ? theme.portraitSize : defaultPortraitSize)
const showPortraitNames = computed(() => hasBundledRewardArtwork && theme.showPortraitNames)
const compact = computed(() => theme.density === 'compact')
const emit = defineEmits<{ 'show-all-pools': [] }>()
const poolRecovery = ref<HTMLButtonElement>()

defineExpose({focusPoolRecovery() {
  if (!poolRecovery.value) return false
  poolRecovery.value.focus({preventScroll: true})
  return true
}})
const selection = ref<{record: handler.DisplayRecord; review: boolean} | null>(null)
let detailTrigger: HTMLElement | undefined
let remoteRequest: {trigger: HTMLElement} | undefined
function selectRecord(record: handler.DisplayRecord, review = false, trigger?: HTMLElement) {
  remoteRequest = undefined
  if (trigger) detailTrigger = trigger
  selection.value = {record, review}
}
function restoreTrigger() {
  if (selection.value) return
  if (detailTrigger) {
    const target = detailTrigger.isConnected ? detailTrigger : recordedStatus.value
    target?.focus({preventScroll: true})
  }
  detailTrigger = undefined
}
const {t,locale} = useI18n({useScope: 'local', messages: filteredHistoryMessages})
type HistoryView = 'dolls' | 'fiveStar' | 'all'
type RewardFilter = {itemId: number; name: string}
type BannerFilter = {id: number; name: string}
const detailed = ref(readPreference('workspace.showMoreData') === 'true')
watch(detailed, value => writePreference('workspace.showMoreData', String(value)))
const historyLayoutPreference = 'workspace.historyLayout'
const savedLayout = readPreference(historyLayoutPreference)
const historyLayouts = ['list', 'cards', 'grid'] as const
const historyLayout = ref<typeof historyLayouts[number]>(savedLayout === 'list' || savedLayout === 'grid' ? savedLayout : 'cards')
watch(historyLayout, value => writePreference(historyLayoutPreference, value))
const filtersOpen = ref(false)
const standard = computed(() => poolStore.poolType === 1)
const starter = computed(() => poolStore.poolType === 5 || poolStore.poolType === -5)
const isDarkwinterUS = computed(() => users.userList?.find(entry => entry.id === users.userId)?.server === 'us')
const isMysteryBox = computed(() => poolStore.poolType === 8)
const history = ref<{view: HistoryView; banner?: BannerFilter; reward?: RewardFilter; dateRange?: MysteryBoxRange; boxTier?: 5}>({view: isMysteryBox.value ? 'dolls' : 'fiveStar'})
const dolls = computed(() => poolStore.poolInfo?.mysteryBox?.dolls ?? [])
const fiveStarDoll = computed(() => poolStore.poolInfo?.mysteryBox?.fiveStarDoll)
const streak = computed(() => {
  const verified = fiveStarDoll.value
  const doll = dolls.value.find(doll => doll.itemId === verified?.itemId)
  if (verified && doll?.pullsSinceLast != null) {
    return {name: verified.name, pulls: doll.pullsSinceLast, lastPulled: doll.lastPulled}
  }
})
const dollTab = computed(() => dolls.value.length === 1 && dolls.value[0].name || t('mysteryBox.dolls'))
const showAll = computed(() => history.value.view === 'all')
const boxAllVisited = ref(false)
const recordsById = computed(() => {
  const rows = poolStore.poolInfo?.recordList ?? []
  return new Map(rows.filter(row => row.PoolType === poolStore.poolType).map(row => [`${row.ID}:${row.ItemID}`, row]))
})
function findRecord(id: string, itemId: number) {
  return recordsById.value.get(`${id}:${itemId}`)
}
function pagedDetail(pull: HistoryPull) {
  const record = findRecord(pull.id, pull.itemId)
  if (record?.BannerID === pull.bannerId && record.PoolType === pull.poolType) return record
}
function openDetails(record: handler.DisplayRecord, trigger: HTMLElement) {
  if (!selection.value) selectRecord(record, false, trigger)
}
function openReview(record: handler.DisplayRecord, trigger: HTMLElement) {
  if (!selection.value) selectRecord(record, true, trigger)
}
function pagedDetailLabel(pull: HistoryPull, record?: handler.DisplayRecord) {
  const name = rewardName(pull.name, pull.itemId) || t('recordedPulls.unknownReward')
  const count = record?.Count
  const date = pullDate(pull.timestamp)
  return count && count > 0
    ? t('pullControl.details', {name, date, count: number.value.format(count)})
    : [name, date, t('recordedPulls.viewDetails')].join(' · ')
}
const isSelector = computed(() => [6,7,-6,-7].includes(poolStore.poolType ?? 0))
const isOutfit = computed(() => poolStore.poolType === 9 || poolStore.poolType === 10)
const historyAvailable = computed(() => Boolean(users.userId && (poolStore.poolInfo || poolStore.outfitInfo || !poolStore.loading)))
const historyDateRange = computed(() => history.value.dateRange)
const bannerId = computed(() => history.value.banner?.id)
const rewardId = computed(() => history.value.reward?.itemId ?? 0)
const boxTier = computed(() => history.value.boxTier ?? 0)
const acrossPools = ref(false)
const fromDate = ref('')
const throughDate = ref('')
const rank = ref(0)
const outcome = ref('')
const searchControl = ref<{focus(): void} | null>(null)
const dateBounds = computed(() => historyDateBounds(fromDate.value, throughDate.value))
const searchAcross = computed(() => acrossPools.value || poolStore.poolType === undefined)
const periodScope = computed(() => isSelector.value && !searchAcross.value && !!poolStore.poolInfo)
const canChangeLayout = computed(() => searchAcross.value || (!isMysteryBox.value && !isOutfit.value))
const activeLayout = computed(() => canChangeLayout.value ? historyLayout.value : 'list')
const pageSizes = [25, 50, 100, 200]
function readPageSize(layout: string) {
  const size = Number(readPreference('workspace.pageSize.' + layout))
  return pageSizes.includes(size) ? size : 50
}
const pageSize = ref(readPageSize(activeLayout.value))
const cards = computed(() => activeLayout.value === 'cards')
const grid = computed(() => activeLayout.value === 'grid')
const timeline = computed(() => !isMysteryBox.value && !isOutfit.value && poolStore.poolType !== undefined && !showAll.value)
const sharedTimingCap = computed(() => compact.value && activeLayout.value === 'list' && timeline.value && !searchAcross.value
  ? timingEstimate(poolStore.poolType ?? 0, 1)?.hard : undefined)
const filter = computed<Omit<HistoryFilter, 'query' | 'pageSize'> | undefined>(() => {
  if (!dateBounds.value) return
  const preset = historyDateRange.value
  return {
    poolType: poolStore.poolType ?? 0, acrossPools: searchAcross.value, banner: bannerId.value === undefined ? '' : String(bannerId.value),
    ...dateBounds.value, ...(preset ?? {}), rank: timeline.value ? 5 : rank.value,
    outcome: outcome.value, itemId: rewardId.value, boxTier: boxTier.value,
  }
})
const scope = computed(() => {
  const userId = users.userId
  if (!userId || !historyAvailable.value || (isMysteryBox.value && !boxAllVisited.value) || !filter.value) return
  return {userId, poolType: filter.value.poolType, locale: locale.value, filter: filter.value}
})
const {query:allQuery,page,result,state,retry,append,appendFailed,nextPage} = useRecordedPulls(scope,
  (userId, _poolType, search, requestedPage, current, size) =>
    getFilteredHistory(userId, {...current.filter, pageSize:size, query:search}, requestedPage), pageSize)
type TargetSnapshot = {banners: BannerTarget[]; state: 'loading' | 'ready' | 'failed'}
const targetSnapshots = shallowRef(new Map<number, TargetSnapshot>())
const reviewCatalog = shallowRef<ReviewCatalog>(new Map())
const targetRequests = new Map<number, object>()
let targetRevision = 0
const rosterSnapshot = computed(() => targetSnapshots.value.get(poolStore.poolType ?? 0))
function setTargetSnapshot(type: number, snapshot: TargetSnapshot) {
  targetSnapshots.value = new Map(targetSnapshots.value).set(type, snapshot)
}
async function loadTargets(type: number, force = false) {
  const userId = users.userId
  if (!userId || !supportsBannerTargets(type)) return false
  const previous = targetSnapshots.value.get(type)
  if (!force && previous) return previous.state === 'ready'
  const request = {}
  targetRequests.set(type, request)
  const current = () => users.userId === userId && targetRequests.get(type) === request
  setTargetSnapshot(type, {banners: previous?.banners ?? [], state: 'loading'})
  try {
    const banners = await GetBannerTargets(userId, type, locale.value) ?? []
    if (!current()) return false
    reviewCatalog.value = new Map(reviewCatalog.value).set(type, indexReviewBanners(banners))
    setTargetSnapshot(type, {banners, state: 'ready'})
    return true
  } catch {
    if (current()) setTargetSnapshot(type, {banners: previous?.banners ?? [], state: 'failed'})
    return false
  } finally {
    if (current()) targetRequests.delete(type)
  }
}
const detailTypes = ref<number[]>([])
watch([() => users.userId, () => poolStore.poolType, locale, () => users.historyCheckRevision], () => {
  targetRevision++
  targetRequests.clear()
  reviewCatalog.value = new Map()
  targetSnapshots.value = new Map()
}, {flush: 'sync'})
onScopeDispose(() => { targetRevision++; targetRequests.clear(); remoteRequest = undefined })
// A new Custom or Reunion period can add targets before anyone pulls.
// Refresh the roster independently of history and supersede pre-opening requests.
const rosterPeriods = computed(() => isSelector.value && poolStore.poolInfo
  ? (poolStore.poolInfo.bannerPeriods ?? []).map(period => `${period.id}:${period.status}`).join(',')
  : undefined)
watch([() => poolStore.poolInfo?.totalCount, rosterPeriods], ([count, periods], [previous, previousPeriods]) => {
  if (count === undefined || previous === undefined) return
  const changed = periods !== undefined && previousPeriods !== undefined && periods !== previousPeriods
  for (const type of targetSnapshots.value.keys()) {
    if ((changed && type === poolStore.poolType) || (count !== previous && !targetRequests.has(type))) {
      void loadTargets(type, true)
    }
  }
})
watch([() => poolStore.poolType, () => users.userId, () => users.historyCheckRevision, locale,
  result, detailTypes, selection], () => {
  const type = poolStore.poolType
  if (type !== undefined) void loadTargets(type)
  const selected = selection.value?.record.PoolType
  if (selected !== undefined) void loadTargets(selected)
  for (const type of detailTypes.value) void loadTargets(type)
  if (searchAcross.value) {
    for (const type of new Set(result.value?.records.filter(pull => pull.rank === 5).map(pull => pull.poolType))) {
      void loadTargets(type)
    }
  }
}, {immediate: true})
function reviewEntry(record: handler.DisplayRecord) {
  return findReviewBanner(reviewCatalog.value, record.PoolType, record.BannerID, record.ID, record.ItemID)
}
function targetLoadState(type: number) {
  return targetSnapshots.value.get(type)?.state ?? 'loading'
}
async function refreshBannerTargetResults(userId: number, type: number, requireCatalog = true) {
  if (!userId || users.userId !== userId) return false
  const revision = targetRevision
  const previousInfo = poolStore.poolInfo ?? poolStore.outfitInfo
  const [catalog, stats] = await Promise.allSettled([loadTargets(type, true), poolStore.updatePoolInfo(true)])
  if (revision !== targetRevision || users.userId !== userId) return false
  if (scope.value) retry()
  const statsReady = stats.status === 'fulfilled' && !poolStore.loadError &&
    (poolStore.poolType === undefined || (poolStore.poolInfo ?? poolStore.outfitInfo) !== previousInfo)
  return statsReady && (!requireCatalog || (catalog.status === 'fulfilled' && catalog.value))
}
const bannerChoices = ref<{id: number; name: string}[]>([])
watch(result, data => { if (data) bannerChoices.value = data.banners })
const banners = computed(() => {
  const options = new Map(bannerChoices.value.map(banner => [banner.id, banner]))
  const selected = history.value.banner
  if (selected && !options.has(selected.id)) options.set(selected.id, selected)
  return [...options.values()]
})
function choosePeriodBanner(banner?: BannerFilter) {
  if (!periodScope.value || banner?.id === bannerId.value) return
  // The existing history watcher resets paging and discards superseded requests.
  history.value = {...history.value, banner}
}
function selectBanner(event: Event) {
  const value = (event.target as HTMLSelectElement).value
  history.value = {...history.value, banner: banners.value.find(banner => String(banner.id) === value)}
}
function resetFields() {
  acrossPools.value = false
  fromDate.value = ''
  throughDate.value = ''
  rank.value = 0
  outcome.value = ''
  allQuery.value = ''
}
function clearFilters() {
  const banner = periodScope.value ? history.value.banner : undefined
  resetFields()
  history.value = {view:history.value.view, banner}
  page.value = 1
  searchControl.value?.focus()
}
function changeScope() {
  bannerChoices.value = []
  history.value = {...history.value, banner:undefined}
  if (!outcomeOptions.value.includes(outcome.value)) outcome.value = ''
  if (isOutfit.value && !searchAcross.value) rank.value = 0
}
function choosePeriod(period: 'lifetime' | 'month' | 'last30', now = new Date()) {
  const range = mysteryBoxRange(period, now)
  const asInput = (millis: number) => {
    const d = new Date(millis)
    return [d.getFullYear(), String(d.getMonth() + 1).padStart(2, '0'), String(d.getDate()).padStart(2, '0')].join('-')
  }
  changeDates()
  fromDate.value = range ? asInput(range.startInclusive * 1000) : ''
  throughDate.value = range ? asInput(range.endExclusive * 1000 - 1) : ''
}
function changeDates() {
  if (history.value.dateRange) history.value = {...history.value, dateRange:undefined}
}
const filterCount = computed(() => [acrossPools.value, !periodScope.value && history.value.banner, fromDate.value || throughDate.value || historyDateRange.value, !timeline.value && rank.value, outcome.value].filter(Boolean).length)
const selectedPeriod = computed(() => periodScope.value && bannerId.value !== undefined
  ? poolStore.poolInfo?.bannerPeriods?.find(period => period.id === bannerId.value) : undefined)
const showBannerColumn = computed(() => !selectedPeriod.value &&
  (detailed.value || searchAcross.value || (!standard.value && !starter.value && !history.value.banner)))
const hasCardContext = computed(() => cards.value && pagedRows.value.some(row =>
  row.target || row.showIdentifiers || (showBannerColumn.value && !row.resultBanner)))
const showOutcomeColumn = computed(() => {
  if (pagedRows.value.some(row => row.reviewable || (cards.value && row.showOutcome))) return true
  if (!outcomeOptions.value.length) return false
  if (detailed.value || outcome.value) return true
  return !!result.value?.records?.some(row => ['win','loss','guaranteed','initial','featured','offBanner'].includes(row.outcome))
})
const outcomeOptions = computed(() => {
  const before = isDarkwinterUS.value ? ['beforeSelector'] : []
  if (searchAcross.value) return ['featured','offBanner','win','loss','initial','guaranteed','unselected','unknown',...before]
  if (poolStore.poolType === 1) return ['win','loss','guaranteed','unselected','unknown',...before]
  if (isSelector.value) return ['win','loss','initial','guaranteed','unknown']
  return [3,4].includes(poolStore.poolType ?? 0) ? ['featured','offBanner','unknown'] : []
})
function outcomeLabel(value: string, type?: number) {
  if (value === 'beforeSelector' || value === 'unselected' || value === 'featured' || value === 'offBanner') return t(`historyFilters.${value}`)
  if (searchAcross.value && type === undefined && (value === 'win' || value === 'loss')) return t(`historyFilters.${value}`)
  return t(outcomeKey(value), {odds:oddsFor(type ?? poolStore.poolType ?? 0)})
}
function compactOutcome(value: string) {
  const labels = (historyLayoutMessages[locale.value] ?? historyLayoutMessages.en).historyLayout.outcomes
  return Object.prototype.hasOwnProperty.call(labels, value) ? labels[value as keyof typeof labels] : labels.unknown
}
const copyNotice = ref('')
let copyRequest = 0
async function copyName(name: string) {
  const request = ++copyRequest
  copyNotice.value = ''
  try {
    const ok = await ClipboardSetText(name)
    if (request === copyRequest) copyNotice.value = ok ? 'historyFilters.copied' : 'historyFilters.copyFailed'
  } catch {
    if (request === copyRequest) copyNotice.value = 'historyFilters.copyFailed'
  }
}
watch([scope, allQuery, page], () => { copyRequest++; copyNotice.value = '' }, {flush: 'sync'})
const exportBusy = ref(false)
const exportNotice = ref('')
const detailError = ref(false)
let historyGeneration = 0
watch([scope, allQuery], () => {
  historyGeneration++
  exportNotice.value = ''
}, {flush:'sync'})
watch([scope, allQuery, page], () => {
  remoteRequest = undefined
  detailError.value = false
}, {flush:'sync'})
async function exportMatches() {
  const current = scope.value
  if (!current || exportBusy.value || state.value !== 'ready' || !result.value?.total) return
  const generation = historyGeneration
  exportBusy.value = true
  exportNotice.value = ''
  try {
    if (await exportFilteredHistory(current.userId, {...current.filter, pageSize:pageSize.value, query:allQuery.value.trim()}) && generation === historyGeneration) {
      exportNotice.value = 'historyFilters.exported'
    }
  } catch {
    if (generation === historyGeneration) exportNotice.value = 'historyFilters.exportFailed'
  } finally {
    exportBusy.value = false
  }
}
const bannerFilterStatus = ref<HTMLElement|null>(null)
const periodBrowser = ref<InstanceType<typeof SelectorStats> | null>(null)
async function viewBanner(banner: BannerFilter, trigger: HTMLElement) {
  if (!trigger.isConnected || !users.userId || !poolStore.poolInfo) return
  if (!Number.isSafeInteger(banner.id) || banner.id <= 0) return
  if (isSelector.value) {
    if (acrossPools.value) {
      acrossPools.value = false
      changeScope()
    }
    choosePeriodBanner(banner)
  } else {
    resetFields()
    page.value = 1
    history.value = {view: 'all', banner}
  }
  const target = history.value
  await nextTick()
  if (history.value !== target) return
  const bar = bannerFilterStatus.value
  if (bar) {
    if (periodBrowser.value) await periodBrowser.value.focusPicker()
    else bar.focus({preventScroll: true})
    bar.scrollIntoView({block: isSelector.value ? 'start' : 'nearest'})
  }
}
async function clearBannerFilter() {
  history.value = {...history.value, banner: undefined}
  const target = history.value
  await nextTick()
  if (history.value !== target) return
  recordedStatus.value?.focus({preventScroll: true})
  recordedStatus.value?.scrollIntoView({block: 'nearest'})
}
const views = computed<HistoryView[]>(() => isMysteryBox.value ? ['dolls', 'all'] : ['fiveStar', 'all'])
function changeView(view: HistoryView) {
  if (!views.value.includes(view) || view === history.value.view) return
  history.value = {...history.value, view}
  if (isMysteryBox.value && view === 'all') boxAllVisited.value = true
}
function toggleBoxTier() {
  history.value = {...history.value, boxTier: history.value.boxTier ? undefined : 5}
}
function moveBoxTab(event: KeyboardEvent) {
  const other = showAll.value ? 'dolls' : 'all'
  const target = {Home: 'dolls', End: 'all', ArrowLeft: other, ArrowRight: other}[event.key]
  if (target !== 'dolls' && target !== 'all') return
  event.preventDefault()
  const tab = (event.currentTarget as HTMLElement).querySelector<HTMLElement>(`#box-tab-${target}`)
  changeView(target)
  tab?.focus()
}
async function setRewardFilter(reward?: RewardFilter, dateRange?: MysteryBoxRange) {
  if (reward) {
    if (reward.itemId <= 0) return
    resetFields()
  }
  history.value = reward
    ? {view: 'all', reward, dateRange}
    : {...history.value, reward: undefined}
  page.value = 1
  boxAllVisited.value = true
  const target = history.value
  await nextTick()
  if (history.value !== target) return
  const anchor = reward || history.value.dateRange ? rewardFilterStatus.value : recordedStatus.value
  anchor?.focus({preventScroll: true})
  anchor?.scrollIntoView({block: 'nearest'})
}
async function clearHistoryDate() {
  history.value = {...history.value, dateRange: undefined}
  await nextTick()
  ;(history.value.reward ? rewardFilterStatus.value : recordedStatus.value)?.focus({preventScroll: true})
}
const rewardFilterStatus = ref<HTMLElement|null>(null)
const recordedStatus = ref<HTMLElement|null>(null)
function retryFromButton() {
  recordedStatus.value?.focus()
  retry()
}
// Lineup changes and countdown updates do not change historical pulls.
watch([() => users.historyCheckRevision, () => poolStore.poolInfo?.totalCount ?? poolStore.outfitInfo?.totalCount],
  ([revision, count], [oldRevision, oldCount]) => {
    if (scope.value && (revision !== oldRevision || (count !== undefined && oldCount !== undefined && count !== oldCount))) retry()
  })
watch([() => users.userId, () => poolStore.poolType], () => {
  detailTrigger = undefined
  boxAllVisited.value = false
  filtersOpen.value = false
  selection.value = null
  detailTypes.value = []
  history.value = {view: isMysteryBox.value ? 'dolls' : 'fiveStar'}
  bannerChoices.value = []
  resetFields()
}, {flush:'sync'})
const unknownRarities = computed(() => {
  const count = poolStore.poolInfo?.unknownRankCount
  return count ? t('uncertainty.count', {count}) : undefined
})
const averageWarning = computed(() => unknownRarities.value ? t('uncertainty.average') : undefined)
const rewardName = (name: string, id: number) => name === `Unknown #${id}` ? '' : name
function boxTierNote(pull: handler.RecordedPull & {dropTier?: number}) {
  const tier = pull.dropTier
  if (tier !== 2 && tier !== 3 && tier !== 4 && tier !== 5) return t('mysteryBox.unknownBoxTier')
  if (tier !== pull.rank) return t('mysteryBox.boxTier', {tier})
}
const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const number = computed(() => new Intl.NumberFormat(formatLocale.value))
const pullTime = computed(() => new Intl.DateTimeFormat(formatLocale.value, {timeStyle: 'medium'}))
const civilDate = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium'}))
const historyDateLabel = computed(() => historyDateRange.value && mysteryBoxRangeLabel(historyDateRange.value, civilDate.value))
const date = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle:'medium', timeStyle:'medium'}))
function pullDate(timestamp: number) {
  return timestamp > 0 && timestamp < 253402300800
    ? date.value.format(timestamp * 1000) : t('selector.unknownDate')
}
const percent = computed(() => new Intl.NumberFormat(formatLocale.value, {style: 'percent', maximumFractionDigits: 2}))
const hasHeadlinePity = computed(() => Boolean(poolStore.poolInfo?.totalCount) && [1, 2, 3, 4, 5].includes(poolStore.poolType ?? 0))
const featuredPool = computed(() => [3,4].includes(poolStore.poolType ?? 0))
const overviewHeading = ref<HTMLElement>()
const historyHeading = ref<HTMLElement>()
function jumpTo(heading?: HTMLElement) {
  heading?.focus({preventScroll: true})
  heading?.scrollIntoView({block:'start'})
}
function ratio(numerator: number, denominator: number) {
  return denominator > 0 && Number.isFinite(numerator) && numerator >= 0
    ? percent.value.format(numerator / denominator) : '—'
}
function averageLabel(value: number, samples: number) {
  return samples > 0 && Number.isFinite(value) && value > 0
    ? number.value.format(Math.round(value * 10) / 10) : '—'
}
const summary = computed(() => {
  const info = poolStore.poolInfo
  if (!info) return
  const {rank5Count: drops, totalCount: pulls, storedCount: tail} = info
  // Separate counters have multiple tails. The server already sums their completed sequences.
  const completed = isSelector.value ? info.rank5Avg : drops ? (pulls - tail) / drops : 0
  // The backend reads the full account history before filtering or paging.
  // Preserve all spending, including unused pity. An unresolved 5★ changes
  // the possible number of featured copies, never the number of pulls.
  const unknown = featuredPool.value ? info.unknownOutcomes : 0
  const featured = drops - info.missingCount - unknown
  const high = averageLabel(pulls / featured, featured)
  const low = averageLabel(pulls / (featured + unknown), featured + unknown)
  const attempts = info.targetAttempts
  const losses = attempts - info.targetWins
  const validRate = attempts > 0 && losses >= 0 && losses <= attempts
  const missingIDs = unknown > 0 ? [...new Set(info.recordList?.filter(r => !r.TargetKnown && r.BannerID > 0).map(r => r.BannerID))] : []
  return {
    average: averageLabel(completed, drops),
    spent: averageLabel(info.rank5Spent, drops),
    featuredSpent: featured > 0 && unknown > 0 ? `${low}–${high}` : high,
    missRate: validRate ? ratio(losses, attempts) : '—',
    chanceSample: validRate ? t('historyFilters.chanceSample', {losses: number.value.format(losses), attempts: number.value.format(attempts)}) : '',
    unknown, featured, missingIDs,
  }
})
const range = computed(() => {
  const current = result.value
  if (!current?.records?.length) return
  const offset = (current.page - 1) * current.pageSize
  return {start:offset+1,end:offset+current.records.length,total:current.total}
})
const showPager = computed(() => (result.value?.total ?? 0) > 25)
const historyTable = ref<HTMLElement>()
const canLoadMore = computed(() => nextPage(result.value) !== undefined && (state.value !== 'error' || appendFailed.value))
async function loadMore(event: MouseEvent) {
  const button = event.currentTarget as HTMLButtonElement
  const {ownerDocument} = button
  const keyboard = event.detail === 0 && ownerDocument.activeElement === button
  const added = await append()
  if (!keyboard || !added) return
  await nextTick()
  if (result.value !== added.result || (isMysteryBox.value && !showAll.value) ||
      (ownerDocument.activeElement !== button && (button.isConnected || ownerDocument.activeElement !== ownerDocument.body))) return
  const target = added.index === undefined
    ? recordedStatus.value : historyTable.value?.querySelectorAll<HTMLTableRowElement>('tbody tr')[added.index]
  target?.focus({preventScroll:true})
  target?.scrollIntoView({block:'nearest', inline:'nearest'})
}
// Keep a visible record anchored when the new size puts it halfway down a page.
let pendingAnchor: {index: number; top?: number; focus?: boolean} | undefined
watch([scope, allQuery], () => { pendingAnchor = undefined }, {flush: 'sync'})
watch(result, async current => {
  const anchor = pendingAnchor
  if (!current || !anchor) return
  pendingAnchor = undefined
  await nextTick()
  if (current !== result.value) return
  if (anchor.focus) {
    recordedStatus.value?.focus({preventScroll:true})
    recordedStatus.value?.scrollIntoView({block:'start'})
  } else if (anchor.top !== undefined) {
    const row = historyTable.value?.querySelectorAll('tbody tr')[anchor.index - (current.page - 1) * current.pageSize]
    const main = row?.closest('.dashboard-content')
    if (row && main) main.scrollTop += row.getBoundingClientRect().top - anchor.top
  }
})
// Several rotations can have the same localized name. Identify that period by its
// actual opening date, falling back to the banner ID if the date is ambiguous.
const periodLabels = computed(() => {
  const labels = new Map<number, string>()
  if (!periodScope.value || !showBannerColumn.value) return labels
  const names = new Map<string, number>()
  const dates = new Map<string, number>()
  const periods = (poolStore.poolInfo?.bannerPeriods ?? []).map(period => {
    const name = period.name?.trim() ?? ''
    const date = period.startTime > 0 && period.startTime < 253402300800
      ? civilDate.value.format(period.startTime * 1000) : ''
    names.set(name, (names.get(name) ?? 0) + 1)
    dates.set(date, (dates.get(date) ?? 0) + 1)
    return {id: period.id, name, date}
  })
  for (const {id, name, date} of periods) {
    if (name && names.get(name) === 1) continue
    labels.set(id, date && dates.get(date) === 1
      ? t('poolHeadline.openedOn', {date}) : t('selector.banner', {id}))
  }
  return labels
})
function historyBanner(pull: HistoryPull) {
  return periodLabels.value.get(pull.bannerId) || pull.bannerName || t('selector.banner', {id:pull.bannerId})
}
const pagedRows = computed(() => (result.value?.records ?? []).map(pull => {
  const record = pagedDetail(pull)
  const entry = findReviewBanner(reviewCatalog.value, pull.poolType, pull.bannerId, pull.id, pull.itemId)
  const eligible = pull.poolType === 1 && entry && eligibleReviewPull(entry.pull)
  const canReview = pull.rank === 5 && !pull.outfitCategory && (eligible || (isSelectorReviewPool(pull.poolType) && isRecordedPullId(pull.id)))
  const unresolved = !pull.outcome || pull.outcome === 'unknown'
  const reviewable = canReview && (theme.reviewButtons === 'always' || (theme.reviewButtons !== 'hidden' && unresolved))
  let target = ''
  if (pull.rank === 5 && pull.outcome !== 'beforeSelector' && (pull.poolType === 1 || isSelectorReviewPool(pull.poolType))) {
    if (pull.poolType === 1 && pull.targetId === 0) target = t('pullReview.unselected')
    if (pull.targetId > 0) target = t('pullReview.target', {
      target: pull.targetName || t('recordedPulls.itemId', {id: pull.targetId}),
    })
  }
  const name = rewardName(pull.name, pull.itemId) || t('recordedPulls.unknownReward')
  const timingCount = timeline.value && !searchAcross.value && record && record.Count > 0 ? record.Count : undefined
  const gridCount = grid.value && timingCount !== undefined && pull.rank === 5 && (starter.value || timingEstimate(pull.poolType, timingCount))
    ? timingCount : undefined
  const showOutcome = grid.value && pull.rank === 5 && [1,3,4,6,7,-6,-7].includes(pull.poolType) || Boolean(canReview || (pull.outcome && (detailed.value || pull.outcome !== 'unknown' || outcome.value)))
  const resultBanner = cards.value && showBannerColumn.value && !searchAcross.value && !reviewable &&
    (pull.outcome === 'featured' || pull.outcome === 'offBanner') ? pull.bannerName : undefined
  const showIdentifiers = detailed.value || !rewardName(pull.name, pull.itemId)
  return {pull, record, reviewable: Boolean(reviewable), target, name, timingCount, gridCount, showOutcome, resultBanner, showIdentifiers,
    hasDetails: Boolean(record || hasRemoteDetails(pull))}
}))
async function openPagedReview(pull: HistoryPull, record: handler.DisplayRecord | undefined, trigger: HTMLElement) {
  if (selection.value) return
  if (record) { openReview(record, trigger); return }
  await openRemoteDetails(pull, trigger, true)
}
const coverage = computed(() => result.value?.coverage)
// Compare local calendar dates, so an evening pull covers its whole calendar day.
const coverageWarning = computed(() => {
  const saved = coverage.value
  const bounds = filter.value
  if (!saved?.saved || !bounds || (!bounds.startInclusive && !bounds.endExclusive)) return ''
  if (!saved.first || !saved.last || (bounds.endExclusive && bounds.endExclusive <= saved.first) || bounds.startInclusive > saved.last) return 'historyFilters.outside'
  const first = new Date(saved.first * 1000)
  const last = new Date(saved.last * 1000)
  const start = first.setHours(0, 0, 0, 0) / 1000
  const end = last.setHours(24, 0, 0, 0) / 1000
  return (bounds.startInclusive && bounds.startInclusive < start) || bounds.endExclusive > end ? 'historyFilters.partial' : ''
})
function poolLabel(type: number) {
  const key = `gacha.type.${type}`
  const translated = t(key)
  return translated === key ? t('gacha.unknownType', {id:type}) : translated
}
function hasRemoteDetails(pull: HistoryPull) {
  return searchAcross.value && pull.poolType !== poolStore.poolType &&
    pull.poolType !== 9 && pull.poolType !== 10 && !pull.outfitCategory && pull.rank === 5
}
async function openRemoteDetails(pull: HistoryPull, trigger: HTMLElement, review = false) {
  const userId = users.userId
  if (!userId || selection.value || remoteRequest?.trigger === trigger) return
  const request = {trigger}
  remoteRequest = request
  const current = () => remoteRequest === request && users.userId === userId && trigger.isConnected && !selection.value
  detailError.value = false
  try {
    const records = await GetItemHistory(userId, pull.itemId)
    if (!current()) return
    const record = records.find(record => record.ID === pull.id && record.ItemID === pull.itemId &&
      record.BannerID === pull.bannerId && record.PoolType === pull.poolType)
    if (record) selectRecord(record, review, trigger)
    else if (review) selectRecord(historyReviewRecord(pull), true, trigger)
    else detailError.value = true
  } catch {
    if (current()) {
      if (review) selectRecord(historyReviewRecord(pull), true, trigger)
      else detailError.value = true
    }
  } finally {
    if (remoteRequest === request) remoteRequest = undefined
  }
}
function historyReviewRecord(pull: HistoryPull) {
  return new handler.DisplayRecord({
    ID: pull.id, ItemID: pull.itemId, PoolType: pull.poolType, BannerID: pull.bannerId,
    BannerName: pull.bannerName, Name: pull.name, Timestamp: pull.timestamp, Outcome: pull.outcome,
  })
}
function openPagedDetails(event: MouseEvent, pull: HistoryPull, record?: handler.DisplayRecord) {
  if (selection.value || !canOpenPull(event)) return
  const trigger = event.currentTarget as HTMLElement
  if (record) openDetails(record, trigger)
  else if (hasRemoteDetails(pull)) void openRemoteDetails(pull, trigger)
}
function turnPage(requested: number) {
  const current = result.value
  if (!current || state.value === 'loading' || !Number.isInteger(requested) || requested < 1 ||
      requested > Math.ceil(current.total / current.pageSize) || requested === current.page) return
  pendingAnchor = {index: (requested - 1) * current.pageSize, focus:true}
  if (page.value === requested) retry()
  else page.value = requested
}
function changePageSize(size: number) {
  if (size === pageSize.value || !pageSizes.includes(size)) return
  const current = result.value
  const rows = historyTable.value?.querySelectorAll('tbody tr')
  const main = historyTable.value?.closest('.dashboard-content')
  let index = current ? (current.page - 1) * current.pageSize : (page.value - 1) * pageSize.value
  let top: number | undefined
  if (main && rows && current) {
    const bounds = main.getBoundingClientRect()
    const visible = Array.from(rows).findIndex(row => {
      const rect = row.getBoundingClientRect()
      return rect.bottom > bounds.top && rect.top < bounds.bottom
    })
    if (visible >= 0) {
      top = rows[visible].getBoundingClientRect().top
      index += visible
    }
  }
  pageSize.value = size
  pendingAnchor = {index, top}
  const next = Math.floor(index / size) + 1
  if (page.value === next) retry()
  else page.value = next
}
function savePageSize(size: number) {
  if (!pageSizes.includes(size)) return
  writePreference('workspace.pageSize.' + activeLayout.value, String(size))
  changePageSize(size)
}
watch(activeLayout, layout => changePageSize(readPageSize(layout)), {flush:'sync'})

function gridTiming(pool: number, count: number, estimated?: boolean) {
  const pulls = t('guide.pulls', {count: (estimated ? '≈' : '') + number.value.format(count)})
  if (Math.abs(pool) === 5) return pulls
  return pulls + ' · ' + (estimated ? t('uncertainty.timing') : t('luck.' + timingEstimate(pool, count)?.band))
}
</script>

<template>
  <div class="pool-page" :class="{'more-data': detailed, 'history-compact': compact}">
    <section v-if="!users.userId" class="welcome-panel">
      <p class="eyebrow">Elmo Tracker · Girls’ Frontline 2: Exilium</p>
      <h1>{{ $t('guide.welcome') }}</h1>
      <p>{{ $t('guide.welcomeBody') }}</p>
      <ol><li>{{ $t('guide.welcome1') }}</li><li>{{ $t('guide.welcome2') }}</li><li>{{ $t('guide.welcome3') }}</li></ol>
    </section>
    <header v-else-if="poolStore.poolType !== undefined" class="page-heading" ref="overviewHeading" tabindex="-1">
      <div class="heading-title">
        <h1>{{ $te(`gacha.type.${poolStore.poolType}`) ? $t(`gacha.type.${poolStore.poolType}`) : $t('gacha.unknownType', {id: poolStore.poolType}) }}</h1>
        <p v-if="standard && poolStore.poolInfo && poolStore.poolInfo.latestPull > 0 && poolStore.poolInfo.latestPull < 253402300800" class="heading-meta">{{ t('poolHeadline.latest', {date: civilDate.format(poolStore.poolInfo.latestPull * 1000)}) }}</p>
        <p v-else-if="isMysteryBox && poolStore.poolInfo" class="heading-meta">{{ t('mysteryBox.savedPulls', {total: number.format(poolStore.poolInfo.totalCount)}) }}</p>
      </div>
      <button v-if="historyAvailable" class="section-jump" type="button" @click="jumpTo(historyHeading)">{{ t('historyFilters.jump') }} <span aria-hidden="true">↓</span></button>
      <fieldset class="data-view">
        <legend class="sr-only">{{ t('historyFilters.dataView') }}</legend>
        <label v-for="mode in ['summary', 'detailed']" :key="mode">
          <input v-model="detailed" class="sr-only" type="radio" name="workspace-data-view" :value="mode === 'detailed'">
          <span>{{ t(`historyFilters.${mode}`) }}</span>
        </label>
      </fieldset>
    </header>
    <StarterSummary v-if="starter && users.userId && poolStore.poolInfo && poolStore.poolType !== undefined" :pool-type="poolStore.poolType" :info="poolStore.poolInfo" :detailed="detailed"/>
    <PoolHeadline v-else-if="users.userId && poolStore.poolType !== undefined && poolStore.poolInfo" :pool-type="poolStore.poolType" :info="poolStore.poolInfo"
      @view-banner="viewBanner" @view-pull="openDetails">
      <template v-if="standard && poolStore.poolInfo" #totals>
        <div class="summary-totals">
          <div><span>{{ t('gacha.statistic.totalCount') }}</span><strong>{{ number.format(poolStore.poolInfo.totalCount) }}</strong></div>
          <div><span>{{ t('gacha.statistic.rank5Data') }}</span><strong data-rarity="5">{{ number.format(poolStore.poolInfo.rank5Count) }} <small v-if="detailed">{{ ratio(poolStore.poolInfo.rank5Count, poolStore.poolInfo.totalCount) }}</small></strong></div>
          <div><span>{{ t('selector.average') }}</span><strong>{{ summary?.average }}</strong></div>
        </div>
        <StandardStats :info="poolStore.poolInfo" :detailed="detailed" :banners="rosterSnapshot?.banners ?? []"/>
        <div v-if="detailed" class="summary-extra">
          <span>{{ t('selector.spent') }} <strong>{{ summary?.spent }}</strong></span>
          <span v-for="[stars, count] in [[4,poolStore.poolInfo.rank4Count], [3,poolStore.poolInfo.rank3Count]]" :key="stars">
            <strong :data-rarity="stars">{{ stars }}★</strong> {{ number.format(count) }} · {{ ratio(count, poolStore.poolInfo.totalCount) }}
          </span>
        </div>
        <div v-if="unknownRarities || averageWarning" class="summary-note">{{ [unknownRarities, averageWarning].filter(Boolean).join(' · ') }}</div>
      </template>
    </PoolHeadline>
    <p v-if="poolStore.loadError && (poolStore.poolInfo || poolStore.outfitInfo)" class="help-panel" role="status">
      {{ $t('guide.loadFailed') }}
      <button type="button" class="text-link ml-2" @click="poolStore.updatePoolInfo()">{{ $t('guide.retry') }}</button>
    </p>
    <OutfitStats v-if="poolStore.outfitInfo" :key="`${users.userId}:${poolStore.poolType}`" :info="poolStore.outfitInfo"/>
    <template v-else-if="poolStore.poolInfo">
      <p v-if="!poolStore.poolInfo.totalCount" class="help-panel">{{ $t('guide.noRecords') }}</p>
      <p v-else-if="!starter && !isMysteryBox && !poolStore.poolInfo.rank5Count" class="detail-note">{{ t('selector.noFiveStars') }} {{ t('historyFilters.unavailable') }}</p>
      <template v-if="!isMysteryBox && !standard && !starter && summary">
        <div class="pool-figures">
          <div class="primary-figures">
            <PoolStatistic :title="t('gacha.statistic.totalCount')" :value="poolStore.poolInfo.totalCount"/>
            <PoolStatistic v-if="!hasHeadlinePity && !isSelector && poolStore.poolInfo.totalCount" :title="t('gacha.statistic.pityCount')" :value="poolStore.poolInfo.storedCount" :warning="poolStore.poolInfo.pityEstimated ? t('uncertainty.pity') : undefined"/>
            <PoolStatistic class="text-yellow-300" :title="t('gacha.statistic.rank5Data')" :value="poolStore.poolInfo.rank5Count" :note="ratio(poolStore.poolInfo.rank5Count, poolStore.poolInfo.totalCount)"/>
            <PoolStatistic :title="t('selector.average')" :note="summary.average"/>
            <PoolStatistic v-if="isSelector || !featuredPool" :title="t('selector.spent')" :note="summary.spent"/>
            <template v-if="featuredPool">
              <PoolStatistic :title="t('historyFilters.featuredSpent')" :note="summary.featuredSpent"/>
              <PoolStatistic :title="t('historyFilters.chanceMiss')" :note="summary.missRate"/>
            </template>
          </div>
          <div v-if="detailed" class="secondary-figures" :class="{'selector-secondary': isSelector}">
            <span v-for="[stars, count] in [[4,poolStore.poolInfo.rank4Count],[3,poolStore.poolInfo.rank3Count]]" :key="stars">
              {{ t(`gacha.statistic.rank${stars}Data`) }} <strong :data-rarity="stars">{{ number.format(count) }}</strong> · {{ ratio(count, poolStore.poolInfo.totalCount) }}
            </span>
            <span v-if="featuredPool">{{ t('selector.spent') }} <strong>{{ summary.spent }}</strong></span>
            <span v-if="featuredPool && !summary.unknown && summary.chanceSample">{{ summary.chanceSample }}</span>
            <template v-if="isSelector">
              <span>{{ t('selector.expired') }} <strong>{{ poolStore.poolInfo.bannerPeriods?.some(b => b.status === 'expired' && b.pityEstimated) ? '≈' : '' }}{{ number.format(poolStore.poolInfo.expiredPity) }}</strong></span>
              <span v-if="poolStore.poolInfo.pendingPity">{{ t('selector.pending') }} <strong>{{ number.format(poolStore.poolInfo.pendingPity) }}</strong></span>
              <span v-if="poolStore.poolInfo.targetAttempts">{{ t('selector.winRate') }} <strong>{{ ratio(poolStore.poolInfo.targetWins, poolStore.poolInfo.targetAttempts) }}</strong> ({{ number.format(poolStore.poolInfo.targetWins) }}/{{ number.format(poolStore.poolInfo.targetAttempts) }})</span>
              <span v-else>{{ t('selector.noAttempts') }}</span>
              <span v-if="poolStore.poolInfo.unknownOutcomes">{{ t('selector.unknownOutcomes') }} <strong>{{ number.format(poolStore.poolInfo.unknownOutcomes) }}</strong></span>
            </template>
          </div>
          <details v-if="summary.unknown" class="featured-coverage">
            <summary>{{ t('historyFilters.unknownFeatured', {unknown: number.format(summary.unknown), total: number.format(poolStore.poolInfo.rank5Count)}) }}</summary>
            <p>{{ summary.featured > 0 ? t('historyFilters.spendingRange', {min: number.format(summary.featured), max: number.format(summary.featured + summary.unknown)}) : t('historyFilters.noFeatured') }}</p>
            <p>{{ summary.chanceSample || t('historyFilters.noChance') }}</p>
            <p v-if="summary.missingIDs.length">{{ t('historyFilters.affectedBanners', {ids: summary.missingIDs.join(', ')}) }}</p>
          </details>
          <p v-else-if="featuredPool && poolStore.poolInfo.rank5Count && (!summary.chanceSample || !summary.featured)" class="summary-note">{{ !summary.featured ? t('historyFilters.noFeatured') : t('historyFilters.noChance') }}</p>
          <p v-if="unknownRarities" class="summary-note">{{ [unknownRarities, averageWarning].filter(Boolean).join(' · ') }}</p>
        </div>
        <details v-if="isSelector" class="help-panel">
          <summary>{{ t('dashboard.details') }}</summary>
          <p class="mt-4 detail-note">{{ t('selector.explanation') }}</p>
          <p class="mt-2 detail-note">{{ t('selector.historyNote') }}</p>
          <p v-if="detailed && poolStore.poolInfo.recordList?.length" class="mt-2 detail-note">{{ t('character.labelReviewHint') }}</p>
        </details>
      </template>

      <div v-if="isMysteryBox && streak" class="stats-grid mystery-streak">
        <PoolStatistic class="text-yellow-300" :title="t('mysteryBox.pullsSinceDoll', {name: streak.name})" :value="streak.pulls"
          :note="t('mysteryBox.lastPulled', {date: streak.lastPulled > 0 && streak.lastPulled < 253402300800 ? civilDate.format(streak.lastPulled * 1000) : t('selector.unknownDate')})"/>
      </div>

    </template>
    <section v-else-if="users.userId && poolStore.hiddenPoolCount && !poolStore.poolTypes.length" class="empty-state pool-empty-state">
      <h1>{{ $t('dashboard.noVisiblePools') }}</h1>
      <p>{{ $t('dashboard.hiddenPools', {count: poolStore.hiddenPoolCount}) }}</p>
      <button ref="poolRecovery" type="button" class="action-button" @click="emit('show-all-pools')">{{ $t('dashboard.showAllPools') }}</button>
    </section>
    <div v-else-if="users.userId && !poolStore.outfitInfo" class="empty-state">
      <div v-if="poolStore.loading" class="loading-bars" aria-hidden="true"><i/><i/><i/></div>
      <p role="status">{{ $t(poolStore.loading ? 'guide.loading' : poolStore.loadError ? 'guide.loadFailed' : 'guide.noRecords') }}</p>
      <button v-if="poolStore.loadError && !poolStore.loading" type="button" class="text-link mt-2" @click="poolStore.updatePoolInfo()">{{ $t('guide.retry') }}</button>
    </div>
    <PullDistribution v-if="poolStore.poolInfo && !starter && !isMysteryBox && !isOutfit" :pool-type="poolStore.poolType" :records="poolStore.poolInfo.recordList"/>
    <BannerTargets v-if="users.userId && poolStore.poolType !== undefined && supportsBannerTargets(poolStore.poolType) && poolStore.poolInfo"
      :pool-type="poolStore.poolType" :banners="rosterSnapshot?.banners ?? []"
      :load-state="rosterSnapshot?.state ?? 'loading'" @retry="loadTargets(poolStore.poolType, true)"/>
    <template v-if="historyAvailable">
      <div v-if="isMysteryBox" class="section-heading history-heading">
        <h2 ref="historyHeading" tabindex="-1">{{ t('gacha.records.title') }}</h2>
        <button v-if="poolStore.poolType !== undefined" type="button" class="section-jump" @click="jumpTo(overviewHeading)">{{ t('historyFilters.back') }} <span aria-hidden="true">↑</span></button>
        <div class="history-view" role="tablist" :aria-label="t('recordedPulls.view')" @keydown="moveBoxTab">
          <button v-for="view in views" :id="`box-tab-${view}`" :key="view" type="button" role="tab"
            class="action-button" :aria-selected="history.view === view" :tabindex="history.view === view ? 0 : -1"
            :aria-controls="`box-panel-${view}`" @click="changeView(view)">
            {{ view === 'dolls' ? dollTab : t('mysteryBox.allPulls') }}
          </button>
        </div>
      </div>
      <div v-else class="section-heading history-heading">
        <h2 ref="historyHeading" tabindex="-1">{{ t('historyFilters.title') }}</h2>
        <el-tooltip v-if="timeline && !isSelector" effect="dark" popper-class="records-help" :content="t('gacha.records.tip')" placement="top">
          <button type="button" class="record-help-button" :aria-label="t('gacha.records.tip')">?</button>
          <template #content><div class="record-help-content">{{ t('gacha.records.tip') }}</div></template>
        </el-tooltip>
        <button v-if="poolStore.poolType !== undefined" type="button" class="section-jump" @click="jumpTo(overviewHeading)">{{ t('historyFilters.back') }} <span aria-hidden="true">↑</span></button>
        <div v-if="!isOutfit && poolStore.poolType !== undefined" class="history-view" role="group" :aria-label="t('recordedPulls.view')">
          <button v-for="view in views" :key="view" type="button" class="action-button" :aria-pressed="history.view === view" @click="changeView(view)">
            {{ t(view === 'fiveStar' ? 'historyFilters.timeline' : 'recordedPulls.all') }}
          </button>
        </div>
      </div>

      <div v-if="isMysteryBox" v-show="!showAll" id="box-panel-dolls" role="tabpanel" aria-labelledby="box-tab-dolls" class="recorded-history">
        <p v-if="!dolls.length" class="detail-note" tabindex="0">{{ t('mysteryBox.noDolls') }}</p>
        <MysteryBoxDolls v-for="doll in dolls" :key="`${users.userId}:${doll.itemId}`" :doll="doll" :detailed="detailed"
          :total="poolStore.poolInfo?.totalCount ?? 0" :show-rate="dolls.length === 1" :verified-name="fiveStarDoll?.itemId === doll.itemId ? fiveStarDoll?.name : undefined" :find-record="findRecord" @select="openDetails"/>
      </div>
      <div v-show="!isMysteryBox || showAll" class="recorded-history"
        :id="isMysteryBox ? 'box-panel-all' : undefined" :role="isMysteryBox ? 'tabpanel' : undefined"
        :aria-labelledby="isMysteryBox ? 'box-tab-all' : undefined">
        <button v-if="isMysteryBox" type="button" class="action-button justify-self-start box-tier-filter"
          :aria-pressed="history.boxTier === 5" @click="toggleBoxTier">{{ fiveStarDoll ? t('mysteryBox.dollOnly', {name: fiveStarDoll.name}) : t('mysteryBox.boxFiveStar') }}</button>
        <div v-if="history.reward || historyDateLabel" ref="rewardFilterStatus" class="history-view" tabindex="-1">
          <template v-if="history.reward">
            <p>{{ t('mysteryBox.filteredReward', {name: rewardName(history.reward.name, history.reward.itemId) || t('recordedPulls.unknownReward'), id: history.reward.itemId}) }}</p>
            <button type="button" class="action-button" @click="setRewardFilter()">{{ t('recordedPulls.clearRewardFilter') }}</button>
          </template>
          <template v-if="historyDateLabel">
            <p>{{ t('recordedPulls.filteredDates', {range: historyDateLabel}) }}</p>
            <button type="button" class="action-button" @click="clearHistoryDate">{{ t('recordedPulls.clearDateFilter') }}</button>
          </template>
        </div>
        <div v-if="periodScope && poolStore.poolInfo" ref="bannerFilterStatus" class="period-navigation" tabindex="-1">
          <SelectorStats ref="periodBrowser" :info="poolStore.poolInfo" :banner-id="bannerId" :detailed="detailed" @choose="choosePeriodBanner"/>
        </div>
        <div v-else-if="history.banner" ref="bannerFilterStatus" class="history-view banner-filter" tabindex="-1">
          <p>{{ t('recordedPulls.filteredBanner', {name: history.banner.name || t('selector.banner', {id: history.banner.id})}) }}</p>
          <button type="button" class="action-button clear-banner-filter" @click="clearBannerFilter">{{ t('recordedPulls.clearBannerFilter') }}</button>
        </div>
        <div class="history-toolbar">
          <RecordSearch ref="searchControl" v-model="allQuery" all-pulls compact :scope-text="t('historyFilters.scope')"/>
          <button type="button" class="action-button filter-toggle" :aria-expanded="filtersOpen" aria-controls="history-filters" @click="filtersOpen = !filtersOpen">
            <svg viewBox="0 0 20 20" height="16" width="16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" aria-hidden="true"><path d="M2 6h4m4 0h8M2 14h8m4 0h4"/><circle cx="8" cy="6" r="2"/><circle cx="12" cy="14" r="2"/></svg>
            {{ t('historyFilters.filters') }}<span v-if="filterCount"> · {{ number.format(filterCount) }}</span>
          </button>
          <div v-if="canChangeLayout" class="history-layout-controls">
            <fieldset class="history-layout">
              <legend class="sr-only">{{ $t('historyLayout.label') }}</legend>
              <label v-for="layout in historyLayouts" :key="layout">
                <input class="sr-only" type="radio" name="workspace-history-layout" :value="layout"
                  :checked="historyLayout === layout" @change="historyLayout = layout">
                <span>
                  <svg viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.2" aria-hidden="true" focusable="false">
                    <path v-if="layout === 'list'" d="M2 4h2m2 0h8M2 8h2m2 0h8M2 12h2m2 0h8"/>
                    <path v-else-if="layout === 'cards'" d="M2 3h5v10H2zM9 3h5v10H9z"/>
                    <path v-else d="M2 2h5v5H2zM9 2h5v5H9zM2 9h5v5H2zM9 9h5v5H9z"/>
                  </svg>
                  {{ $t(`historyLayout.${layout}`) }}
                </span>
              </label>
            </fieldset>
            <GridPortraitControl v-if="grid && hasBundledRewardArtwork"/>
          </div>
          <button v-if="filterCount" type="button" class="text-link clear-history" @click="clearFilters">{{ t('historyFilters.clear') }}</button>
        </div>
        <div v-show="filtersOpen" id="history-filters" class="expanded-filters">
        <div class="history-view period-actions" role="group" :aria-label="t('mysteryBox.rewardPeriod')">
          <span class="detail-note">{{ t('mysteryBox.rewardPeriod') }}</span>
          <button type="button" class="text-link" @click="choosePeriod('lifetime')">{{ t('mysteryBox.lifetime') }}</button>
          <button type="button" class="text-link" @click="choosePeriod('month')">{{ t('mysteryBox.thisMonth') }}</button>
          <button type="button" class="text-link" @click="choosePeriod('last30')">{{ t('mysteryBox.last30Days') }}</button>
        </div>
        <div class="history-filters">
          <label v-if="poolStore.poolType !== undefined" class="scope-toggle">
            <input v-model="acrossPools" type="checkbox" @change="changeScope"> {{ t('historyFilters.acrossPools') }}
          </label>
          <label v-if="!periodScope"><span>{{ t('recordedPulls.banner') }}</span>
            <select :value="filter?.banner ?? (history.banner ? String(history.banner.id) : '')" @change="selectBanner">
              <option value="">{{ t('historyFilters.anyBanner') }}</option>
              <option v-for="banner in banners" :key="banner.id" :value="String(banner.id)">{{ banner.name || t('selector.banner', {id:banner.id}) }}</option>
            </select>
          </label>
          <label><span>{{ t('historyFilters.from') }}</span><input v-model="fromDate" type="date" :aria-invalid="!dateBounds" @change="changeDates"></label>
          <label><span>{{ t('historyFilters.through') }}</span><input v-model="throughDate" type="date" :aria-invalid="!dateBounds" @change="changeDates"></label>
          <label v-if="!timeline && (!isOutfit || searchAcross)"><span>{{ t('recordedPulls.rarity') }}</span>
            <select v-model="rank">
              <option :value="0">{{ t('historyFilters.anyRank') }}</option>
              <option v-for="grade in [5,4,3,2]" :key="grade" :value="grade">{{ t('recordedPulls.stars', {count:grade}) }}</option>
              <option :value="-1">{{ t('recordedPulls.unknownRarity') }}</option>
            </select>
          </label>
          <label v-if="outcomeOptions.length"><span>{{ t('historyFilters.outcome') }}</span>
            <select v-model="outcome">
              <option value="">{{ t('historyFilters.anyOutcome') }}</option>
              <option v-for="value in outcomeOptions" :key="value" :value="value">{{ outcomeLabel(value) }}</option>
            </select>
          </label>
        </div>
        <div class="history-view">
          <span class="detail-note">{{ t('historyFilters.scope') }}</span>
          <button type="button" class="action-button" :disabled="exportBusy || state !== 'ready' || !result?.total" @click="exportMatches">
            {{ t(exportBusy ? 'historyFilters.exporting' : 'historyFilters.export') }}
          </button>
          <span v-if="exportNotice" role="status">{{ t(exportNotice) }}</span>
        </div>
        </div>
        <p v-if="!filtersOpen && filterCount" class="applied-filters">
          <span v-if="acrossPools">{{ t('historyFilters.acrossPools') }}</span>
          <span v-if="fromDate || throughDate">{{ fromDate || '…' }} – {{ throughDate || '…' }}</span>
          <span v-if="!timeline && rank">{{ rank === -1 ? t('recordedPulls.unknownRarity') : t('recordedPulls.stars', {count: rank}) }}</span>
          <span v-if="outcome">{{ outcomeLabel(outcome) }}</span>
        </p>
        <p v-if="coverage?.saved && (detailed || filtersOpen || coverage.undated || coverage.unknownRank)" class="detail-note coverage-note">
          <template v-if="!coverage.first || coverage.saved !== selectedPeriod?.totalCount">{{ t('historyFilters.saved', {count:number.format(coverage.saved)}) }}<template v-if="coverage.first"> · </template></template>
          <template v-if="coverage.first">{{ t('historyFilters.coverage', {first:civilDate.format(coverage.first * 1000),last:civilDate.format(coverage.last * 1000)}) }}</template>
          <template v-if="coverage.undated"> · {{ t('historyFilters.undated', {count:number.format(coverage.undated)}) }}</template>
          <template v-if="coverage.unknownRank && coverage.unknownRank !== selectedPeriod?.unknownRankCount"> · {{ t('historyFilters.unknownRank', {count:number.format(coverage.unknownRank)}) }}</template>
        </p>
        <p v-if="detailError" role="status">{{ t('historyFilters.detailsFailed') }}</p>
        <p ref="recordedStatus" class="detail-note" role="status" tabindex="-1">
          <template v-if="!dateBounds">{{ t('historyFilters.invalidDates') }}</template>
          <template v-else-if="state === 'loading' && !range">{{ t('recordedPulls.loading') }}</template>
          <template v-else-if="state === 'error' && !appendFailed">{{ t('recordedPulls.failed') }}</template>
          <template v-else-if="range">{{ t('recordedPulls.range', {start:number.format(range.start),end:number.format(range.end),total:number.format(range.total)}) }}</template>
          <template v-else>{{ t(allQuery.trim() || history.banner || history.reward || history.boxTier || history.dateRange || fromDate || throughDate || rank || outcome ? 'dashboard.noMatches' : 'recordedPulls.empty') }}</template>
        </p>
        <button v-if="state === 'error' && !appendFailed" type="button" class="action-button justify-self-start" @click="retryFromButton">{{ t('guide.retry') }}</button>
        <HistoryPager v-if="showPager && result" :page="result.page" :page-size="pageSize" :total="result.total"
          :busy="state === 'loading'" @page="turnPage" @size="savePageSize"/>
        <p v-if="coverageWarning" role="status" class="detail-note">{{ t(coverageWarning) }}</p>
        <p v-if="copyNotice" class="detail-note copy-notice" role="status">{{ t(copyNotice) }}</p>
        <div v-if="range" ref="historyTable" class="recorded-table" :tabindex="activeLayout === 'list' ? 0 : undefined" role="region"
          :class="`history-${activeLayout}`" :style="grid ? {'--history-portrait-size': `${portraitSize}px`} : undefined"
          :aria-label="t(isMysteryBox ? 'mysteryBox.allPulls' : timeline ? 'historyFilters.timeline' : 'recordedPulls.all')">
          <table role="table">
            <thead role="rowgroup"><tr role="row">
              <th scope="col" role="columnheader">{{ t('recordedPulls.reward') }}</th>
              <th v-if="timeline && !searchAcross" scope="col" role="columnheader">
                {{ t('luck.timing') }}<small v-if="sharedTimingCap" class="detail-note">{{ $t('historyLayout.cap', {count: number.format(sharedTimingCap)}) }}</small>
              </th>
              <th v-else-if="!isOutfit || searchAcross" scope="col" role="columnheader">{{ t(isMysteryBox ? 'mysteryBox.itemRarity' : 'recordedPulls.rarity') }}</th>
              <th v-if="isOutfit || searchAcross" scope="col" role="columnheader">{{ t('outfit.category') }}</th>
              <th v-if="showBannerColumn && !cards" scope="col" role="columnheader">{{ t('recordedPulls.banner') }}</th>
              <th scope="col" role="columnheader" aria-sort="descending">{{ t('recordedPulls.date') }}</th>
              <th v-if="grid || showOutcomeColumn" scope="col" role="columnheader" class="outcome-column">{{ t('historyFilters.outcome') }}</th>
              <th v-if="hasCardContext" scope="col" role="columnheader">{{ $t('historyLayout.context') }}</th>
            </tr></thead>
            <tbody role="rowgroup">
              <tr v-for="({pull, record, reviewable, target, name, timingCount, gridCount, showOutcome, resultBanner, showIdentifiers, hasDetails}, index) in pagedRows" :key="`${pull.poolType}:${pull.bannerId}:${pull.id}:${pull.itemId}:${index}`"
                role="row" tabindex="-1" :class="{'pull-row': hasDetails}" @click="openPullRow($event)">
                <td role="cell" class="pull-reward">
                  <div class="reward-cell">
                    <RewardIcon v-if="!grid && !pull.outfitCategory && pull.poolType !== 9 && pull.poolType !== 10"
                      :item-id="pull.itemId" :item-type="record?.ItemType"/>
                    <div class="reward-text">
                      <div class="reward-actions">
                        <el-tooltip v-if="grid" :trigger="['hover', 'focus']" :trigger-keys="[]" :show-after="160" :hide-after="0"
                          :persistent="false" :enterable="false" popper-class="history-portrait-hint" placement="top">
                          <component :is="hasDetails ? 'button' : 'div'" class="history-portrait"
                            :type="hasDetails ? 'button' : undefined" :tabindex="hasDetails ? undefined : 0"
                            :role="hasDetails ? undefined : 'img'" :aria-haspopup="hasDetails ? 'dialog' : undefined"
                            :data-pull-trigger="hasDetails ? '' : undefined" :aria-label="hasDetails ? pagedDetailLabel(pull, gridCount && !record?.SequenceEstimated ? record : undefined) : name"
                            @click.stop="openPagedDetails($event, pull, record)">
                            <span class="history-portrait-art" aria-hidden="true">
                              <RewardIcon v-if="!pull.outfitCategory && pull.poolType !== 9 && pull.poolType !== 10"
                                :item-id="pull.itemId" :item-type="record?.ItemType"/>
                              <span class="history-portrait-fallback">{{ name }}</span>
                              <PullTiming v-if="gridCount !== undefined" :pool-type="pull.poolType" :count="gridCount"
                                :uncertain="record?.SequenceEstimated" presentation="tile"/>
                            </span>
                            <span v-if="showPortraitNames && !detailed" class="history-portrait-name" aria-hidden="true">{{ name }}</span>
                          </component>
                          <template #content>
                            <strong>{{ name }}</strong>
                            <div v-if="gridCount !== undefined">{{ gridTiming(pull.poolType, gridCount, record?.SequenceEstimated) }}</div>
                            <div v-if="!detailed">{{ pullDate(pull.timestamp) }}</div>
                            <div v-if="!detailed && showBannerColumn">{{ historyBanner(pull) }}</div>
                            <div v-if="!detailed && target">{{ target }}</div>
                          </template>
                        </el-tooltip>
                        <button v-else-if="hasDetails" type="button" class="reward-details" aria-haspopup="dialog" data-pull-trigger
                          :aria-label="pagedDetailLabel(pull, record)" @click.stop="openPagedDetails($event, pull, record)">
                          <span>{{ name }}</span>
                          <span class="pull-chevron" aria-hidden="true"/>
                        </button>
                        <strong v-else>{{ name }}</strong>
                        <span v-if="grid && detailed && showPortraitNames" class="history-portrait-name" aria-hidden="true">{{ name }}</span>
                        <small v-if="grid && detailed && hasBundledRewardArtwork && !showPortraitNames" class="grid-id detail-note">{{ t('recordedPulls.itemId', {id:pull.itemId}) }}</small>
                        <button v-if="detailed && rewardName(pull.name, pull.itemId)" type="button" class="copy-name"
                          :title="t('historyFilters.copyName', {name:pull.name})" :aria-label="t('historyFilters.copyName', {name:pull.name})" @click.stop="copyName(pull.name)">
                          <svg width="15" height="15" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><rect x="7" y="7" width="10" height="11" rx="2"/><path d="M4 13H3a1 1 0 0 1-1-1V3a1 1 0 0 1 1-1h9a1 1 0 0 1 1 1v1"/></svg>
                        </button>
                      </div>
                      <small v-if="target && !cards" class="timeline-target detail-note">{{ target }}</small>
                      <small v-if="!cards && !grid && showIdentifiers" class="detail-note">{{ t('recordedPulls.itemId', {id:pull.itemId}) }}</small>
                    </div>
                  </div>
                </td>
                <td v-if="timeline && !searchAcross" role="cell" class="pull-timing" :class="{'empty-pull-field': timingCount === undefined || (grid && gridCount !== undefined)}">
                  <span v-if="grid && gridCount !== undefined" class="sr-only">{{ gridTiming(pull.poolType, gridCount, record?.SequenceEstimated) }}</span>
                  <div v-else-if="timingCount !== undefined" class="timeline-timing">
                    <PullTiming :pool-type="pull.poolType" :count="timingCount" :uncertain="record?.SequenceEstimated" show-count
                      :presentation="cards ? 'card' : compact && activeLayout === 'list' ? 'inline' : undefined" :shared-cap="Boolean(sharedTimingCap)"/>
                  </div>
                  <span v-else>—</span>
                </td>
                <td v-else-if="!isOutfit || searchAcross" role="cell" class="pull-rarity" :data-rank="pull.rank" :class="{'empty-pull-field': pull.outfitCategory}">
                  {{ pull.outfitCategory ? '—' : pull.rank ? t('recordedPulls.stars', {count:pull.rank}) : t('recordedPulls.unknownRarity') }}
                  <small v-if="pull.poolType === 8 && boxTierNote(pull)" class="detail-note">{{ boxTierNote(pull) }}</small>
                </td>
                <td v-if="isOutfit || searchAcross" role="cell" class="pull-category" :class="{'empty-pull-field': !pull.outfitCategory}">{{ pull.outfitCategory ? t(`outfit.categories.${pull.outfitCategory}`) : '—' }}</td>
                <td v-if="showBannerColumn && !cards" role="cell" class="pull-banner"><span v-if="grid && detailed && pull.bannerName && !periodLabels.has(pull.bannerId)">{{ t('recordedPulls.banner') }} · </span>{{ historyBanner(pull) }}<small v-if="searchAcross" class="detail-note">{{ poolLabel(pull.poolType) }}</small></td>
                <td role="cell" class="pull-date">
                  <span :title="pullDate(pull.timestamp)">{{ (cards || grid || !detailed) && pull.timestamp > 0 && pull.timestamp < 253402300800 ? civilDate.format(pull.timestamp * 1000) : pullDate(pull.timestamp) }}</span>
                  <span v-if="grid && detailed && pull.timestamp > 0 && pull.timestamp < 253402300800" class="grid-time">{{ pullTime.format(pull.timestamp * 1000) }}</span>
                  <small v-if="grid && showIdentifiers && (!detailed || !hasBundledRewardArtwork || showPortraitNames)" class="grid-id detail-note">{{ t('recordedPulls.itemId', {id:pull.itemId}) }}</small>
                </td>
                <td v-if="grid || showOutcomeColumn" role="cell" class="outcome-column">
                  <div class="timeline-outcome">
                    <span v-if="showOutcome && grid" :class="['result-label', 'result-' + (pull.outcome || 'unknown')]" :title="outcomeLabel(pull.outcome, pull.poolType)">
                      <span aria-hidden="true">{{ compactOutcome(pull.outcome) }}</span>
                      <span class="sr-only">{{ outcomeLabel(pull.outcome, pull.poolType) }}</span>
                    </span>
                    <span v-else-if="showOutcome" :class="['result-label', 'result-' + (pull.outcome || 'unknown')]">{{ outcomeLabel(pull.outcome, pull.poolType) }}</span>
                    <span v-if="resultBanner" class="result-banner">{{ $t('historyLayout.namedBanner', {name:resultBanner}) }}</span>
                    <button v-if="reviewable" type="button" class="text-link" aria-haspopup="dialog"
                      :aria-label="t('pullReview.open', {name, date: pullDate(pull.timestamp)})"
                      @click.stop="openPagedReview(pull, record, $event.currentTarget as HTMLElement)">{{ t('pullReview.action') }}</button>
                  </div>
                </td>
                <td v-if="hasCardContext" role="cell" class="card-context">
                  <div v-if="target || (showBannerColumn && !resultBanner)" class="card-context-line">
                    <span v-if="target" class="timeline-target">{{ target }}</span>
                    <span v-if="showBannerColumn && !resultBanner" class="card-banner">
                      <span v-if="pull.bannerName && !periodLabels.has(pull.bannerId)" class="card-caption">{{ t('recordedPulls.banner') }} ·</span>
                      {{ historyBanner(pull) }}<template v-if="searchAcross"> · {{ poolLabel(pull.poolType) }}</template>
                    </span>
                  </div>
                  <div v-if="showIdentifiers" class="card-context-line card-identifiers">
                    <span>{{ t('recordedPulls.itemId', {id:pull.itemId}) }}</span>
                    <span v-if="detailed && pull.timestamp > 0 && pull.timestamp < 253402300800">{{ pullTime.format(pull.timestamp * 1000) }}</span>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <HistoryPager v-if="result && result.total > result.pageSize" bottom :page="result.page" :page-size="pageSize" :total="result.total"
          :busy="state === 'loading'" :can-load-more="canLoadMore" :append-failed="appendFailed"
          @page="turnPage" @size="savePageSize" @load-more="loadMore"/>
      </div>
      <MysteryBoxStats v-if="isMysteryBox && users.userId && poolStore.poolInfo" :key="users.userId" :user-id="users.userId" :info="poolStore.poolInfo" @select="setRewardFilter"/>
    </template>
    <CharacterDetails :record="selection?.record ?? null" :review="selection?.review" :review-entry="reviewEntry"
      :target-state="targetLoadState" :refresh-targets="refreshBannerTargetResults" :retry-targets="loadTargets"
      @review-types="detailTypes = $event" @details="selectRecord($event)" @close="selection = null; detailTypes = []" @closed="restoreTrigger"/>
  </div>
</template>

<style scoped src="./poolOverview.css"></style>
<style scoped>
.timeline-outcome { display:flex; align-items:baseline; flex-wrap:wrap; gap:.2rem .6rem }
.timeline-outcome button { white-space:nowrap }
.timeline-target { display:block; overflow-wrap:anywhere }
.period-actions .text-link { padding:5px 8px; font-size:.9rem }
.copy-name { flex:none; padding:5px; color:var(--ui-muted); border-radius:5px }
.copy-name:hover,.copy-name:focus-visible { color:var(--ui-action); background:var(--ui-selected) }
.copy-notice { position:sticky; top:4px; justify-self:start; padding:6px 10px; background:var(--ui-raised); color:var(--ui-text); border-radius:6px; z-index:1 }
.loading-bars { display:grid; width:100%; gap:12px; margin-bottom:14px }
.loading-bars i { height:1rem; border-radius:5px; background:var(--ui-raised) }
.loading-bars i:first-child { width:32%; height:1.5rem }
.loading-bars i:last-child { width:70% }
.mystery-streak { grid-template-columns:minmax(0,18rem) }
.history-heading, .history-view { display:flex; align-items:center; flex-wrap:wrap; gap:8px }
.history-view { font-size:1rem }
.history-heading .history-view { margin-inline-start:auto }
.history-view button { white-space:normal; max-width:100% }
.history-view button[aria-pressed=true], .history-view button[aria-selected=true] { background:var(--ui-selected); border-color:var(--ui-action); box-shadow:inset 0 -3px var(--ui-action) }
.history-view button[aria-disabled=true] { opacity:.5; cursor:not-allowed }
.history-filters { display:flex; align-items:end; flex-wrap:wrap; gap:8px 12px }
.history-filters label { display:grid; gap:4px; min-width:0 }
.history-filters .scope-toggle { display:flex; align-items:center; align-self:center; gap:6px }
.history-filters input[type=date], .history-filters select { min-height:44px; max-width:100%; padding:5px 8px; border:1px solid var(--ui-control-border); border-radius:6px; background:var(--ui-input); color:var(--ui-text) }
.recorded-history { display:grid; grid-template-columns:minmax(0,1fr); gap:10px; min-width:0 }
.recorded-table table { width:100%; color:var(--ui-text) }
.recorded-table :is(th,td) { overflow-wrap:anywhere }
.recorded-table.history-list { overflow-x:auto; background:var(--ui-surface); border:1px solid var(--ui-border); border-radius:8px }
.history-list table { min-width:28rem; border-collapse:collapse }
.history-list th, .history-list td { padding:10px 12px; text-align:start }
.history-list th { background:var(--ui-raised) }
.history-list tr + tr td, .history-list tbody { border-top:1px solid var(--ui-border) }
.recorded-table small { display:block }
.recorded-history :focus-visible { outline:2px solid var(--ui-focus); outline-offset:2px }
.box-tier-filter[aria-pressed=true] { background:var(--ui-selected); border-color:var(--ui-action); box-shadow:inset 0 -3px var(--ui-action) }
</style>
