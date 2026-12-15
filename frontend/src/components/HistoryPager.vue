<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {historyPagerMessages} from '../i18n/historyPager'

const props = defineProps<{
  page: number
  pageSize: number
  total: number
  busy: boolean
  bottom?: boolean
  canLoadMore?: boolean
  appendFailed?: boolean
}>()
const emit = defineEmits<{
  page: [value: number]
  size: [value: number]
  'load-more': [event: MouseEvent]
}>()

const {locale} = useI18n()
const labels = computed(() => historyPagerMessages[locale.value] ?? historyPagerMessages.en)
const pageSizes = [25, 50, 100, 200]
const maxVisiblePages = 7
const pageCount = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))
const current = computed(() => Math.min(pageCount.value, Math.max(1, props.page)))
const manyPages = computed(() => pageCount.value > maxVisiblePages)
const status = computed(() => labels.value.status.replace('{page}', String(current.value)).replace('{pages}', String(pageCount.value)))

const pageLinks = computed(() => {
  const last = pageCount.value
  const page = current.value
  if (!manyPages.value) return Array.from({length: last}, (_, index) => index + 1)
  if (page <= 4) return [1, 2, 3, 4, 5, 'after', last]
  if (page >= last - 3) return [1, 'before', last - 4, last - 3, last - 2, last - 1, last]
  return [1, 'before', page - 1, page, page + 1, 'after', last]
})

const jumpPage = ref<number | string>(current.value)
watch([current, pageCount], () => { jumpPage.value = current.value })

function requestPage(page: number) {
  if (props.busy || !Number.isSafeInteger(page) || page < 1 || page > pageCount.value || page === current.value) return
  emit('page', page)
}

function requestJump() {
  requestPage(Number(jumpPage.value))
}

function requestSize(event: Event) {
  const value = Number((event.currentTarget as HTMLSelectElement).value)
  if (!props.busy && pageSizes.includes(value) && value !== props.pageSize) emit('size', value)
}
</script>

<template>
  <nav class="history-pager" :class="{'pager-bottom': bottom}" :aria-label="bottom ? labels.bottom : labels.top" :aria-busy="busy">
    <div class="pager-controls">
      <span class="pager-status" role="status">{{ status }}</span>
      <div v-if="pageCount > 1" class="pager-navigation">
        <button type="button" class="pager-arrow" :aria-label="labels.previous"
          :aria-disabled="busy || current === 1" @click="requestPage(current - 1)">
          <span aria-hidden="true">‹</span>
        </button>
        <div class="pager-pages">
          <template v-for="entry in pageLinks" :key="entry">
            <button v-if="typeof entry === 'number'" type="button"
              :aria-label="labels.page.replace('{page}', String(entry))"
              :aria-current="entry === current ? 'page' : undefined" :aria-disabled="busy"
              @click="requestPage(entry)">{{ entry }}</button>
            <span v-else class="pager-ellipsis" aria-hidden="true">…</span>
          </template>
        </div>
        <button type="button" class="pager-arrow" :aria-label="labels.next"
          :aria-disabled="busy || current === pageCount" @click="requestPage(current + 1)">
          <span aria-hidden="true">›</span>
        </button>
        <form class="pager-jump" :class="{'pager-jump-compact': !manyPages}" @submit.prevent="requestJump">
          <input v-model="jumpPage" type="number" inputmode="numeric" min="1" :max="pageCount" step="1" required
            :aria-label="labels.jump" :readonly="busy">
          <button type="submit" :aria-disabled="busy">{{ labels.go }}</button>
        </form>
      </div>
      <label class="pager-size">
        <span>{{ labels.size }}</span>
        <select :value="pageSize" :disabled="busy" @change="requestSize">
          <option v-for="size in pageSizes" :key="size" :value="size">{{ size }}</option>
        </select>
      </label>
      <button v-if="bottom && canLoadMore" type="button" class="pager-load-more" :aria-disabled="busy"
        @click="!busy && emit('load-more', $event)">{{ appendFailed ? labels.retryMore : labels.loadMore }}</button>
    </div>
    <p v-if="bottom && appendFailed" class="pager-status" role="status">{{ labels.loadMoreFailed }}</p>
  </nav>
</template>

<style scoped>
.history-pager {container-type:inline-size;min-inline-size:0;color:var(--ui-text);}
.pager-bottom {overflow-anchor:none;}
.pager-controls, .pager-navigation, .pager-pages, .pager-jump, .pager-size {display:flex;align-items:center;gap:4px;}
.pager-controls, .pager-navigation {flex-wrap:wrap;}
.pager-controls {gap:6px 12px;font-size:.9em;}
.pager-status {color:var(--ui-muted);font-variant-numeric:tabular-nums;}
.pager-size {margin-inline-start:auto;}
.pager-jump {margin:0;}
.pager-jump-compact {display:none;}
.history-pager :is(button, input, select) {
  box-sizing:border-box;
  min-block-size:32px;
  padding:3px 7px;
  border:1px solid var(--ui-control-border);
  border-radius:5px;
  background:var(--ui-input);
  color:var(--ui-text);
  font:inherit;
}
.history-pager button {min-inline-size:32px;cursor:pointer;}
.history-pager .pager-arrow {font-size:1.4em;line-height:1;}
.pager-jump input {inline-size:5em;}
.pager-ellipsis {padding-inline:3px;color:var(--ui-muted);}
.history-pager button:is([aria-current=page], :hover:not([aria-disabled=true])) {background:var(--ui-selected);border-color:var(--ui-action);}
.history-pager button[aria-current=page] {font-weight:700;}
.history-pager :is(button, input, select):focus-visible {outline:2px solid var(--ui-focus);outline-offset:2px;}
.history-pager :is(:disabled, [aria-disabled=true]) {opacity:.6;cursor:default;}
@container (max-width: 34rem) {
  .pager-pages {display:none;}
  .pager-jump-compact {display:flex;}
}
</style>
