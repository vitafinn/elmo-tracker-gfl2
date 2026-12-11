<script setup lang="ts">
import {useI18n} from 'vue-i18n'
import {useImportStore} from '../store/importStore'

defineProps<{showCurrent?: boolean}>()
const flow = useImportStore()
const {t, te} = useI18n()

function describe(entry: typeof flow.entries[number]) {
  const category = `gacha.type.${entry.pool}`
  const pool = te(category) ? t(category) : t('gacha.unknownType', {id: entry.pool})
  return t(`importReview.stages.${entry.stage}`, {pool, page: entry.page, count: entry.count})
}
</script>

<template>
  <section class="import-log-section">
    <p v-if="showCurrent && flow.currentProgress" role="status">
      {{ describe(flow.currentProgress) }}
    </p>
    <label class="import-log-toggle">
      <input type="checkbox" :checked="flow.verbose" @change="flow.setVerbose(($event.target as HTMLInputElement).checked)">
      <span>{{ $t('importReview.verbose') }}</span>
    </label>
    <template v-if="flow.verbose">
      <ol v-if="flow.entries.length" class="import-log">
        <li v-for="(entry, index) in flow.entries" :key="index">
          <time>{{ entry.time }}</time><span>{{ describe(entry) }}</span>
        </li>
      </ol>
      <details v-if="flow.entries.length" class="import-log-help">
        <summary>{{ $t('importReview.logAbout') }}</summary>
        <p>{{ $t('importReview.logHelp') }}</p>
      </details>
    </template>
  </section>
</template>

<style scoped>
.import-log-section { display:grid; gap:8px; border-top:1px solid var(--ui-border); padding-top:8px }
.import-log-toggle { display:flex; align-items:center; gap:8px; min-height:36px; width:fit-content; font-size:calc(14px * var(--text-scale)); cursor:pointer }
.import-log-toggle input { width:16px; height:16px; flex:none }
.import-log { border-color:transparent; padding:8px 10px }
.import-log li { display:grid; grid-template-columns:auto minmax(0,1fr); gap:8px; overflow-wrap:anywhere }
.import-log time { white-space:nowrap; margin:0 }
.import-log-help { font-size:calc(13px * var(--text-scale)) }
.import-log-help summary { cursor:pointer }
</style>
