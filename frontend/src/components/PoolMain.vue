<script setup lang="ts">
import {ref,computed,nextTick,watch} from 'vue';
import RecordSearch from './RecordSearch.vue';
import {matchesRecord,useRecordedPulls} from '../utils/recordSearch';
import {GetMysteryBoxPulls,GetMysteryBoxPullsInRange,GetRecordedPulls} from '../../wailsjs/go/handler/App';
import {useI18n} from 'vue-i18n';
import {handler} from '../../wailsjs/go/models';
import CharacterDetails from './CharacterDetails.vue';
import {usePoolStore} from "../store/poolStore.ts";
import PoolStatistic from "./PoolStatistic.vue";
import PoolRecord from "./PoolRecord.vue";
import SelectorStats from "./SelectorStats.vue";
import OutfitStats from "./OutfitStats.vue";
import MysteryBoxStats from './MysteryBoxStats.vue';
import MysteryBoxDolls from './MysteryBoxDolls.vue';
import PoolHeadline from './PoolHeadline.vue';
import {useUserStore} from '../store/userStore';
import {mysteryBoxRangeLabel, type MysteryBoxRange} from '../utils/mysteryBoxRange';

const poolStore = usePoolStore()
const users = useUserStore()
const emit = defineEmits<{ 'show-all-pools': [] }>()
const selection = ref<{record: handler.DisplayRecord; review: boolean} | null>(null)
let detailTrigger: HTMLElement | undefined
function selectRecord(record: handler.DisplayRecord, review = false, trigger?: HTMLElement) {
  if (trigger) detailTrigger = trigger
  selection.value = {record, review}
}
function restoreTrigger() {
  if (selection.value) return
  if (detailTrigger?.isConnected) detailTrigger.focus({preventScroll: true})
  detailTrigger = undefined
}
const query = ref('')
const matchingRecords = computed(() => (poolStore.poolInfo?.recordList || []).filter(record => matchesRecord(query.value,record.Name,record.SearchNames)))
const {t,locale} = useI18n()
type HistoryView = 'dolls' | 'fiveStar' | 'all'
type RewardFilter = {itemId: number; name: string}
const isMysteryBox = computed(() => poolStore.poolType === 8)
const history = ref<{view: HistoryView; reward?: RewardFilter; dateRange?: MysteryBoxRange; boxTier?: 5}>({view: isMysteryBox.value ? 'dolls' : 'fiveStar'})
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
function pagedDetail(pull: handler.RecordedPull) {
  const record = findRecord(pull.id, pull.itemId)
  if (record?.BannerID === pull.bannerId) return record
}
function openDetails(record: handler.DisplayRecord, trigger: HTMLElement) {
  selectRecord(record, false, trigger)
}
function openReview(record: handler.DisplayRecord, trigger: HTMLElement) {
  selectRecord(record, true, trigger)
}
function pagedDetailLabel(record: handler.DisplayRecord) {
  return t('pullControl.details', {
    name: record.Name,
    date: pullDate(record.Timestamp),
    count: number.value.format(record.Count),
  })
}
const isSelector = computed(() => [6,7,-6,-7].includes(poolStore.poolType ?? 0))
const itemFilter = computed(() => history.value.reward?.itemId ?? 0)
const tierFilter = computed(() => history.value.boxTier ?? 0)
const historyDateRange = computed(() => history.value.dateRange)
const scope = computed(() => {
  if (!(isMysteryBox.value ? boxAllVisited.value : showAll.value) || !users.userId || poolStore.poolType === undefined) return
  return {userId: users.userId, poolType: poolStore.poolType, locale: locale.value, itemId: itemFilter.value, boxTier: tierFilter.value, dateRange: historyDateRange.value}
})
const {query:allQuery,page,result,state,retry} = useRecordedPulls(scope, (userId, poolType, search, requestedPage) => {
  // useRecordedPulls cancels scheduled requests when this scope changes.
  const current = scope.value
  if (poolType === 8 && current) {
    if (current.dateRange) {
      const {startInclusive, endExclusive} = current.dateRange
      return GetMysteryBoxPullsInRange(userId, current.itemId, current.boxTier, startInclusive, endExclusive, search, requestedPage)
    }
    return GetMysteryBoxPulls(userId, false, current.itemId, current.boxTier, search, requestedPage)
  }
  return GetRecordedPulls(userId, poolType, search, requestedPage)
})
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
    query.value = ''
    allQuery.value = ''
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
watch(() => poolStore.poolInfo?.totalCount, (count, previous) => {
  if (scope.value && count !== undefined && count !== previous) retry()
})
watch([() => users.userId, () => poolStore.poolType], () => {
  detailTrigger = undefined
  boxAllVisited.value = false
  selection.value = null
  history.value = {view: isMysteryBox.value ? 'dolls' : 'fiveStar'}
  query.value = ''
  allQuery.value = ''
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
const selectorWinRate = (wins: number, attempts: number) => attempts
  ? `${(100*wins/attempts).toFixed(1)}% (${wins}/${attempts})` : t('selector.noAttempts')
const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const number = computed(() => new Intl.NumberFormat(formatLocale.value))
const civilDate = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium'}))
const historyDateLabel = computed(() => historyDateRange.value && mysteryBoxRangeLabel(historyDateRange.value, civilDate.value))
const date = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle:'medium', timeStyle:'medium'}))
function pullDate(timestamp: number) {
  return timestamp > 0 && timestamp < 253402300800
    ? date.value.format(timestamp * 1000) : t('selector.unknownDate')
}
const percent = computed(() => new Intl.NumberFormat(formatLocale.value, {style: 'percent', maximumFractionDigits: 2}))
const hasHeadlinePity = computed(() => Boolean(poolStore.poolInfo?.totalCount) && [1, 2, 3, 4, 5].includes(poolStore.poolType ?? 0))
function rankShare(count: number, rate: number) {
  return t('poolHeadline.share', {
    count: number.value.format(count),
    total: number.value.format(poolStore.poolInfo?.totalCount ?? 0),
    rate: percent.value.format(rate),
  })
}
const range = computed(() => {
  const current = result.value
  if (!current?.records?.length) return
  const offset = (current.page - 1) * current.pageSize
  return {start:offset+1,end:offset+current.records.length,total:current.total}
})
const showPager = ref(false)
watch([scope, allQuery], () => { showPager.value = false }, {flush:'sync'})
watch(result, current => {
  if (current) showPager.value = current.total > current.pageSize
})
const pagedRows = computed(() => (result.value?.records ?? []).map(pull => ({pull, record: pagedDetail(pull)})))
const canGoBack = computed(() => Boolean(range.value && (result.value?.page ?? 1) > 1))
const canGoForward = computed(() => Boolean(range.value && range.value.end < range.value.total))
function turnPage(step: -1 | 1, event: MouseEvent) {
  if (!(step < 0 ? canGoBack.value : canGoForward.value) || !result.value) return
  page.value = result.value.page + step
  if (event.detail > 0) recordedStatus.value?.scrollIntoView({block:'nearest'})
}

</script>

<template>
  <div class="flex flex-col gap-6">
    <section v-if="!users.userId" class="welcome-panel">
      <p class="eyebrow">Elmo Tracker · Girls’ Frontline 2: Exilium</p>
      <h1>{{ $t('guide.welcome') }}</h1>
      <p>{{ $t('guide.welcomeBody') }}</p>
      <ol><li>{{ $t('guide.welcome1') }}</li><li>{{ $t('guide.welcome2') }}</li><li>{{ $t('guide.welcome3') }}</li></ol>
    </section>
    <header v-else-if="poolStore.poolType !== undefined" class="page-heading">
      <p class="eyebrow">{{ $t('dashboard.overview') }}</p>
      <h1>{{ $te(`gacha.type.${poolStore.poolType}`) ? $t(`gacha.type.${poolStore.poolType}`) : $t('gacha.unknownType', {id: poolStore.poolType}) }}</h1>
      <p class="text-sm text-slate-400">{{ isMysteryBox && poolStore.poolInfo ? t('mysteryBox.savedPulls', {total: number.format(poolStore.poolInfo.totalCount)}) : t('dashboard.allHistory') }}</p>
    </header>
    <PoolHeadline v-if="users.userId && poolStore.poolType !== undefined" :pool-type="poolStore.poolType" :info="poolStore.poolInfo" :outfit="poolStore.outfitInfo"/>
    <p v-if="poolStore.loadError && (poolStore.poolInfo || poolStore.outfitInfo)" class="help-panel" role="status">
      {{ $t('guide.loadFailed') }}
      <button type="button" class="text-link ml-2" @click="poolStore.updatePoolInfo()">{{ $t('guide.retry') }}</button>
    </p>
    <OutfitStats v-if="poolStore.outfitInfo" :info="poolStore.outfitInfo"/>
    <template v-else-if="poolStore.poolInfo">
      <p v-if="!poolStore.poolInfo.totalCount" class="help-panel">{{ $t('guide.noRecords') }}</p>
      <template v-if="isSelector">
        <div class="stats-grid">
          <PoolStatistic :title="t('gacha.statistic.totalCount')" :value="poolStore.poolInfo.totalCount" :warning="unknownRarities"/>
          <PoolStatistic class="text-yellow-300" :title="t('gacha.statistic.rank5Data')" :value="poolStore.poolInfo.rank5Count" :note="rankShare(poolStore.poolInfo.rank5Count, poolStore.poolInfo.rank5Rate)"/>
          <PoolStatistic class="text-green-300" :title="t('selector.average')" :note="poolStore.poolInfo.rank5Count ? poolStore.poolInfo.rank5Avg.toFixed(1) : '—'" :warning="averageWarning"/>
          <PoolStatistic class="text-cyan-300" :title="t('selector.spent')" :note="poolStore.poolInfo.rank5Count ? poolStore.poolInfo.rank5Spent.toFixed(1) : '—'" :warning="averageWarning"/>
        </div>
        <details class="help-panel">
          <summary>{{ t('dashboard.details') }}</summary>
          <div class="stats-grid mt-4">
            <PoolStatistic class="text-purple-400" :title="t('gacha.statistic.rank4Data')" :value="poolStore.poolInfo.rank4Count" :note="rankShare(poolStore.poolInfo.rank4Count, poolStore.poolInfo.rank4Rate)"/>
            <PoolStatistic class="text-blue-300" :title="t('gacha.statistic.rank3Data')" :value="poolStore.poolInfo.rank3Count" :note="rankShare(poolStore.poolInfo.rank3Count, poolStore.poolInfo.rank3Rate)"/>
            <PoolStatistic :title="t('selector.expired')" :value="poolStore.poolInfo.expiredPity" :warning="poolStore.poolInfo.bannerPeriods?.some(banner => banner.status === 'expired' && banner.pityEstimated) ? t('uncertainty.pity') : undefined"/>
            <PoolStatistic :title="t('selector.winRate')" :note="selectorWinRate(poolStore.poolInfo.targetWins, poolStore.poolInfo.targetAttempts)"/>
            <PoolStatistic v-if="poolStore.poolInfo.unknownOutcomes" :title="t('selector.unknownOutcomes')" :value="poolStore.poolInfo.unknownOutcomes"/>
          </div>
          <p class="mt-4 text-sm text-slate-300">{{ t('selector.explanation') }}</p>
          <p class="mt-2 text-sm text-slate-400">{{ t('selector.historyNote') }}</p>
        </details>
      </template>

      <div v-else-if="!isMysteryBox" class="stats-grid">
        <PoolStatistic class="text-gray-50" :title="t('gacha.statistic.totalCount')" :value="poolStore.poolInfo.totalCount" :warning="unknownRarities"/>
        <PoolStatistic v-if="!hasHeadlinePity" class="text-orange-400" :title="t('gacha.statistic.pityCount')" :value="poolStore.poolInfo.storedCount" :warning="poolStore.poolInfo.pityEstimated ? t('uncertainty.pity') : undefined"/>
        <PoolStatistic class="text-yellow-300" :title="$t('gacha.statistic.rank5Data')" :value="poolStore.poolInfo.rank5Count" :note="rankShare(poolStore.poolInfo.rank5Count, poolStore.poolInfo.rank5Rate)"/>
        <PoolStatistic class="text-purple-500" :title="$t('gacha.statistic.rank4Data')" :value="poolStore.poolInfo.rank4Count" :note="rankShare(poolStore.poolInfo.rank4Count, poolStore.poolInfo.rank4Rate)"/>
        <PoolStatistic class="text-blue-500" :title="$t('gacha.statistic.rank3Data')" :value="poolStore.poolInfo.rank3Count" :note="rankShare(poolStore.poolInfo.rank3Count, poolStore.poolInfo.rank3Rate)"/>
        <PoolStatistic class="text-green-400" :title="$t('gacha.statistic.rank5Avg')" :value="poolStore.poolInfo.rank5Avg" :warning="averageWarning"/>
        <PoolStatistic v-if="[3,4].includes(poolStore.poolType ?? 0)" class="text-pink-400" :title="$t('gacha.statistic.upRank5Avg')" :value="poolStore.poolInfo.rank5UpAvg" :warning="averageWarning"/>
        <PoolStatistic v-if="[3, 4, 6, 7, -6, -7].includes(poolStore.poolType ?? 0)" class="text-red-500" :title="$t('gacha.statistic.nonUpRate')" :note="Math.round(poolStore.poolInfo.missingRate*1000) /10+'%'"/>
      </div>

      <div v-if="isMysteryBox && streak" class="stats-grid mystery-streak">
        <PoolStatistic class="text-yellow-300" :title="t('mysteryBox.pullsSinceDoll', {name: streak.name})" :value="streak.pulls"
          :note="t('mysteryBox.lastPulled', {date: streak.lastPulled > 0 && streak.lastPulled < 253402300800 ? civilDate.format(streak.lastPulled * 1000) : t('selector.unknownDate')})"/>
      </div>

      <div v-if="isMysteryBox" class="section-heading history-heading">
        <h2>{{ t('gacha.records.title') }}</h2>
        <div class="history-view" role="tablist" :aria-label="t('recordedPulls.view')" @keydown="moveBoxTab">
          <button v-for="view in views" :id="`box-tab-${view}`" :key="view" type="button" role="tab"
            class="action-button" :aria-selected="history.view === view" :tabindex="history.view === view ? 0 : -1"
            :aria-controls="`box-panel-${view}`" @click="changeView(view)">
            {{ view === 'dolls' ? dollTab : t('mysteryBox.allPulls') }}
          </button>
        </div>
      </div>
      <div v-else class="section-heading history-heading">
        <h2>{{ t(isSelector ? 'dashboard.bannerHistory' : 'gacha.records.title') }}</h2>
        <el-tooltip v-if="!isSelector && !showAll" effect="dark" popper-class="records-help" :content="t('gacha.records.tip')" placement="top">
          <button type="button" class="record-help-button" :aria-label="t('gacha.records.tip')">?</button>
          <template #content><div class="record-help-content">{{ t('gacha.records.tip') }}</div></template>
        </el-tooltip>
        <div class="history-view" role="group" :aria-label="t('recordedPulls.view')">
          <button v-for="view in views" :key="view" type="button" class="action-button" :aria-pressed="history.view === view" @click="changeView(view)">
            {{ t(`recordedPulls.${view}`) }}
          </button>
        </div>
      </div>

      <div v-if="isMysteryBox" v-show="!showAll" id="box-panel-dolls" role="tabpanel" aria-labelledby="box-tab-dolls" class="recorded-history">
        <p v-if="!dolls.length" class="detail-note" tabindex="0">{{ t('mysteryBox.noDolls') }}</p>
        <MysteryBoxDolls v-for="doll in dolls" :key="`${users.userId}:${doll.itemId}`" :doll="doll"
          :total="poolStore.poolInfo.totalCount" :show-rate="dolls.length === 1" :verified-name="fiveStarDoll?.itemId === doll.itemId ? fiveStarDoll?.name : undefined" :find-record="findRecord" @select="openDetails"/>
      </div>
      <div v-if="isMysteryBox || showAll" v-show="showAll" class="recorded-history"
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
        <RecordSearch v-model="allQuery" all-pulls/>
        <p ref="recordedStatus" class="detail-note" role="status" tabindex="-1">
          <template v-if="state === 'loading'">{{ t('recordedPulls.loading') }}</template>
          <template v-else-if="state === 'error'">{{ t('recordedPulls.failed') }}</template>
          <template v-else-if="range">{{ t('recordedPulls.range', {start:number.format(range.start),end:number.format(range.end),total:number.format(range.total)}) }}</template>
          <template v-else>{{ t(allQuery.trim() || history.reward || history.boxTier || history.dateRange ? 'dashboard.noMatches' : 'recordedPulls.empty') }}</template>
        </p>
        <button v-if="state === 'error'" type="button" class="action-button justify-self-start" @click="retryFromButton">{{ t('guide.retry') }}</button>
        <div v-if="showPager" class="history-view" role="group" :aria-label="t('recordedPulls.pagination')">
          <button type="button" class="action-button" :aria-disabled="!canGoBack" @click="turnPage(-1, $event)">{{ t('recordedPulls.previous') }}</button>
          <button type="button" class="action-button" :aria-disabled="!canGoForward" @click="turnPage(1, $event)">{{ t('recordedPulls.next') }}</button>
        </div>
        <div v-if="range" class="recorded-table" tabindex="0" role="region" :aria-label="t(isMysteryBox ? 'mysteryBox.allPulls' : 'recordedPulls.all')">
          <table>
            <thead><tr>
              <th scope="col">{{ t('recordedPulls.reward') }}</th>
              <th scope="col">{{ t(isMysteryBox ? 'mysteryBox.itemRarity' : 'recordedPulls.rarity') }}</th>
              <th scope="col">{{ t('recordedPulls.banner') }}</th>
              <th scope="col" aria-sort="descending">{{ t('recordedPulls.date') }}</th>
              <th scope="col">{{ t('recordedPulls.details') }}</th>
            </tr></thead>
            <tbody>
              <tr v-for="({pull, record}, index) in pagedRows" :key="`${pull.id}:${index}`">
                <td>
                  <strong>{{ rewardName(pull.name, pull.itemId) || t('recordedPulls.unknownReward') }}</strong>
                  <small class="detail-note">{{ t('recordedPulls.itemId', {id:pull.itemId}) }}</small>
                </td>
                <td>
                  {{ [2,3,4,5].includes(pull.rank) ? t('recordedPulls.stars', {count:pull.rank}) : t('recordedPulls.unknownRarity') }}
                  <small v-if="isMysteryBox && boxTierNote(pull)" class="detail-note">{{ boxTierNote(pull) }}</small>
                </td>
                <td>{{ pull.bannerName || t('selector.banner', {id:pull.bannerId}) }}</td>
                <td>{{ pullDate(pull.timestamp) }}</td>
                <td>
                  <button v-if="record" type="button" class="text-link" aria-haspopup="dialog"
                    :aria-label="pagedDetailLabel(record)" @click="openDetails(record, $event.currentTarget as HTMLElement)">{{ t('recordedPulls.viewDetails') }}</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <SelectorStats v-if="isSelector" :key="users.userId+':'+poolStore.poolType" :info="poolStore.poolInfo" :show-all="showAll" @select="openDetails" @review="openReview"/>
      <template v-else-if="!isMysteryBox && !showAll">
        <p class="text-sm text-slate-400">{{ t('character.recordsHint') }}</p>
        <RecordSearch v-model="query" :count="matchingRecords.length"/>
        <p v-if="query && !matchingRecords.length" class="empty-state">{{ t('dashboard.noMatches') }}</p>
        <el-scrollbar>
          <div class="record-grid">
            <PoolRecord v-for="record in matchingRecords" :key="record.ID" :record="record" @select="openDetails" @review="openReview"/>
          </div>
        </el-scrollbar>
      </template>
      <MysteryBoxStats v-if="isMysteryBox && users.userId" :key="users.userId" :user-id="users.userId" :info="poolStore.poolInfo" @select="setRewardFilter"/>
    </template>
    <section v-else-if="users.userId && poolStore.hiddenPoolCount && !poolStore.poolTypes.length" class="empty-state pool-empty-state">
      <h1>{{ $t('dashboard.noVisiblePools') }}</h1>
      <p>{{ $t('dashboard.hiddenPools', {count: poolStore.hiddenPoolCount}) }}</p>
      <button type="button" class="action-button" @click="emit('show-all-pools')">{{ $t('dashboard.showAllPools') }}</button>
    </section>
    <div v-else-if="users.userId" class="empty-state">
      <p role="status">{{ $t(poolStore.loading ? 'guide.loading' : poolStore.loadError ? 'guide.loadFailed' : 'guide.noRecords') }}</p>
      <button v-if="poolStore.loadError && !poolStore.loading" type="button" class="text-link mt-2" @click="poolStore.updatePoolInfo()">{{ $t('guide.retry') }}</button>
    </div>
    <CharacterDetails :record="selection?.record ?? null" :review="selection?.review" @details="selectRecord($event)" @close="selection = null" @closed="restoreTrigger"/>
  </div>
</template>

<style scoped>
.mystery-streak { grid-template-columns:minmax(0,18rem) }
.history-heading, .history-view { display:flex; align-items:center; flex-wrap:wrap; gap:8px }
.history-view { font-size:1rem }
.history-heading .history-view { margin-inline-start:auto }
.history-view button { white-space:normal; max-width:100% }
.history-view button[aria-pressed=true], .history-view button[aria-selected=true] { background:var(--ui-selected); border-color:var(--ui-action); box-shadow:inset 0 -3px var(--ui-action) }
.history-view button[aria-disabled=true] { opacity:.5; cursor:not-allowed }
.recorded-history { display:grid; grid-template-columns:minmax(0,1fr); min-width:0; gap:12px }
.recorded-table { overflow-x:auto; border:1px solid var(--ui-border); border-radius:8px; background:var(--ui-surface) }
.recorded-table:focus-visible, .recorded-history [tabindex="-1"]:focus-visible { outline:2px solid var(--ui-focus); outline-offset:2px }
.recorded-table table { border-collapse:collapse; width:100%; min-width:28rem; color:var(--ui-text) }
.recorded-table th, .recorded-table td { padding:10px 12px; text-align:start; vertical-align:top; overflow-wrap:anywhere }
.recorded-table th { background:var(--ui-raised) }
.recorded-table tr+tr td, .recorded-table tbody { border-top:1px solid var(--ui-border) }
.recorded-table small { display:block }
.box-tier-filter[aria-pressed=true] { background:var(--ui-selected); border-color:var(--ui-action); box-shadow:inset 0 -3px var(--ui-action) }
</style>
