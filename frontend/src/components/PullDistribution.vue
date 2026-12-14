<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {buildPullDistribution, type PullDistributionRecord} from '../utils/pullDistribution'

const props = defineProps<{
  poolType?: number
  records?: readonly PullDistributionRecord[] | null
}>()
const {t, locale} = useI18n({useScope: 'global'})
const number = computed(() => new Intl.NumberFormat(locale.value === 'kr' ? 'ko' : locale.value))
const distribution = computed(() => buildPullDistribution(props.poolType, props.records))
</script>

<template>
  <details v-if="distribution" class="pull-distribution">
    <summary>
      <span class="summary-content">
        <span class="distribution-title">{{ t('pullDistribution.title') }}</span>
        <span class="sample">{{ t('pullDistribution.sample', {count: number.format(distribution.included)}) }}</span>
        <span v-if="distribution.peak" class="mini-histogram" aria-hidden="true">
          <span v-for="bucket in distribution.buckets" :key="bucket.from" class="mini-track">
            <span class="bar" :style="{height: `${100 * bucket.frequency / distribution.peak}%`}"/>
          </span>
        </span>
      </span>
    </summary>
    <div class="distribution-body">
      <p>{{ t('pullDistribution.scope') }}</p>
      <table v-if="distribution.peak" :aria-label="t('pullDistribution.title')">
        <thead>
          <tr>
            <th scope="col">{{ t('pullDistribution.pulls') }}</th>
            <th scope="col">{{ t('pullDistribution.frequency') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="bucket in distribution.buckets" :key="bucket.from">
            <th scope="row">{{ t('pullDistribution.range', {from: number.format(bucket.from), to: number.format(bucket.to)}) }}</th>
            <td>
              <span class="frequency">
                <span class="range-track" aria-hidden="true">
                  <span class="bar" :style="{width: `${100 * bucket.frequency / distribution.peak}%`}"/>
                </span>
                <span>{{ number.format(bucket.frequency) }}</span>
              </span>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-else class="empty">{{ t('pullDistribution.empty') }}</p>
      <p v-if="distribution.omitted">{{ t('pullDistribution.omitted', {count: number.format(distribution.omitted)}) }}</p>
    </div>
  </details>
</template>

<style scoped>
.pull-distribution {
  min-width: 0;
  border: 1px solid var(--ui-border);
  border-radius: 8px;
  color: var(--ui-text);
  font-size: .925rem;
  font-variant-numeric: tabular-nums;
}
summary { padding: .55rem .75rem; border-radius: inherit; color: inherit; font-size: inherit; cursor: pointer; }
summary:hover { background: var(--ui-input); }
summary::marker { color: var(--ui-muted); }
summary:focus-visible { outline: 2px solid var(--ui-focus); outline-offset: 2px; }
.summary-content {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: .2rem .75rem;
  max-inline-size: calc(100% - 1.5em);
  vertical-align: middle;
  overflow-wrap: anywhere;
}
.distribution-title { font-weight: 650; }
.sample, .distribution-body p { color: var(--ui-muted); }
.mini-histogram {
  display: inline-grid;
  grid-auto-flow: column;
  grid-auto-columns: 1fr;
  gap: 2px;
  inline-size: 4.5rem;
  block-size: 1rem;
  margin-block: .1rem;
  border-block-end: 1px solid var(--ui-border);
}
.mini-track { display: flex; align-items: flex-end; }
.bar { display: block; background: var(--ui-action); }
.mini-track .bar { inline-size: 100%; border-radius: 2px 2px 0 0; }
.distribution-body {
  display: grid;
  gap: .55rem;
  border-block-start: 1px solid var(--ui-border);
  padding: .65rem .75rem .75rem;
  overflow-wrap: anywhere;
}
.distribution-body p { margin: 0; }
.distribution-body .empty { color: var(--ui-text); }
table { inline-size: 100%; border-collapse: collapse; }
th, td { padding: .2rem 0; text-align: start; }
thead th { border-block-end: 1px solid var(--ui-border); font-weight: 650; }
thead th:first-child { inline-size: min(33%, 11rem); }
tr > :first-child { padding-inline-end: .75rem; }
tr > :last-child { text-align: end; }
tbody th { font-weight: 500; }
.frequency {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(4ch, max-content);
  align-items: center;
  gap: .5rem;
}
.range-track { block-size: .45rem; border-radius: 4px; background: var(--ui-input); }
.range-track .bar { block-size: 100%; border-radius: inherit; }
@media (forced-colors: active) {
  .bar { forced-color-adjust: none; background: CanvasText; }
}
</style>
