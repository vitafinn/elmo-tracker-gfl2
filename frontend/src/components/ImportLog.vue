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
  <section v-if="flow.entries.length" class="import-log-section">
    <p v-if="showCurrent && flow.currentProgress" role="status">
      {{ describe(flow.currentProgress) }}
    </p>
    <label class="appearance-option">
      <input type="checkbox" :checked="flow.verbose" @change="flow.setVerbose(($event.target as HTMLInputElement).checked)">
      <span>{{ $t('importReview.verbose') }}</span>
    </label>
    <template v-if="flow.verbose">
      <p class="detail-note">{{ $t('importReview.logHelp') }}</p>
      <ol class="import-log">
        <li v-for="(entry, index) in flow.entries" :key="index">
          <time>{{ entry.time }}</time> {{ describe(entry) }}
        </li>
      </ol>
    </template>
  </section>
</template>
