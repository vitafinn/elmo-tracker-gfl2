<script setup lang="ts">
import {computed, nextTick, onScopeDispose, ref, shallowRef, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {ReviewPullTargets, SetStandardNoGuarantee} from '../../wailsjs/go/handler/App'
import {createRequestGuard, DELETE_TARGET_CHANGE, UNKNOWN_TARGET, UNSELECTED_TARGET} from '../utils/bannerTargets'
import {matchesReviewResults, reviewBounds, reviewRange, standardNoGuaranteeAction, type PullTargetResult, type ReviewBanner} from '../utils/pullReview'
import {oddsFor, outcomeKey} from '../utils/itemHistory'

const props = defineProps<{
  userId: number; poolType: number; entry: ReviewBanner; disabled?: boolean;
  loadFailed?: boolean;
  refresh: (userId: number, poolType: number) => Promise<boolean>;
}>()
const emit = defineEmits<{busy: [busy: boolean]}>()
const {t, locale} = useI18n()
const batch = ref(false)
const start = ref(props.entry.pull.recordId)
const end = ref(start.value)
const target = ref(props.entry.pull.targetId)
const pulls = computed(() => props.entry.banner.results ?? [])
const bounds = computed(() => reviewBounds(pulls.value, props.entry.pull.recordId))
const startOptions = computed(() => bounds.value.starts)
const endOptions = computed(() => bounds.value.ends.filter(pull => pull.recordId !== start.value))
const selected = computed(() => reviewRange(pulls.value, props.entry.pull.recordId, batch.value, start.value, end.value))
const overwritten = computed(() => selected.value.filter(pull => pull.reviewed).length)
const canPreview = computed(() => selected.value.length > 0 && (
  target.value === UNKNOWN_TARGET || target.value === UNSELECTED_TARGET ||
  (target.value === DELETE_TARGET_CHANGE ? !batch.value && overwritten.value > 0 : props.entry.banner.options.some(option => option.id === target.value))
))
const request = computed(() => ({
  userId: props.userId, poolType: props.poolType, bannerId: props.entry.banner.bannerId,
  ids: selected.value.map(pull => pull.recordId), targetId: target.value,
}))
const preview = shallowRef<{request: typeof request.value; results: PullTargetResult[]}>()
const working = ref(false)
const saving = ref(false)
const feedback = ref<'' | 'previewFailed' | 'saveFailed' | 'confirmationFailed' | 'saved' | 'refreshFailed'>('')
const form = ref<HTMLFormElement | null>(null)
const batchDisclosure = ref<HTMLDetailsElement | null>(null)
const previewStatus = ref<HTMLElement | null>(null)
const saveStatus = ref<HTMLElement | null>(null)
const beginPreview = createRequestGuard()
const beginScope = createRequestGuard()
let inScope = beginScope()

watch([() => props.userId, () => props.poolType, () => props.entry.banner.bannerId, () => props.entry.pull.recordId], () => {
  inScope = beginScope()
  if (saving.value) emit('busy', false)
  batch.value = false
  start.value = props.entry.pull.recordId
  end.value = start.value
  target.value = props.entry.pull.targetId
  saving.value = false
  feedback.value = ''
}, {flush: 'sync'})
onScopeDispose(() => {
  beginScope()
  beginPreview()
  if (saving.value) emit('busy', false)
  saving.value = false
})

watch([request, () => props.entry, () => props.disabled], () => {
  beginPreview()
  preview.value = undefined
  working.value = false
  if (!saving.value && feedback.value !== 'refreshFailed' && feedback.value !== 'saved') feedback.value = ''
}, {flush: 'sync'})
watch(() => props.entry, entry => {
  if (!saving.value) target.value = entry.pull.targetId
  if (batch.value && !startOptions.value.length) setBatch(false)
  else if (batch.value && !saving.value) resetBounds()
})
function selectStart() {
  if (!endOptions.value.some(pull => pull.recordId === end.value)) end.value = endOptions.value[0]?.recordId ?? ''
}
function resetBounds() {
  const anchor = props.entry.pull.recordId
  if (!startOptions.value.some(pull => pull.recordId === start.value)) {
    start.value = startOptions.value.find(pull => pull.recordId === anchor)?.recordId
      ?? startOptions.value[startOptions.value.length - 1]?.recordId ?? ''
  }
  selectStart()
}
function setBatch(open: boolean) {
  if (open && !batch.value) resetBounds()
  batch.value = open
  if (!open) {
    start.value = props.entry.pull.recordId
    end.value = start.value
  }
}

watch(target, value => {
  if (value === DELETE_TARGET_CHANGE) setBatch(false)
}, {flush: 'sync'})

const date = computed(() => new Intl.DateTimeFormat(locale.value === 'kr' ? 'ko' : locale.value, {dateStyle: 'medium', timeStyle: 'medium'}))
const number = computed(() => new Intl.NumberFormat(locale.value === 'kr' ? 'ko' : locale.value))
const sameSecondOrder = computed(() => {
  const groups = new Map<number, string[]>()
  for (const pull of props.entry.banner.results ?? []) {
    const ids = groups.get(pull.timestamp) ?? []
    ids.push(pull.recordId)
    groups.set(pull.timestamp, ids)
  }
  const order = new Map<string, number>()
  for (const ids of groups.values()) {
    if (ids.length > 1) ids.forEach((id, index) => order.set(id, index + 1))
  }
  return order
})
function pullLabel(pull: PullTargetResult) {
  const when = pull.timestamp > 0 && pull.timestamp < 253402300800
    ? date.value.format(pull.timestamp * 1000) : t('selector.unknownDate')
  const name = pull.name || t('recordedPulls.itemId', {id: pull.itemId})
  const label = `${name} · ${when}`
  const order = sameSecondOrder.value.get(pull.recordId)
  return order ? t('pullReview.ordered', {pull: label, order: number.value.format(order)}) : label
}
function targetLabel(id: number) {
  if (id === UNSELECTED_TARGET) return t('pullReview.unselected')
  if (id < 0) return t('pullReview.unknown')
  return props.entry.banner.options.find(option => option.id === id)?.name || t('recordedPulls.itemId', {id})
}
const uncertain = computed(() => preview.value?.results.some(pull => pull.targetId > 0 && pull.targetId === pull.itemId && pull.outcome === 'unknown'))
const confirmationAction = computed(() => {
  const row = preview.value?.results[0]
  if (!row || preview.value?.request !== request.value || row.recordId !== props.entry.pull.recordId || row.itemId !== props.entry.pull.itemId || row.timestamp !== props.entry.pull.timestamp) return
  return standardNoGuaranteeAction(props.poolType, batch.value, row, target.value)
})
const submit = (input: typeof request.value, save: boolean) =>
  ReviewPullTargets(input.userId, input.poolType, input.bannerId, input.ids, input.targetId, save)

async function calculate(focus = true) {
  if (batch.value && batchDisclosure.value?.open === false) {
    setBatch(false)
    return
  }
  if (props.disabled || feedback.value === 'saved' || feedback.value === 'refreshFailed' || !canPreview.value || working.value || saving.value) return
  const latest = beginPreview()
  const active = inScope
  const input = request.value
  const current = () => active() && latest() && request.value === input && !props.disabled
  working.value = true
  preview.value = undefined
  feedback.value = ''
  try {
    const results = await submit(input, false)
    if (!current()) return
    if (matchesReviewResults(input.ids, results)) preview.value = {request: input, results}
    else feedback.value = 'previewFailed'
  } catch {
    if (current()) feedback.value = 'previewFailed'
  } finally {
    if (current()) {
      working.value = false
      await nextTick()
      if (focus && current()) previewStatus.value?.focus()
    }
  }
}

async function refresh(input: typeof request.value) {
  try {
    return await props.refresh(input.userId, input.poolType)
  } catch {
    return false
  }
}

async function save(refreshOnly = false, action?: NonNullable<typeof confirmationAction.value>) {
  if (batch.value && batchDisclosure.value?.open === false) {
    setBatch(false)
    return
  }
  const input = request.value
  if (saving.value || (refreshOnly
    ? feedback.value !== 'refreshFailed' && feedback.value !== 'confirmationFailed' && !props.loadFailed
    : props.disabled || working.value || preview.value?.request !== input || !canPreview.value || (action && action !== confirmationAction.value))) return
  const active = inScope
  const committed = !refreshOnly || feedback.value === 'refreshFailed'
  saving.value = true
  emit('busy', true)
  feedback.value = ''
  try {
    if (action) {
      await SetStandardNoGuarantee(input.userId, input.bannerId, input.ids[0], props.entry.pull.timestamp, input.targetId, action === 'confirmNoGuarantee')
    } else if (!refreshOnly) await submit(input, true)
    if (!active()) return
    preview.value = undefined
    const refreshed = await refresh(input)
    await nextTick()
    if (active()) {
      batch.value = false
      start.value = props.entry.pull.recordId
      end.value = start.value
      target.value = props.entry.pull.targetId
      feedback.value = committed ? (refreshed ? 'saved' : 'refreshFailed') : (refreshed ? '' : 'confirmationFailed')
    }
  } catch {
    if (active()) {
      preview.value = undefined
      feedback.value = action ? 'confirmationFailed' : 'saveFailed'
    }
  } finally {
    if (active()) {
      saving.value = false
      emit('busy', false)
      if (!committed && !props.disabled) void calculate(false)
      await nextTick()
      if (active()) saveStatus.value?.focus()
    }
  }
}

function editAgain() {
  feedback.value = ''
  void calculate(false)
  void nextTick(() => form.value?.querySelector('select')?.focus())
}
watch([request, () => props.entry, () => props.disabled], () => {
  if (!batch.value) void calculate(false)
}, {immediate: true, flush: 'post'})
</script>

<template>
  <form ref="form" class="target-review" @submit.prevent="calculate()">
    <fieldset v-if="feedback !== 'saved' && feedback !== 'refreshFailed' && !loadFailed && !disabled" :disabled="disabled || saving">
      <legend>{{ t('pullReview.question') }}</legend>
      <p class="detail-note">{{ t('pullReview.historyHelp') }}</p>
      <label>
        <span>{{ t('pullReview.selection') }}</span>
        <select v-model="target">
          <option :value="UNSELECTED_TARGET">{{ t('pullReview.unselected') }}</option>
          <option :value="UNKNOWN_TARGET">{{ t('pullReview.unknown') }}</option>
          <option v-if="entry.pull.reviewed" :value="DELETE_TARGET_CHANGE">{{ t('pullReview.reset') }}</option>
          <option v-if="entry.pull.targetId > 0 && !entry.banner.options.some(option => option.id === entry.pull.targetId)" :value="entry.pull.targetId" disabled>{{ targetLabel(entry.pull.targetId) }}</option>
          <option v-for="option in entry.banner.options" :key="option.id" :value="option.id">{{ targetLabel(option.id) }}</option>
        </select>
      </label>
      <details ref="batchDisclosure" v-if="startOptions.length && target !== DELETE_TARGET_CHANGE" :open="batch" @toggle="setBatch(($event.currentTarget as HTMLDetailsElement).open)">
        <summary>{{ t('pullReview.batch') }}</summary>
        <div v-if="batch" class="batch-bounds">
          <label><span>{{ t('pullReview.first') }}</span>
            <select v-model="start" @change="selectStart">
              <option v-for="pull in startOptions" :key="pull.recordId" :value="pull.recordId">{{ pullLabel(pull) }}</option>
            </select>
          </label>
          <label><span>{{ t('pullReview.last') }}</span>
            <select v-model="end">
              <option v-for="pull in endOptions" :key="pull.recordId" :value="pull.recordId">{{ pullLabel(pull) }}</option>
            </select>
          </label>
          <p role="status" class="detail-note">{{ t('pullReview.count', {count: number.format(selected.length)}) }}</p>
          <p class="review-warning">{{ t('pullReview.fullHistory') }}</p>
          <p v-if="overwritten" class="review-warning">{{ t('pullReview.overwrite', {count: number.format(overwritten)}) }}</p>
        </div>
      </details>
      <div v-if="batch || feedback === 'previewFailed' || feedback === 'saveFailed'" class="review-actions">
        <button type="submit" class="action-button" :aria-disabled="!canPreview || working">{{ t(working ? 'pullReview.previewing' : 'pullReview.preview') }}</button>
      </div>
      <p v-else-if="working" role="status">{{ t('pullReview.previewing') }}</p>
    </fieldset>
    <div v-if="preview" ref="previewStatus" tabindex="-1" class="review-preview" role="region" aria-live="polite" :aria-label="t('pullReview.results')">
      <strong v-if="batch">{{ t('pullReview.results') }}</strong>
      <ul v-if="batch">
        <li v-for="pull in preview.results" :key="pull.recordId">
          {{ pullLabel(pull) }} · {{ t(outcomeKey(pull.outcome), {odds: oddsFor(poolType)}) }}
        </li>
      </ul>
      <p v-else>{{ t('pullReview.singleResult', {outcome: t(outcomeKey(preview.results[0].outcome), {odds: oddsFor(poolType)})}) }}</p>
      <p v-if="confirmationAction === 'confirmNoGuarantee'" class="detail-note">{{ t('pullReview.confirmHelp') }}</p>
      <p v-else-if="confirmationAction === 'clearNoGuarantee' && preview.results[0].outcome === 'win'" class="detail-note">{{ t('pullReview.confirmedWin') }}</p>
      <p v-else-if="uncertain" class="review-warning">{{ t('pullReview.uncertain') }}</p>
    </div>
    <div v-if="preview" class="review-actions">
      <button type="button" class="action-button primary-action" :disabled="disabled || saving" @click="save()">{{ t('pullReview.save') }}</button>
      <button v-if="confirmationAction" type="button" class="action-button" :disabled="disabled || saving"
        @click="save(false, confirmationAction)">{{ t(`pullReview.${confirmationAction}`) }}</button>
    </div>
    <p v-if="feedback === 'previewFailed'" ref="previewStatus" tabindex="-1" role="alert" class="guide-error">{{ t('pullReview.previewFailed') }}</p>
    <p v-if="saving" role="status">{{ t('character.saving') }}</p>
    <p v-else-if="feedback && feedback !== 'previewFailed'" ref="saveStatus" tabindex="-1" :role="feedback === 'saved' ? 'status' : 'alert'"
      :class="feedback === 'saved' ? 'save-confirmation' : 'guide-error'">{{ t(`pullReview.${feedback}`) }}</p>
    <p v-if="loadFailed && !saving && feedback !== 'refreshFailed'" role="alert" class="guide-error">{{ t('pullReview.loadFailed') }}</p>
    <button v-if="feedback === 'refreshFailed' || feedback === 'confirmationFailed' || loadFailed" type="button" class="action-button" :disabled="saving" @click="save(true)">{{ t('guide.retry') }}</button>
    <button v-if="feedback === 'saved'" type="button" class="action-button" :disabled="disabled" @click="editAgain">{{ t('pullReview.action') }}</button>
  </form>
</template>

<style scoped>
.target-review { display:grid; gap:10px; padding:12px; margin-block:12px; border:1px solid var(--ui-border); border-radius:8px; background:var(--ui-surface) }
.target-review fieldset { min-width:0; display:grid; gap:8px }
.batch-bounds { display:grid; gap:8px; padding-block:8px }
.target-review summary { cursor:pointer; color:var(--ui-action); width:fit-content }
.target-review legend { font-weight:650 }
.target-review label { display:grid; gap:4px; min-width:0 }
.target-review select { min-height:44px; min-width:0; padding:6px 8px; border:1px solid var(--ui-control-border); border-radius:6px; background:var(--ui-input); color:var(--ui-text) }
.target-review :focus-visible { outline:2px solid var(--ui-focus); outline-offset:2px }
.review-actions { display:flex; flex-wrap:wrap; gap:8px }
.review-actions button { min-height:44px }
.review-actions [aria-disabled='true'] { opacity:.5; cursor:default }
.review-warning { color:var(--ui-warning) }
.review-preview { display:grid; gap:6px; padding:8px; border-radius:6px; background:var(--ui-raised) }
.review-preview ul { margin:0; padding-inline-start:1.2em }
</style>
