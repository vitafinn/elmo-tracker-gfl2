<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {poolSummaryMessages} from '../i18n/poolSummaries'
import {STARTER_CAP, starterProgress, type StarterPoolInfo} from '../utils/poolSummaries'

const props = defineProps<{info: StarterPoolInfo; poolType: number; detailed: boolean}>()
const {t, locale} = useI18n({useScope: 'local', messages: poolSummaryMessages, fallbackLocale: 'en'})
const number = computed(() => new Intl.NumberFormat(locale.value === 'kr' ? 'ko' : locale.value))
const progress = computed(() => starterProgress(props.info))
const title = computed(() => t(props.poolType === -5 ? 'starter.exclusive' : 'starter.beginner'))

function count(value: number | null | undefined) {
  return value != null && Number.isSafeInteger(value) && value >= 0 ? number.value.format(value) : '—'
}
</script>

<template>
  <section class="starter-summary" :aria-label="title">
    <div class="starter-line">
      <p v-if="progress.remaining !== null">
        {{ progress.remaining === 0 ? t('starter.completed') : t(progress.remaining === 1 ? 'starter.oneRemaining' : 'starter.remaining', {count: count(progress.remaining)}) }}
      </p>
      <p v-else class="starter-warning">{{ t('starter.uncertain') }}</p>
      <dl class="starter-counts">
        <div>
          <dt>{{ t('starter.recorded') }}</dt>
          <dd>{{ count(info.totalCount) }}<span v-if="progress.remaining !== null"> / {{ count(STARTER_CAP) }}</span></dd>
        </div>
        <div><dt>5★</dt><dd data-rarity="5">{{ count(info.rank5Count) }}</dd></div>
        <div><dt>4★</dt><dd data-rarity="4">{{ count(info.rank4Count) }}</dd></div>
      </dl>
    </div>
    <progress v-if="progress.remaining !== null" :aria-label="t('starter.recorded')" :value="info.totalCount" :max="STARTER_CAP" />
    <p v-if="progress.firstAt !== null">
      {{ t('starter.firstAt', {count: count(progress.firstAt)}) }}<template v-if="progress.first?.Name"> · <strong>{{ progress.first.Name }}</strong></template>
    </p>
    <p v-else-if="progress.first || info.rank5Count > 0">{{ t('starter.firstUnknown') }}</p>
    <p v-else>{{ t('starter.noRecordedFive') }}</p>
    <p>{{ [progress.remaining !== null ? t('starter.rule') : '', t(poolType === -5 ? 'starter.selected' : 'starter.noSelection')].filter(Boolean).join(' ') }}</p>
    <p>{{ t(detailed ? 'starter.costExample' : 'starter.discount') }}</p>
  </section>
</template>

<style scoped>
.starter-summary {
  display:grid;
  gap:.4rem;
  min-width:0;
  padding:var(--card-padding, 1rem);
  border:1px solid var(--ui-border);
  border-radius:12px;
  background:var(--ui-surface);
  color:var(--ui-muted);
  font-size:.875rem;
  overflow-wrap:anywhere;
}
p, dl, dd { margin:0 }
.starter-line > p { color:var(--ui-text); font-size:1rem; font-weight:650 }
.starter-line, .starter-counts { display:flex; flex-wrap:wrap; align-items:baseline; gap:.2rem .85rem }
.starter-counts { font-variant-numeric:tabular-nums }
.starter-counts div { display:flex; flex-wrap:wrap; align-items:baseline; gap:.2rem .35rem }
dd, strong { color:var(--ui-text); font-weight:650 }
dd span { color:var(--ui-muted); font-weight:400 }
[data-rarity='5'] { color:var(--ui-rarity-five) }
.starter-line > .starter-warning { color:var(--ui-warning) }
progress { display:block; inline-size:min(100%, 22rem); block-size:.45rem; accent-color:var(--ui-action) }
</style>
