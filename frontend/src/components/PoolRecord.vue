<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {handler} from '../../wailsjs/go/models'
import {outcomeKey,oddsFor} from '../utils/itemHistory'
import PullTiming from './PullTiming.vue'
const props=defineProps<{record:handler.DisplayRecord; reviewable?: boolean}>()
const emit=defineEmits<{select:[record:handler.DisplayRecord, trigger:HTMLElement]; review:[record:handler.DisplayRecord, trigger:HTMLElement]}>()
const {t, locale}=useI18n()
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
</script>
<template>
 <component :is="reviewable ? 'article' : 'button'" class="pull-record" :class="{'selector-record':reviewable}"
   :type="reviewable ? undefined : 'button'" :aria-label="reviewable ? undefined : t('pullControl.details', controlParams)"
   :aria-haspopup="reviewable ? undefined : 'dialog'"
   @click="!reviewable && emit('select',props.record,$event.currentTarget as HTMLElement)">
  <span class="record-topline"><strong class="record-name">{{ record.Name }}</strong><strong class="record-count">{{ record.Count }} <small>{{ t('character.pullsUnit') }}</small></strong></span>
  <span class="record-date">{{ displayDate }}</span>
  <PullTiming :pool-type="record.PoolType" :count="record.Count" :uncertain="record.SequenceEstimated"/>
  <span v-if="reviewable || record.Outcome" class="outcome-pill" :class="`outcome-${record.Outcome || 'unknown'}`">{{ t(outcomeKey(record.Outcome),{odds:oddsFor(record.PoolType)}) }}</span>
  <span v-else-if="record.IsMissing && [3,4].includes(record.PoolType)" class="outcome-pill outcome-loss">{{ t(record.PoolType === 3 ? 'guide.lostDoll' : 'guide.lostWeapon') }}</span>
  <div v-if="reviewable" class="selector-actions">
   <button type="button" class="action-button review-result-button" aria-haspopup="dialog" :aria-label="t('pullControl.review', controlParams)" @click="emit('review',props.record,$event.currentTarget as HTMLElement)">{{ t('character.reviewLabel') }}</button>
   <button type="button" class="action-button details-button" aria-haspopup="dialog" :aria-label="t('pullControl.details', controlParams)" @click="emit('select',props.record,$event.currentTarget as HTMLElement)">{{ t('character.view') }} <span aria-hidden="true">→</span></button>
  </div>
  <span v-else class="record-action">{{ t('character.view') }} <span aria-hidden="true">→</span></span>
 </component>
</template>

<style scoped>
.selector-record, .selector-record:hover, .selector-record:active {
 background:var(--ui-surface);
 border-color:var(--ui-border);
 box-shadow:none;
 cursor:default;
}
.selector-actions { display:flex; flex-wrap:wrap; gap:8px; margin-top:auto; padding-top:4px }
.selector-actions button { min-height:44px; max-width:100%; white-space:normal; overflow-wrap:anywhere }
.selector-actions .details-button { border-color:var(--ui-control-border) }
.selector-actions .details-button:hover { border-color:var(--ui-action) }
</style>
