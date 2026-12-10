<script setup lang="ts">
import {ref,computed,watch} from 'vue';
import RecordSearch from './RecordSearch.vue';
import {matchesRecord,useRecordedPulls} from '../utils/recordSearch';
import {GetRecordedPulls} from '../../wailsjs/go/handler/App';
import {useI18n} from 'vue-i18n';
import {handler} from '../../wailsjs/go/models';
import CharacterDetails from './CharacterDetails.vue';
import {usePoolStore} from "../store/poolStore.ts";
import PoolStatistic from "./PoolStatistic.vue";
import PoolRecord from "./PoolRecord.vue";
import SelectorStats from "./SelectorStats.vue";
import OutfitStats from "./OutfitStats.vue";
import {useUserStore} from '../store/userStore';
import {useImportStore} from '../store/importStore';

const poolStore = usePoolStore()
const users = useUserStore()
const flow = useImportStore()
const emit = defineEmits<{ 'show-all-pools': [] }>()
const selection = ref<{record: handler.DisplayRecord; review: boolean} | null>(null)
const selectRecord = (record: handler.DisplayRecord, review = false) => {
  selection.value = {record, review}
}
watch(() => users.userId, () => { selection.value = null })
const query = ref('')
const matchingRecords = computed(() => (poolStore.poolInfo?.recordList || []).filter(record => matchesRecord(query.value,record.Name,record.SearchNames)))
const {t,locale} = useI18n()
const showAll = ref(false)
const isSelector = computed(() => [6,7,-6,-7].includes(poolStore.poolType ?? 0))
const scope = computed(() => {
  if (!showAll.value || !users.userId || poolStore.poolType === undefined) return
  return {userId: users.userId, poolType: poolStore.poolType, locale: locale.value}
})
const {query:allQuery,page,result,state,retry} = useRecordedPulls(scope, GetRecordedPulls)
const recordedStatus = ref<HTMLElement|null>(null)
function retryFromButton() {
  recordedStatus.value?.focus()
  retry()
}
watch(() => poolStore.poolInfo?.totalCount, (count, previous) => {
  if (showAll.value && count !== undefined && previous !== undefined) retry()
})
watch([() => users.userId, () => poolStore.poolType], () => {
  showAll.value = false
  query.value = ''
  allQuery.value = ''
}, {flush:'sync'})
const unknownRarities = computed(() => {
  const count = poolStore.poolInfo?.unknownRankCount
  return count ? t('uncertainty.count', {count}) : undefined
})
const averageWarning = computed(() => unknownRarities.value ? t('uncertainty.average') : undefined)
const rewardName = (name: string, id: number) => name === `Unknown #${id}` ? '' : name
const selectorWinRate = (wins: number, attempts: number) => attempts
  ? `${(100*wins/attempts).toFixed(1)}% (${wins}/${attempts})` : t('selector.noAttempts')
const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const number = computed(() => new Intl.NumberFormat(formatLocale.value))
const date = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle:'medium', timeStyle:'medium'}))
const range = computed(() => {
  const current = result.value
  if (!current?.records?.length) return
  const offset = (current.page - 1) * current.pageSize
  return {start:offset+1,end:offset+current.records.length,total:current.total}
})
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
      <el-button type="primary" @click="flow.visible = true">{{ $t('guide.firstImport') }}</el-button>
    </section>
    <header v-else-if="poolStore.poolType !== undefined" class="page-heading">
      <p class="eyebrow">{{ $t('dashboard.overview') }}</p>
      <h1>{{ $te(`gacha.type.${poolStore.poolType}`) ? $t(`gacha.type.${poolStore.poolType}`) : $t('gacha.unknownType', {id: poolStore.poolType}) }}</h1>
      <p class="text-sm text-slate-400">{{ $t('dashboard.allHistory') }}</p>
    </header>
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
          <PoolStatistic class="text-yellow-300" :title="t('gacha.statistic.rank5Data')" :value="poolStore.poolInfo.rank5Count" :note="(poolStore.poolInfo.rank5Rate*100).toFixed(2)+'%'"/>
          <PoolStatistic class="text-green-300" :title="t('selector.average')" :note="poolStore.poolInfo.rank5Count ? poolStore.poolInfo.rank5Avg.toFixed(1) : '—'" :warning="averageWarning"/>
          <PoolStatistic class="text-cyan-300" :title="t('selector.spent')" :note="poolStore.poolInfo.rank5Count ? poolStore.poolInfo.rank5Spent.toFixed(1) : '—'" :warning="averageWarning"/>
        </div>
        <details class="help-panel">
          <summary>{{ t('dashboard.details') }}</summary>
          <div class="stats-grid mt-4">
            <PoolStatistic class="text-purple-400" :title="t('gacha.statistic.rank4Data')" :value="poolStore.poolInfo.rank4Count" :note="(poolStore.poolInfo.rank4Rate*100).toFixed(2)+'%'"/>
            <PoolStatistic class="text-blue-300" :title="t('gacha.statistic.rank3Data')" :value="poolStore.poolInfo.rank3Count" :note="(poolStore.poolInfo.rank3Rate*100).toFixed(2)+'%'"/>
            <PoolStatistic :title="t('selector.expired')" :value="poolStore.poolInfo.expiredPity" :warning="poolStore.poolInfo.bannerPeriods?.some(banner => banner.status === 'expired' && banner.pityEstimated) ? t('uncertainty.pity') : undefined"/>
            <PoolStatistic :title="t('selector.winRate')" :note="selectorWinRate(poolStore.poolInfo.targetWins, poolStore.poolInfo.targetAttempts)"/>
            <PoolStatistic v-if="poolStore.poolInfo.unknownOutcomes" :title="t('selector.unknownOutcomes')" :value="poolStore.poolInfo.unknownOutcomes"/>
          </div>
          <p class="mt-4 text-sm text-slate-300">{{ t('selector.explanation') }}</p>
          <p class="mt-2 text-sm text-slate-400">{{ t('selector.historyNote') }}</p>
        </details>
      </template>

      <div v-else class="stats-grid">
        <PoolStatistic class="text-gray-50" :title="t('gacha.statistic.totalCount')" :value="poolStore.poolInfo.totalCount" :warning="unknownRarities"/>
        <PoolStatistic class="text-orange-400" :title="t('gacha.statistic.pityCount')" :value="poolStore.poolInfo.storedCount" :warning="poolStore.poolInfo.pityEstimated ? t('uncertainty.pity') : undefined"/>
        <PoolStatistic class="text-yellow-300" :title="$t('gacha.statistic.rank5Data')" :value="poolStore.poolInfo.rank5Count" :note="(poolStore.poolInfo.rank5Rate*100).toFixed(2)+'%'"/>
        <PoolStatistic class="text-purple-500" :title="$t('gacha.statistic.rank4Data')" :value="poolStore.poolInfo.rank4Count" :note="(poolStore.poolInfo.rank4Rate*100).toFixed(2)+'%'"/>
        <PoolStatistic class="text-blue-500" :title="$t('gacha.statistic.rank3Data')" :value="poolStore.poolInfo.rank3Count" :note="(poolStore.poolInfo.rank3Rate*100).toFixed(2)+'%'"/>
        <PoolStatistic class="text-green-400" :title="$t('gacha.statistic.rank5Avg')" :value="poolStore.poolInfo.rank5Avg" :warning="averageWarning"/>
        <PoolStatistic v-if="[3,4].includes(poolStore.poolType ?? 0)" class="text-pink-400" :title="$t('gacha.statistic.upRank5Avg')" :value="poolStore.poolInfo.rank5UpAvg" :warning="averageWarning"/>
        <PoolStatistic v-if="[3, 4, 6, 7, -6, -7].includes(poolStore.poolType ?? 0)" class="text-red-500" :title="$t('gacha.statistic.nonUpRate')" :note="Math.round(poolStore.poolInfo.missingRate*1000) /10+'%'"/>
      </div>

      <div class="section-heading history-heading">
        <h2>{{ t(isSelector ? 'dashboard.bannerHistory' : 'gacha.records.title') }}</h2>
        <el-tooltip v-if="!isSelector && !showAll" effect="dark" popper-class="records-help" :content="t('gacha.records.tip')" placement="top">
          <button type="button" class="record-help-button" :aria-label="t('gacha.records.tip')">?</button>
          <template #content><div class="record-help-content">{{ t('gacha.records.tip') }}</div></template>
        </el-tooltip>
        <div class="history-view" role="group" :aria-label="t('recordedPulls.view')">
          <button type="button" class="action-button" :aria-pressed="!showAll" @click="showAll=false">{{ t('recordedPulls.fiveStar') }}</button>
          <button type="button" class="action-button" :aria-pressed="showAll" @click="showAll=true">{{ t('recordedPulls.all') }}</button>
        </div>
      </div>

      <div v-if="showAll" class="recorded-history">
        <RecordSearch v-model="allQuery" all-pulls/>
        <p ref="recordedStatus" class="detail-note" role="status" tabindex="-1">
          <template v-if="state === 'loading'">{{ t('recordedPulls.loading') }}</template>
          <template v-else-if="state === 'error'">{{ t('recordedPulls.failed') }}</template>
          <template v-else-if="range">{{ t('recordedPulls.range', {start:number.format(range.start),end:number.format(range.end),total:number.format(range.total)}) }}</template>
          <template v-else>{{ t(allQuery.trim() ? 'dashboard.noMatches' : 'recordedPulls.empty') }}</template>
        </p>
        <button v-if="state === 'error'" type="button" class="action-button justify-self-start" @click="retryFromButton">{{ t('guide.retry') }}</button>
        <div class="history-view" role="group" :aria-label="t('recordedPulls.pagination')">
          <button type="button" class="action-button" :aria-disabled="!canGoBack" @click="turnPage(-1, $event)">{{ t('recordedPulls.previous') }}</button>
          <button type="button" class="action-button" :aria-disabled="!canGoForward" @click="turnPage(1, $event)">{{ t('recordedPulls.next') }}</button>
        </div>
        <div v-if="range" class="recorded-table" tabindex="0" role="region" :aria-label="t('recordedPulls.all')">
          <table>
            <thead><tr>
              <th scope="col">{{ t('recordedPulls.reward') }}</th>
              <th scope="col">{{ t('recordedPulls.rarity') }}</th>
              <th scope="col">{{ t('recordedPulls.banner') }}</th>
              <th scope="col" aria-sort="descending">{{ t('recordedPulls.date') }}</th>
            </tr></thead>
            <tbody>
              <tr v-for="(pull, index) in result?.records" :key="`${pull.id}:${index}`">
                <td>
                  <strong>{{ rewardName(pull.name, pull.itemId) || t('recordedPulls.unknownReward') }}</strong>
                  <small class="detail-note">{{ t('recordedPulls.itemId', {id:pull.itemId}) }}</small>
                </td>
                <td>{{ [3,4,5].includes(pull.rank) ? t('recordedPulls.stars', {count:pull.rank}) : t('recordedPulls.unknownRarity') }}</td>
                <td>{{ pull.bannerName || t('selector.banner', {id:pull.bannerId}) }}</td>
                <td>{{ pull.timestamp ? date.format(pull.timestamp * 1000) : t('selector.unknownDate') }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <SelectorStats v-if="isSelector" :key="users.userId+':'+poolStore.poolType" :info="poolStore.poolInfo" :show-all="showAll" @select="selectRecord($event)" @review="selectRecord($event, true)"/>
      <template v-else-if="!showAll">
        <p class="text-sm text-slate-400">{{ t('character.recordsHint') }}</p>
        <RecordSearch v-model="query" :count="matchingRecords.length"/>
        <p v-if="query && !matchingRecords.length" class="empty-state">{{ t('dashboard.noMatches') }}</p>
        <el-scrollbar>
          <div class="record-grid">
            <PoolRecord v-for="record in matchingRecords" :key="record.ID" :record="record" @select="selectRecord($event)"/>
          </div>
        </el-scrollbar>
      </template>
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
    <CharacterDetails :record="selection?.record ?? null" :review="selection?.review" @close="selection=null"/>
  </div>
</template>

<style scoped>
.history-heading, .history-view { display:flex; align-items:center; flex-wrap:wrap; gap:8px }
.history-view { font-size:1rem }
.history-heading .history-view { margin-inline-start:auto }
.history-view button { white-space:normal; max-width:100% }
.history-view button[aria-pressed=true] { background:var(--ui-selected); border-color:var(--ui-action); box-shadow:inset 0 -3px var(--ui-action) }
.history-view button[aria-disabled=true] { opacity:.5; cursor:not-allowed }
.recorded-history { display:grid; grid-template-columns:minmax(0,1fr); min-width:0; gap:12px }
.recorded-table { overflow-x:auto; border:1px solid var(--ui-border); border-radius:8px; background:var(--ui-surface) }
.recorded-table:focus-visible { outline:2px solid var(--ui-focus); outline-offset:2px }
.recorded-table table { border-collapse:collapse; width:100%; min-width:28rem; color:var(--ui-text) }
.recorded-table th, .recorded-table td { padding:10px 12px; text-align:start; vertical-align:top; overflow-wrap:anywhere }
.recorded-table th { background:var(--ui-raised) }
.recorded-table tr+tr td, .recorded-table tbody { border-top:1px solid var(--ui-border) }
.recorded-table small { display:block }
</style>
