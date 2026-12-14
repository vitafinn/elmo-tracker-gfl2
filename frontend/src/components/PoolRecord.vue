<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {handler} from '../../wailsjs/go/models'
import {canOpenPull,openPullRow,outcomeKey,oddsFor} from '../utils/itemHistory'
import {isRecordedPullId} from '../utils/pullReview'
import PullTiming from './PullTiming.vue'
import RewardIcon from './RewardIcon.vue'
const props=defineProps<{record:handler.DisplayRecord; reviewable?: boolean; summary?: boolean}>()
const emit=defineEmits<{select:[record:handler.DisplayRecord, trigger:HTMLElement]; review:[record:handler.DisplayRecord, trigger:HTMLElement]}>()
const {t, locale}=useI18n()
const canReview = computed(() => props.reviewable && isRecordedPullId(props.record.ID))
const isCard = computed(() => canReview.value || props.summary)
const ordinaryLoss = computed(() => props.record.IsMissing && [3,4].includes(props.record.PoolType))
const language = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const pullTime = computed(() => {
 const date = new Date(props.record.Timestamp * 1000)
 return props.record.Timestamp > 0 && Number.isFinite(date.getTime()) ? date : null
})
const displayDate = computed(() => pullTime.value?.toLocaleDateString(language.value) ?? t('selector.unknownDate'))
const controlParams = computed(() => ({
 name: props.record.Name,
 date: pullTime.value?.toLocaleString(language.value, {dateStyle:'medium', timeStyle:'medium'}) ?? t('selector.unknownDate'),
 count: new Intl.NumberFormat(language.value).format(props.record.Count),
}))
function select(event: MouseEvent) {
 if (canOpenPull(event)) emit('select', props.record, event.currentTarget as HTMLElement)
}
</script>
<template>
 <component :is="isCard ? 'article' : 'button'" class="pull-record" :class="{'selector-record':canReview, 'pull-row':isCard}"
   :type="isCard ? undefined : 'button'" :aria-label="isCard ? undefined : t('pullControl.details', controlParams)"
   :aria-haspopup="isCard ? undefined : 'dialog'" @click="isCard ? openPullRow($event) : select($event)">
  <span class="record-topline">
   <span class="record-label">
    <RewardIcon :item-id="record.ItemID" :item-type="record.ItemType"/>
    <button v-if="isCard" type="button" class="record-name record-detail-trigger" data-pull-trigger aria-haspopup="dialog"
      :aria-label="t('pullControl.details', controlParams)" @click.stop="select">
     <span>{{ record.Name }}</span><span class="pull-chevron" aria-hidden="true"/>
    </button>
    <strong v-else class="record-name">{{ record.Name }} <span class="pull-chevron" aria-hidden="true"/></strong>
   </span>
   <strong class="record-count">{{ record.Count }} <small>{{ t('character.pullsUnit') }}</small></strong>
  </span>
  <span class="record-date">{{ displayDate }}</span>
  <PullTiming :pool-type="record.PoolType" :count="record.Count" :uncertain="record.SequenceEstimated"/>
  <span v-if="canReview || record.Outcome || ordinaryLoss" class="record-result">
   <span v-if="canReview || record.Outcome" class="outcome-pill" :class="`outcome-${record.Outcome || 'unknown'}`">{{ t(outcomeKey(record.Outcome),{odds:oddsFor(record.PoolType)}) }}</span>
   <span v-else class="outcome-pill outcome-loss">{{ t(record.PoolType === 3 ? 'guide.lostDoll' : 'guide.lostWeapon') }}</span>
   <button v-if="canReview" type="button" class="action-button review-result-button" aria-haspopup="dialog"
     :aria-label="t('pullControl.review', controlParams)" @click.stop="emit('review',props.record,$event.currentTarget as HTMLElement)">{{ t('pullReview.action') }}</button>
  </span>
 </component>
</template>

<style scoped>
.selector-record, .selector-record:hover, .selector-record:active {
 background:var(--ui-surface);
 border-color:var(--ui-border);
 box-shadow:none;
 cursor:pointer;
}
.pull-row:hover { border-color:var(--ui-action) }
.pull-row:has(button:focus-visible) { background:var(--ui-selected); border-color:var(--ui-action); outline:2px solid var(--ui-focus); outline-offset:2px }
.record-topline { align-items:center; flex-wrap:wrap; gap:.25rem .65rem }
.record-label { display:flex; align-items:center; gap:.4rem; flex:1 1 8rem; min-width:0 }
.record-count { margin-inline-start:auto }
.record-detail-trigger { display:inline-flex; align-items:center; gap:.4rem; min-width:0; min-height:2rem; text-align:start; cursor:pointer }
.record-name .pull-chevron { flex:none; color:var(--ui-action); margin-inline:0 .2em }
.record-detail-trigger:hover,.record-detail-trigger:focus-visible { color:var(--ui-action); text-decoration:underline; text-underline-offset:.2rem }
.record-detail-trigger:focus-visible { outline:2px solid var(--ui-focus); outline-offset:3px }
.record-result { display:flex; align-items:center; flex-wrap:wrap; gap:.35rem .6rem; margin-top:auto }
.record-result .outcome-pill { align-self:center }
.review-result-button { min-height:2rem; max-width:100%; padding:.25rem .65rem; white-space:normal; overflow-wrap:anywhere }
</style>
