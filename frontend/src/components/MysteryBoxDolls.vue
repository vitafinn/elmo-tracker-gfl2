<script setup lang="ts">
import {computed, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {canOpenPull, openPullRow} from '../utils/itemHistory'
import type {handler} from '../../wailsjs/go/models'

type Doll = NonNullable<handler.PoolInfo['mysteryBox']>['dolls'][number]
const props = defineProps<{
  doll: Doll
  detailed?: boolean
  verifiedName?: string
  total: number
  showRate: boolean
  findRecord: (id: string, itemId: number) => handler.DisplayRecord | undefined
}>()
const emit = defineEmits<{select: [record: handler.DisplayRecord, trigger: HTMLElement]}>()
const {t, locale} = useI18n()
const formatLocale = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const number = computed(() => new Intl.NumberFormat(formatLocale.value))
const percent = computed(() => new Intl.NumberFormat(formatLocale.value, {style: 'percent', maximumFractionDigits: 2}))
const date = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium'}))
const dateTime = computed(() => new Intl.DateTimeFormat(formatLocale.value, {dateStyle: 'medium', timeStyle: 'medium'}))
const name = computed(() => props.verifiedName || props.doll.name || t('recordedPulls.unknownReward'))
const open = ref(false)
const page = ref(1)
const pageSize = 50
const copies = computed(() => props.doll.copies ?? [])
const pageCount = computed(() => Math.max(1, Math.ceil(copies.value.length / pageSize)))
const currentPage = computed(() => Math.min(page.value, pageCount.value))
const start = computed(() => (currentPage.value - 1) * pageSize)
const rows = computed(() => copies.value.slice(start.value, start.value + pageSize).map(copy => ({
  ...copy,
  record: props.findRecord(copy.id, props.doll.itemId),
})))
const rate = computed(() => percent.value.format(props.doll.count / props.total))
</script>

<template>
  <details class="doll-history" @toggle="open = ($event.currentTarget as HTMLDetailsElement).open">
    <summary>
      <span class="doll-summary">
        <strong>{{ name }}</strong>
        <span>{{ t('mysteryBox.copies', {count: number.format(doll.count)}) }}</span>
        <span v-if="showRate && total">{{ t('mysteryBox.dollRate', {rate, count: number.format(doll.count), total: number.format(total)}) }}</span>
        <span>{{ t('mysteryBox.lastPulled', {date: doll.lastPulled ? date.format(doll.lastPulled * 1000) : '—'}) }}</span>
      </span>
    </summary>
    <template v-if="open">
      <p v-if="!copies.length" class="detail-note">{{ t('mysteryBox.noDolls') }}</p>
      <template v-else>
        <div v-if="pageCount > 1" class="doll-pagination" role="group" :aria-label="t('recordedPulls.pagination')">
          <span class="detail-note" role="status">{{ t('recordedPulls.range', {start: number.format(start + 1), end: number.format(start + rows.length), total: number.format(copies.length)}) }}</span>
          <button type="button" class="action-button" :aria-disabled="currentPage === 1" @click="currentPage > 1 && (page = currentPage - 1)">{{ t('recordedPulls.previous') }}</button>
          <button type="button" class="action-button" :aria-disabled="currentPage === pageCount" @click="currentPage < pageCount && (page = currentPage + 1)">{{ t('recordedPulls.next') }}</button>
        </div>
        <table>
          <caption class="sr-only">{{ name }}</caption>
          <thead><tr>
            <th scope="col" aria-sort="descending">{{ t('recordedPulls.date') }}</th>
            <th scope="col">{{ t('mysteryBox.pullsSinceCopy') }}</th>
          </tr></thead>
          <tbody>
            <tr v-for="(copy, index) in rows" :key="`${copy.id}:${index}`"
              :class="{'pull-row': copy.record}" :data-copy-id="copy.id" @click="copy.record && openPullRow($event)">
              <td>
                <button v-if="copy.record" type="button" class="text-link copy-link" aria-haspopup="dialog" data-pull-trigger
                  :aria-label="t('mysteryBox.openCopy', {name, date: copy.timestamp ? dateTime.format(copy.timestamp * 1000) : t('selector.unknownDate'), id: copy.id})"
                  @click.stop="canOpenPull($event) && emit('select', copy.record, $event.currentTarget as HTMLElement)">
                  {{ copy.timestamp ? dateTime.format(copy.timestamp * 1000) : t('selector.unknownDate') }}
                  <span class="pull-chevron" aria-hidden="true"/>
                </button>
                <span v-else>{{ copy.timestamp ? dateTime.format(copy.timestamp * 1000) : t('selector.unknownDate') }}</span>
              </td>
              <td>{{ copy.gap == null ? '—' : number.format(copy.gap) }}</td>
            </tr>
          </tbody>
        </table>
      </template>
    </template>
  </details>
</template>

<style scoped>
.doll-history { border:1px solid var(--ui-border); border-radius:8px; background:var(--ui-surface); min-width:0; padding:0 12px }
.doll-history summary { min-height:44px; padding:10px 0; cursor:pointer; overflow-wrap:anywhere }
.doll-summary { display:inline-flex; flex-wrap:wrap; gap:4px 16px; vertical-align:middle; max-width:95% }
.doll-summary span { color:var(--ui-muted) }
.doll-history table { width:100%; margin-block-end:8px; border-collapse:collapse }
.doll-history th, .doll-history td { padding:6px; text-align:start; border-block-start:1px solid var(--ui-border); overflow-wrap:anywhere }
.doll-history .detail-note { margin-block:6px }
.doll-pagination { display:flex; align-items:center; flex-wrap:wrap; gap:6px; margin-block:6px }
.doll-pagination [aria-disabled='true'] { opacity:.5; cursor:not-allowed }
.copy-link { min-height:32px; text-align:start }
.pull-row { cursor:pointer }
.pull-row:is(:hover,:focus-within) td { background:var(--ui-selected) }
.copy-link:focus-visible { outline:2px solid var(--ui-focus); outline-offset:2px }
</style>
