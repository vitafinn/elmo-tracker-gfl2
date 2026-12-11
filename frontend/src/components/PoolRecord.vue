<script setup lang="ts">
import {useI18n} from 'vue-i18n'
import {handler} from '../../wailsjs/go/models'
import {outcomeKey,oddsFor} from '../utils/itemHistory'
import PullTiming from './PullTiming.vue'
const props=defineProps<{record:handler.DisplayRecord; reviewable?: boolean}>()
const emit=defineEmits<{select:[record:handler.DisplayRecord]; review:[record:handler.DisplayRecord]}>()
const {t}=useI18n()
</script>
<template>
 <component :is="reviewable ? 'article' : 'button'" class="pull-record" :class="{'selector-record':reviewable}"
   :type="reviewable ? undefined : 'button'" :aria-label="reviewable ? record.Name : t('character.open',{name:record.Name})"
   :aria-haspopup="reviewable ? undefined : 'dialog'"
   @click="!reviewable && emit('select',props.record)">
  <span class="record-topline"><strong class="record-name">{{ record.Name }}</strong><strong class="record-count">{{ record.Count }} <small>{{ t('character.pullsUnit') }}</small></strong></span>
  <span class="record-date">{{ record.Timestamp ? new Date(record.Timestamp*1000).toLocaleDateString($i18n.locale==='kr'?'ko':$i18n.locale) : t('selector.unknownDate') }}</span>
  <PullTiming :pool-type="record.PoolType" :count="record.Count" :uncertain="record.SequenceEstimated"/>
  <span v-if="reviewable || record.Outcome" class="outcome-pill" :class="`outcome-${record.Outcome || 'unknown'}`">{{ t(outcomeKey(record.Outcome),{odds:oddsFor(record.PoolType)}) }}</span>
  <span v-else-if="record.IsMissing && [3,4].includes(record.PoolType)" class="outcome-pill outcome-loss">{{ t(record.PoolType === 3 ? 'guide.lostDoll' : 'guide.lostWeapon') }}</span>
  <div v-if="reviewable" class="selector-actions">
   <button type="button" class="action-button review-result-button" aria-haspopup="dialog" @click="emit('review',props.record)">{{ t('character.reviewLabel') }}</button>
   <button type="button" class="action-button details-button" aria-haspopup="dialog" :aria-label="t('character.open',{name:record.Name})" @click="emit('select',props.record)">{{ t('character.view') }} <span aria-hidden="true">→</span></button>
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
