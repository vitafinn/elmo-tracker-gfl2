<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import type {handler} from '../../wailsjs/go/models'
import {poolSummaryMessages} from '../i18n/poolSummaries'
import {standardDetails, standardRate, standardTargets} from '../utils/poolSummaries'
import RewardIcon from './RewardIcon.vue'

const props = defineProps<{info: handler.PoolInfo; detailed: boolean; banners: handler.BannerTargets[]}>()
const {t, locale} = useI18n({useScope: 'local', messages: poolSummaryMessages, fallbackLocale: 'en'})
const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const number = computed(() => new Intl.NumberFormat(formatLocale.value))
const percent = computed(() => new Intl.NumberFormat(formatLocale.value, {style: 'percent', maximumFractionDigits: 1}))
const rate = computed(() => standardRate(props.info))
const summary = computed(() => standardTargets(props.banners ?? []))
const totals = computed(() => standardDetails(props.info, summary.value))
const targetKeys = ['wins', 'misses', 'guaranteed', 'unknown'] as const

function formatCount(value: number | undefined) {
  return value === undefined ? t('standard.unavailable') : number.value.format(value)
}
</script>

<template>
  <section class="standard-stats" :aria-label="t('standard.rate')">
    <p class="rate-line">
      <strong>{{ t('standard.rate') }}</strong>
      <strong v-if="rate?.rate != null">{{ percent.format(rate.rate) }}</strong>
      <span v-if="rate">{{ t('standard.attempts', {
        wins: t(rate.wins === 1 ? 'standard.oneWin' : 'standard.winCount', {count: formatCount(rate.wins)}),
        attempts: t(rate.attempts === 1 ? 'standard.oneAttempt' : 'standard.attemptCount', {count: formatCount(rate.attempts)}),
      }) }}</span>
      <span v-if="rate?.attempts === 0">{{ t('standard.noAttempts') }}</span>
      <span v-if="!rate">{{ t('standard.unavailable') }}</span>
    </p>
    <template v-if="detailed">
      <dl class="outcomes">
        <div v-for="(value, key) in totals" :key="key">
          <dt>{{ t(`standard.${key}`) }}</dt><dd>{{ formatCount(value) }}</dd>
        </div>
      </dl>
      <details class="targets">
        <summary>{{ t('standard.byTarget') }}</summary>
        <p v-if="!summary.resultCount && info.rank5Count !== 0">{{ t('standard.targetUnavailable') }}</p>
        <p v-else-if="!summary.targets.length">{{ t('standard.noTargets') }}</p>
        <ul v-else class="target-list" role="list">
          <li v-for="target in summary.targets" :key="target.id">
            <div class="target-name">
              <span class="target-portrait" aria-hidden="true">
                <span class="portrait-fallback">◇</span>
                <RewardIcon :item-id="target.id" :item-type="target.kind === 'doll' ? 10 : target.kind === 'weapon' ? 20 : undefined" />
              </span>
              <strong>{{ target.name || t('standard.targetId', {id: target.id}) }}</strong>
            </div>
            <dl class="outcomes">
              <div v-for="key in targetKeys" :key="key">
                <dt>{{ t(`standard.${key}`) }}</dt><dd>{{ formatCount(target[key]) }}</dd>
              </div>
            </dl>
          </li>
        </ul>
        <p v-if="summary.resultCount && summary.resultCount < info.rank5Count">{{ t('standard.partialTargets') }}</p>
      </details>
    </template>
  </section>
</template>

<style scoped>
.standard-stats {
  display:grid;
  grid-column:1/-1;
  min-width:0;
  gap:.45rem;
  padding-block-start:.55rem;
  border-block-start:1px solid var(--ui-border);
  color:var(--ui-muted);
  font-size:.875rem;
  overflow-wrap:anywhere;
}
p, dl, dd { margin:0 }
strong, dd { color:var(--ui-text); font-weight:650 }
.rate-line, .outcomes { display:flex; flex-wrap:wrap; align-items:baseline; gap:.25rem .85rem; font-variant-numeric:tabular-nums }
.outcomes div { display:flex; flex-wrap:wrap; gap:.15rem .35rem }
.targets summary { width:fit-content; color:var(--ui-action); cursor:pointer; padding-block:.2rem }
.targets summary:focus-visible { outline:2px solid var(--ui-focus); outline-offset:2px }
.targets > :not(summary) { margin-block-start:.35rem }
.target-list { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%, 16rem),1fr)); gap:.4rem; margin:0; padding:0; list-style:none }
.target-list li { display:grid; min-width:0; gap:.35rem; padding:.45rem .55rem; border:1px solid var(--ui-border); border-radius:7px; background:var(--ui-input) }
.target-name { display:flex; align-items:center; gap:.45rem; min-width:0 }
.target-portrait { display:grid; flex:none; place-items:center; width:2.875rem; height:2.25rem }
.target-portrait > * { grid-area:1/1 }
.target-portrait :deep(img) { margin:0; z-index:1 }
.target-portrait:has(img) .portrait-fallback { visibility:hidden }
.portrait-fallback { display:grid; place-items:center; width:2.25rem; height:100%; border:1px solid var(--ui-border); border-radius:5px; background:var(--ui-surface) }
</style>
