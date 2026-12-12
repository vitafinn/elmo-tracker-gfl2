<script setup lang="ts">
import {computed,ref,watch} from 'vue'
import RecordSearch from './RecordSearch.vue'
import {matchesRecord} from '../utils/recordSearch'
import {useI18n} from 'vue-i18n'
import {handler} from '../../wailsjs/go/models'
import PoolRecord from './PoolRecord.vue'
const props = defineProps<{info: handler.PoolInfo; showAll: boolean}>()
const {t,locale} = useI18n()
const emit = defineEmits<{select:[record:handler.DisplayRecord, trigger:HTMLElement]; review:[record:handler.DisplayRecord, trigger:HTMLElement]}>()
const query = ref('')
const history = ref<HTMLElement|null>(null)
watch(() => query.value.trim(), search => {
  if (!search) return
  history.value?.querySelectorAll<HTMLDetailsElement>('.banner-pulls').forEach(disclosure => {
    disclosure.open = true
  })
}, {flush:'post'})
const matchingRecords = computed(() => (props.info.recordList || []).filter(record=>matchesRecord(query.value,record.Name,record.SearchNames)))
const matchingBanners = computed(() => (props.info.bannerPeriods || []).filter(banner=>!query.value.trim() || recordsByBanner.value.has(banner.id)))
const recordsByBanner = computed(() => {
  const groups = new Map<number, handler.DisplayRecord[]>()
  for (const record of matchingRecords.value) {
    const rows = groups.get(record.BannerID) || []
    rows.push(record); groups.set(record.BannerID, rows)
  }
  return groups
})
const date = (value: number) => value ? new Date(value * 1000).toLocaleString(locale.value==='kr'?'ko':locale.value) : t('selector.unknownDate')
const average = (value: number, count: number) => count ? value.toFixed(1) : '—'
const winRate = (wins: number, attempts: number) => attempts ? `${(100*wins/attempts).toFixed(1)}% (${wins}/${attempts})` : t('selector.noAttempts')
</script>

<template>
  <div ref="history" class="flex flex-col gap-4 text-gray-100">
    <template v-if="!showAll">
    <p v-if="info.recordList?.length" class="detail-note">{{ t('character.labelReviewHint') }}</p>
    <RecordSearch v-model="query" :count="matchingRecords.length"/>
    <p v-if="query && !matchingRecords.length" class="empty-state">{{ t('dashboard.noMatches') }}</p>
    </template>
    <section v-for="banner in (showAll ? info.bannerPeriods : matchingBanners)" :key="banner.id" class="history-panel" :class="{'history-panel-active':banner.status === 'active'}">
      <header class="flex flex-wrap justify-between gap-2">
        <div><strong>{{ banner.name || t('selector.banner', {id: banner.id}) }}</strong><p v-if="banner.name" class="detail-note">{{ t('selector.banner', {id: banner.id}) }} · {{ t('luck.gameName') }}</p></div>
        <span class="status-badge" :class="{'status-badge-active':banner.status === 'active'}">{{ t(`selector.status.${banner.status}`) }}</span>
        <p v-if="banner.status === 'active' && banner.endTime" class="banner-end">{{ t('dashboard.bannerEnds', {date:date(banner.endTime)}) }}</p>
        <div v-else class="w-full text-sm text-gray-300">{{ date(banner.startTime) }} — {{ date(banner.endTime) }}</div>
      </header>
      <p v-if="banner.status === 'active' && banner.tailCount && !banner.pityEstimated" class="reward-highlight">{{ t('dashboard.expiringPity', {count: banner.tailCount}) }}</p>
      <dl class="period-metrics">
        <div><dt class="text-gray-400">{{ t('gacha.statistic.totalCount') }}</dt><dd>{{ banner.totalCount }}</dd></div>
        <div><dt class="text-gray-400">{{ t('gacha.statistic.rank5Data') }}</dt><dd>{{ banner.rank5Count }} · {{ banner.totalCount ? (100*banner.rank5Count/banner.totalCount).toFixed(2)+'%' : '—' }}</dd></div>
        <div><dt class="text-gray-400">{{ t('selector.average') }}</dt><dd>{{ average(banner.rank5Avg, banner.rank5Count) }}</dd></div>
        <div><dt class="text-gray-400">{{ t('selector.spent') }}</dt><dd>{{ average(banner.rank5Spent, banner.rank5Count) }}</dd></div>
        <div><dt class="text-gray-400">{{ t(banner.status === 'active' ? 'selector.active' : banner.status === 'expired' ? 'selector.expired' : 'selector.pending') }}</dt><dd>{{ banner.tailCount }}<small v-if="banner.pityEstimated" class="pity-warning">{{ t('uncertainty.pity') }}</small></dd></div>
        <div><dt class="text-gray-400">{{ t('selector.winRate') }}</dt><dd>{{ winRate(banner.targetWins, banner.targetAttempts) }}</dd></div>
      </dl>
      <p v-if="banner.unknownRankCount" class="detail-note">{{ t('uncertainty.count', {count:banner.unknownRankCount}) }}</p>
      <p class="text-xs text-gray-400">{{ t('selector.lastRecorded') }}: {{ date(banner.lastTimestamp) }}. {{ t('selector.syncNote') }}</p>
      <details v-if="!showAll" class="banner-pulls" :open="banner.status === 'active'">
        <summary class="cursor-pointer mb-3">{{ t('gacha.records.title') }}</summary>
        <div class="record-grid selector-record-grid">
          <PoolRecord v-for="record in recordsByBanner.get(banner.id) || []" :key="record.ID" :record="record" :reviewable="[6,7,-6,-7].includes(record.PoolType)" @select="(row, trigger) => emit('select', row, trigger)" @review="(row, trigger) => emit('review', row, trigger)"/>
          <p v-if="!recordsByBanner.get(banner.id)?.length" class="text-gray-400 text-sm">{{ t('selector.noFiveStars') }}</p>
        </div>
      </details>
    </section>
  </div>
</template>

<style scoped>
.selector-record-grid { grid-template-columns:repeat(auto-fill,minmax(min(255px,100%),1fr)) }
.pity-warning { display:block; color:var(--ui-warning) }
</style>
