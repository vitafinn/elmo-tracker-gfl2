<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import type {handler} from '../../wailsjs/go/models'
import {GetMysteryBoxRewardRange} from '../../wailsjs/go/handler/App'
import {canOpenPull, openPullRow} from '../utils/itemHistory'
import {mysteryBoxRange, mysteryBoxRangeLabel, type MysteryBoxPeriod, type MysteryBoxRange} from '../utils/mysteryBoxRange'

type Reward = handler.MysteryBoxReward
type SortKey = 'name' | 'rank' | 'count'
const props = defineProps<{info: handler.PoolInfo; userId: number}>()
const emit = defineEmits<{select: [reward: Reward, dateRange: MysteryBoxRange | undefined]}>()
const {t, locale} = useI18n()
const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const number = computed(() => new Intl.NumberFormat(formatLocale.value, {maximumFractionDigits: 2}))
const percent = computed(() => new Intl.NumberFormat(formatLocale.value, {style: 'percent', maximumFractionDigits: 2}))
const collator = computed(() => new Intl.Collator(formatLocale.value, {numeric: true}))
const box = computed(() => props.info.mysteryBox)
const doll = computed(() => box.value?.fiveStarDoll)
const period = ref<MysteryBoxPeriod>('lifetime')
const from = ref('')
const through = ref('')
const retryCount = ref(0)
const rewardRange = computed(() => mysteryBoxRange(period.value, new Date(),
  period.value === 'custom' ? from.value : '', period.value === 'custom' ? through.value : ''))
const validPeriod = computed(() => period.value === 'lifetime' || !!rewardRange.value)
const date = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium'}))
const dateTime = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium', timeStyle: 'short'}))
const dateLabel = computed(() => rewardRange.value
  ? mysteryBoxRangeLabel(rewardRange.value, date.value) : t('mysteryBox.lifetime'))
const rewardState = ref<'loading' | 'error' | 'ready'>('ready')
const rangedRewards = ref<Awaited<ReturnType<typeof GetMysteryBoxRewardRange>>>()
watch([rewardRange, () => props.userId, () => props.info, locale, retryCount], async ([range, userId], _, onCleanup) => {
  rangedRewards.value = undefined
  rewardState.value = range ? 'loading' : 'ready'
  if (!range) return
  let active = true
  onCleanup(() => { active = false })
  try {
    const data = await GetMysteryBoxRewardRange(userId, range.startInclusive, range.endExclusive)
    if (active) {
      rangedRewards.value = data
      rewardState.value = 'ready'
    }
  } catch {
    if (active) rewardState.value = 'error'
  }
}, {flush: 'sync'})
const rewardData = computed(() => period.value === 'lifetime' ? {
  rewards: box.value?.rewards, totalCount: props.info.totalCount, latestPull: props.info.latestPull,
} : rangedRewards.value)
const latestSavedPull = computed(() => {
  const latest = rewardData.value?.latestPull
  return latest && latest > 0 && latest < 253402300800
    ? dateTime.value.format(latest * 1000) : t('selector.unknownDate')
})
const openPayouts = ref(new Set<number>())
function togglePayout(itemId: number, event: Event) {
  if ((event.currentTarget as HTMLDetailsElement).open) openPayouts.value.add(itemId)
  else openPayouts.value.delete(itemId)
}
const rarity = (rank: number) => rank >= 2 && rank <= 5
  ? t('recordedPulls.stars', {count: rank}) : t('mysteryBox.unknown')
const share = (count: number, total: number) => total ? percent.value.format(count / total) : '—'
const barWidth = (count: number, total: number) => `${100 * count / total}%`
const rarities = computed(() => box.value?.rarities ?? [])
const rewardName = (reward: Reward) => !reward.name || reward.name === `Unknown #${reward.itemId}`
  ? t('recordedPulls.unknownReward') : reward.name
const sort = ref<{key: SortKey; ascending: boolean}>({key: 'count', ascending: false})
const columns = [
  {key: 'name', label: 'recordedPulls.reward'},
  {key: 'rank', label: 'mysteryBox.itemRarity'},
  {key: 'count', label: 'mysteryBox.count'},
] as const
function sortBy(key: SortKey) {
  sort.value = {key, ascending: sort.value.key === key ? !sort.value.ascending : key === 'name'}
}
const rewards = computed(() => [...(rewardData.value?.rewards ?? [])].sort((a, b) => {
  const {key, ascending} = sort.value
  const order = key === 'name' ? collator.value.compare(rewardName(a), rewardName(b)) : a[key] - b[key]
  return (ascending ? order : -order) || a.itemId - b.itemId
}))
const hasResources = computed(() => box.value?.rewards?.some(reward => reward.resource) || rewards.value.some(reward => reward.resource))
const resourcesOnly = ref(true)
const showResources = computed(() => hasResources.value && resourcesOnly.value)
const visibleRewards = computed(() => showResources.value ? rewards.value.filter(reward => reward.resource) : rewards.value)
function resourceAmount(reward: Reward, amount?: number) {
  if (!reward.resource) return '—'
  return amount == null ? t('mysteryBox.payoutUnknown') : number.value.format(amount)
}
const months = computed(() => [...(box.value?.months ?? [])].sort((a, b) => a.month.localeCompare(b.month)))
const recentMonths = computed(() => {
  const history = months.value
  const last = history[history.length - 1]
  if (!last) return []
  const [year, month] = last.month.split('-').map(Number)
  const byMonth = new Map(history.map(data => [data.month, data]))
  return Array.from({length: 12}, (_, index) => {
    const ordinal = year * 12 + month - 12 + index
    const label = String(Math.floor(ordinal / 12)).padStart(4, '0') + '-' + String(ordinal % 12 + 1).padStart(2, '0')
    return byMonth.get(label) ?? {month: label, pulls: 0, fiveStars: 0}
  }).filter(data => data.month >= history[0].month)
})
const maxMonthlyPulls = computed(() => recentMonths.value.reduce((max, month) => Math.max(max, month.pulls), 1))
const monthCounts = (pulls: number, fiveStars: number) => t(doll.value ? 'mysteryBox.monthDollCounts' : 'mysteryBox.monthCounts', {
  pulls: number.value.format(pulls), fiveStars: number.value.format(fiveStars), name: doll.value?.name,
})
const samples = computed(() => [
  {label: t('mysteryBox.recent', {limit: 100}), ...box.value?.recent100},
  {label: t('mysteryBox.recent', {limit: 500}), ...box.value?.recent500},
  {label: t('mysteryBox.lifetime'), pulls: props.info.totalCount, fiveStars: props.info.rank5Count, unknown: props.info.unknownRankCount},
])
</script>

<template>
  <details v-if="box" class="help-panel mystery-stats">
    <summary class="details-summary">
      <strong>{{ t('mysteryBox.details') }}</strong>
      <span>{{ t('mysteryBox.detailsHint') }}</span>
    </summary>
    <div class="stats-content">
      <section>
        <h3 class="section-heading">{{ t('mysteryBox.rarityMix') }}</h3>
        <div v-if="info.totalCount && rarities.length" class="rarity-bar" aria-hidden="true">
          <span v-for="{rank, count} in rarities" :key="rank" :data-rank="rank" :style="{width: barWidth(count, info.totalCount)}"></span>
        </div>
        <dl v-if="rarities.length" class="rarity-strip">
          <div v-for="{rank, count} in rarities" :key="rank" :data-rank="rank">
            <dt>{{ rarity(rank) }}</dt>
            <dd><strong>{{ number.format(count) }}</strong> <span>{{ share(count, info.totalCount) }}</span></dd>
          </div>
        </dl>
      </section>

      <section>
        <h3 class="section-heading">{{ doll ? t('mysteryBox.dollGaps', {name: doll.name}) : t('mysteryBox.gaps') }}</h3>
        <p v-if="!box.gaps?.count" class="detail-note">{{ doll ? t('mysteryBox.noDollGaps', {name: doll.name}) : t('mysteryBox.noGaps') }}</p>
        <template v-else>
          <p class="detail-note">{{ t(doll ? 'mysteryBox.dollGapCount' : 'mysteryBox.gapCount', {count: number.format(box.gaps.count), name: doll?.name}) }}</p>
          <dl class="rarity-strip">
            <div><dt>{{ t('mysteryBox.median') }}</dt><dd>{{ number.format(box.gaps.median) }}</dd></div>
            <div><dt>{{ t('mysteryBox.shortest') }}</dt><dd>{{ number.format(box.gaps.shortest) }}</dd></div>
            <div><dt>{{ t('mysteryBox.longest') }}</dt><dd>{{ number.format(box.gaps.longest) }}</dd></div>
          </dl>
        </template>
      </section>

      <section>
        <h3 class="section-heading">{{ doll ? t('mysteryBox.dollComparison', {name: doll.name}) : t('mysteryBox.comparison') }}</h3>
        <dl class="rarity-strip samples">
          <div v-for="sample in samples" :key="sample.label">
            <dt>{{ sample.label }}</dt>
            <dd><strong>{{ t('poolHeadline.share', {
              count: number.format(sample.fiveStars ?? 0), total: number.format(sample.pulls ?? 0),
              rate: share(sample.fiveStars ?? 0, sample.pulls ?? 0),
            }) }}</strong></dd>
            <dd v-if="sample.unknown">{{ t('mysteryBox.unknownCount', {count: number.format(sample.unknown)}) }}</dd>
          </div>
        </dl>
        <p class="detail-note">{{ doll ? t('mysteryBox.dollSampleNote') : `${t('mysteryBox.tierNote')} ${t('mysteryBox.sampleNote')}` }}</p>
      </section>

      <section>
        <h3 class="section-heading">{{ t('mysteryBox.monthly') }}</h3>
        <p v-if="!months.length" class="detail-note">{{ t('mysteryBox.noDatedPulls') }}</p>
        <template v-else>
          <ul class="monthly-plot" role="list">
            <li v-for="month in recentMonths" :key="month.month" :title="monthCounts(month.pulls, month.fiveStars)">
              <div class="monthly-bar" aria-hidden="true"><span :style="{height: barWidth(month.pulls, maxMonthlyPulls)}"></span></div>
              <time :datetime="month.month">{{ month.month }}</time>
              <span class="sr-only">{{ monthCounts(month.pulls, month.fiveStars) }}</span>
            </li>
          </ul>
          <details class="all-months">
            <summary>{{ t('mysteryBox.allMonths') }}</summary>
            <div class="reward-table" tabindex="0" role="region" :aria-label="t('mysteryBox.monthly')">
              <table>
                <thead><tr>
                  <th scope="col" aria-sort="ascending">{{ t('recordedPulls.date') }}</th>
                  <th scope="col">{{ t('gacha.statistic.totalCount') }}</th>
                  <th scope="col">{{ doll ? t('mysteryBox.dollCopies', {name: doll.name}) : t('mysteryBox.fiveStar') }}</th>
                </tr></thead>
                <tbody><tr v-for="month in months" :key="month.month">
                  <th scope="row"><time :datetime="month.month">{{ month.month }}</time></th>
                  <td>{{ number.format(month.pulls) }}</td>
                  <td>{{ number.format(month.fiveStars) }}</td>
                </tr></tbody>
              </table>
            </div>
          </details>
        </template>
        <p v-if="months.length || box.undatedCount" class="detail-note">{{ t('mysteryBox.utcMonths', {count: number.format(box.undatedCount)}) }}</p>
      </section>

      <section>
        <h3 class="section-heading">{{ t('mysteryBox.rewards') }}</h3>
        <div class="reward-actions reward-period">
          <label>{{ t('mysteryBox.rewardPeriod') }}
            <select v-model="period" class="action-button">
              <option value="lifetime">{{ t('mysteryBox.lifetime') }}</option>
              <option value="month">{{ t('mysteryBox.thisMonth') }}</option>
              <option value="last30">{{ t('mysteryBox.last30Days') }}</option>
              <option value="custom">{{ t('mysteryBox.customDates') }}</option>
            </select>
          </label>
          <template v-if="period === 'custom'">
            <label>{{ t('mysteryBox.fromDate') }}
              <input v-model="from" type="date" class="action-button" :aria-invalid="!validPeriod && !!from && !!through" aria-describedby="box-reward-status">
            </label>
            <label>{{ t('mysteryBox.throughDate') }}
              <input v-model="through" type="date" class="action-button" :aria-invalid="!validPeriod && !!from && !!through" aria-describedby="box-reward-status">
            </label>
          </template>
        </div>
        <p v-if="validPeriod" class="detail-note">{{ t('mysteryBox.selectedDates', {range: dateLabel}) }}</p>
        <p id="box-reward-status" class="detail-note" role="status">
          <template v-if="!validPeriod">{{ t('mysteryBox.invalidDates') }}</template>
          <template v-else-if="rewardState === 'loading'">{{ t('recordedPulls.loading') }}</template>
          <template v-else-if="rewardState === 'error'">{{ t('recordedPulls.failed') }}</template>
          <template v-else-if="rewardData">
            {{ t('mysteryBox.recordedInPeriod', {total: number.format(rewardData.totalCount)}) }} ·
            {{ t('mysteryBox.latestInPeriod', {date: latestSavedPull}) }}
          </template>
        </p>
        <button v-if="rewardState === 'error'" type="button" class="action-button" @click="retryCount++">{{ t('guide.retry') }}</button>
        <div v-if="hasResources" class="reward-actions" role="group" :aria-label="t('mysteryBox.rewards')">
          <button type="button" class="action-button" :aria-pressed="!showResources" @click="resourcesOnly = false">{{ t('mysteryBox.allRewards') }}</button>
          <button type="button" class="action-button" :aria-pressed="showResources" @click="resourcesOnly = true">{{ t('mysteryBox.resources') }}</button>
        </div>
        <p v-if="rewardData && !visibleRewards.length" class="detail-note">{{ t('recordedPulls.empty') }}</p>
        <template v-if="rewardData && visibleRewards.length">
          <p class="detail-note">{{ t('mysteryBox.rewardHint') }}</p>
          <div class="reward-table" tabindex="0" role="region" :aria-label="t('mysteryBox.rewards')">
            <table>
              <thead><tr>
                <th v-for="{key, label} in columns" :key="key" scope="col" :aria-sort="sort.key === key ? (sort.ascending ? 'ascending' : 'descending') : undefined">
                  <button type="button" @click="sortBy(key)">{{ t(label) }} <span v-if="sort.key === key" aria-hidden="true">{{ sort.ascending ? '↑' : '↓' }}</span></button>
                </th>
                <th v-if="showResources" scope="col">{{ t('mysteryBox.estimatedEarned') }}</th>
                <th scope="col">{{ t('mysteryBox.share') }}</th>
              </tr></thead>
              <tbody>
                <tr v-for="reward in visibleRewards" :key="reward.itemId" :data-reward-id="reward.itemId"
                  :class="{'reward-row': reward.itemId > 0}" @click="reward.itemId > 0 && openPullRow($event)">
                  <th scope="row" class="reward-name">
                    {{ rewardName(reward) }} <small>{{ t('recordedPulls.itemId', {id: reward.itemId}) }}</small>
                  </th>
                  <td>{{ rarity(reward.rank) }}</td>
                  <td>
                    <button v-if="reward.itemId > 0" type="button" class="text-link reward-count" data-pull-trigger
                      :aria-label="t('mysteryBox.viewRewardPulls', {name: rewardName(reward), count: number.format(reward.count), id: reward.itemId})"
                      @click.stop="canOpenPull($event) && emit('select', reward, rewardRange)">{{ number.format(reward.count) }}</button>
                    <span v-else>{{ number.format(reward.count) }}</span>
                  </td>
                  <td v-if="showResources">
                    <details v-if="reward.payoutPerDrop != null && reward.estimatedEarned != null" class="payout-details"
                      :open="openPayouts.has(reward.itemId)" @toggle="togglePayout(reward.itemId, $event)" @click.stop>
                      <summary>{{ resourceAmount(reward, reward.estimatedEarned) }}</summary>
                      <small>{{ t('mysteryBox.payoutPerDrop') }} · {{ number.format(reward.payoutPerDrop) }}</small>
                    </details>
                    <span v-else>{{ resourceAmount(reward, reward.estimatedEarned) }}</span>
                  </td>
                  <td>{{ share(reward.count, rewardData.totalCount) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-if="showResources" class="detail-note">{{ t('mysteryBox.payoutNote') }}</p>
        </template>
      </section>
    </div>
  </details>
</template>

<style scoped>
.mystery-stats { min-width:0 }
.stats-content { display:grid; grid-template-columns:minmax(0,1fr); gap:18px; margin-block-start:12px; min-width:0 }
.details-summary { cursor:pointer }
.details-summary strong { margin-inline-end:12px }
.details-summary span { color:var(--ui-muted) }
.mystery-stats .section-heading { margin:0 }
.rarity-bar { display:flex; height:8px; overflow:hidden; margin-top:8px; border-radius:4px; background:var(--ui-input) }
[data-rank="2"] { --rank-color:#a5b4c9 }
[data-rank="3"] { --rank-color:#60a5fa }
[data-rank="4"] { --rank-color:#c084fc }
[data-rank="5"] { --rank-color:#fde047 }
[data-rank="0"] { --rank-color:var(--ui-muted) }
.rarity-bar span { background:var(--rank-color) }
.rarity-strip [data-rank] { border-block-start:2px solid var(--rank-color) }
.rarity-strip { display:flex; flex-wrap:wrap; gap:6px; margin-top:8px }
.rarity-strip > div { flex:1 1 auto; min-width:0; padding:6px 10px; border:1px solid var(--ui-border); border-radius:6px; background:var(--ui-surface) }
.rarity-strip dt, .rarity-strip span { color:var(--ui-muted) }
.rarity-strip dd { margin:0; overflow-wrap:anywhere }
.rarity-strip strong { color:var(--ui-text) }
.reward-table { margin-top:8px; overflow-x:auto; border:1px solid var(--ui-border); border-radius:8px; background:var(--ui-surface) }
.reward-table:focus-visible { outline:2px solid var(--ui-focus); outline-offset:2px }
.reward-table table { min-width:23rem; width:100%; border-collapse:separate; border-spacing:0; text-align:start; color:var(--ui-text) }
.reward-table thead { background:var(--ui-raised) }
.reward-table th, .reward-table td { padding:5px 8px; text-align:start; border-bottom:1px solid var(--ui-border) }
.reward-table thead button { min-height:32px; text-align:start }
.reward-table button:focus-visible { outline-offset:-2px }
.reward-name small, .payout-details small { display:block; color:var(--ui-muted); font-weight:normal }
.reward-count { min-height:30px; text-align:start }
.reward-row { cursor:pointer }
.reward-row:is(:hover,:focus-within) { background:var(--ui-selected) }
.reward-row .payout-details { cursor:auto }
.reward-count:focus-visible { outline:2px solid var(--ui-focus) }
.reward-actions { display:flex; flex-wrap:wrap; gap:6px; margin-block:8px }
.reward-period { gap:8px 12px }
.reward-period label { display:grid; gap:4px; color:var(--ui-muted) }
.reward-period select, .reward-period input { color:var(--ui-text) }
.reward-actions [aria-pressed=true] { background:var(--ui-selected); border-color:var(--ui-action); box-shadow:inset 0 -3px var(--ui-action) }
.payout-details summary { cursor:pointer; color:var(--ui-action); min-height:30px; white-space:nowrap }
.monthly-plot { display:grid; grid-template-columns:repeat(auto-fill,minmax(2.9rem,1fr)); gap:8px 6px; margin-block:10px; padding:0 }
.monthly-plot li { display:grid; justify-items:center; gap:4px; font-size:.75rem; color:var(--ui-muted) }
.monthly-bar { width:min(100%,24px); height:44px; display:flex; align-items:end; justify-content:center; background:var(--ui-input); border-radius:3px; overflow:hidden }
.monthly-bar span { display:block; width:100%; background:var(--ui-action) }
.all-months { margin-block:10px }
.all-months summary { cursor:pointer }
.samples > div { flex-basis:9rem }
</style>
