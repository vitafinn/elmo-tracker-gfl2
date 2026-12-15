<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {timingEstimate} from '../utils/luck'
const props=defineProps<{
 poolType:number,count:number,expanded?:boolean,uncertain?:boolean,showCount?:boolean,
 presentation?:'inline' | 'tile' | 'card',sharedCap?:boolean,
}>()
const {t,locale}=useI18n()
const estimate=computed(()=>props.uncertain ? null : timingEstimate(props.poolType,props.count))
const bandClass = computed(() => estimate.value ? `timing-${estimate.value.band}` : 'timing-unknown')
const number = computed(() => new Intl.NumberFormat(locale.value === 'kr' ? 'ko' : locale.value))
const countText = computed(() => `${props.uncertain ? '≈' : ''}${number.value.format(props.count)}`)
const countLabel = computed(() => {
 const hard = estimate.value?.hard
 return t('guide.pulls', {count: hard ? `${countText.value}/${number.value.format(hard)}` : countText.value})
})
const scale=computed(()=>{
 const hard = estimate.value?.hard
 if (!hard) return null

 const starts = {'typical': '100%', 'late': '100%', 'veryLate': '100%'}
 for (let pull = hard; pull > 0; pull--) {
  const band = timingEstimate(props.poolType, pull)?.band
  if (band === 'typical' || band === 'late' || band === 'veryLate') {
   starts[band] = `${100 * pull / hard}%`
  }
 }
 return {
  '--timing-typical-start': starts.typical,
  '--timing-late-start': starts.late,
  '--timing-very-late-start': starts.veryLate,
 }
})
const explanation=computed(()=>estimate.value ? t('luck.percentile',{percent:estimate.value.percentile.toFixed(1),count:props.count}) : t('luck.unavailable'))
</script>
<template>
 <span v-if="presentation === 'tile'" class="timing-tile-count" :class="bandClass">{{ countText }}</span>
 <template v-else>
  <strong v-if="showCount && !expanded && count > 0" class="timing-count"
   :class="[bandClass, {'timing-count--inline': presentation === 'inline'}]">
   <span v-if="sharedCap && estimate" aria-hidden="true">{{ countText }}</span>
   <span :class="{'sr-only': sharedCap && estimate}">{{ countLabel }}</span>
   <span v-if="estimate" class="timing-track" aria-hidden="true"
    :data-cap="presentation === 'card' ? estimate.hard : undefined"
    :style="presentation === 'card' ? {'--pull-cap': estimate.hard} : undefined">
    <span class="timing-fill" :style="{width: `${100 * count / estimate.hard}%`}"/>
   </span>
  </strong>
  <div v-if="uncertain && expanded" class="timing-detail">
   <strong>{{ t('uncertainty.timing') }}</strong><p>{{ t('uncertainty.timingDetail') }}</p>
  </div>
  <span v-else-if="uncertain" class="timing-badge timing-unknown" :title="t('uncertainty.timingDetail')">{{ t('uncertainty.timing') }}</span>
  <span v-else-if="!expanded && Math.abs(poolType) !== 5" class="timing-badge" :class="bandClass" :title="explanation + ' ' + t('luck.assumption')">
   <span aria-hidden="true" class="timing-dot"></span>{{ estimate ? t(`luck.${estimate.band}`) : t('luck.unrated') }}<span class="timing-context">{{ t('luck.timing') }}</span>
  </span>
  <div v-else-if="expanded && Math.abs(poolType) !== 5" class="timing-detail">
   <div class="timing-heading"><span class="timing-badge" :class="bandClass"><span aria-hidden="true" class="timing-dot"></span>{{ estimate ? t(`luck.${estimate.band}`) : t('luck.unrated') }}</span><span>{{ t('luck.estimated') }}</span></div>
   <template v-if="estimate">
    <p class="detail-note">{{ t('luck.pullScale',{count}) }}</p>
    <div class="timing-scale" :style="scale" role="img" :aria-label="explanation"><span class="timing-marker" :style="{left:`${100*count/estimate.hard}%`}"></span></div>
    <div class="timing-axis"><span>0</span><span>{{ t('guide.pulls',{count:estimate.hard}) }}</span></div>
   </template>
   <p>{{ explanation }}</p><p v-if="estimate" class="detail-note">{{ t('luck.softExplanation') }}</p>
  </div>
 </template>
</template>

<style scoped>
.timing-count { display:grid; justify-items:start; gap:.15rem; background:none; font-weight:650; font-variant-numeric:tabular-nums }
.timing-count--inline { display:inline-flex; align-items:center; flex-wrap:wrap; gap:.15em .45em }
.timing-track { display:block; inline-size:4.5em; max-inline-size:100%; block-size:6px; overflow:hidden; border:1px solid var(--ui-control-border); border-radius:6px; background:color-mix(in srgb, currentColor 16%, var(--ui-input)) }
.timing-count--inline .timing-track { inline-size:2.8em }
.timing-fill { display:block; block-size:100%; border-radius:inherit; background:currentColor }
.timing-tile-count { font-weight:700; font-variant-numeric:tabular-nums }

@media (forced-colors:active) {
 .timing-track { forced-color-adjust:none; border-color:CanvasText; background:Canvas }
 .timing-fill { background:CanvasText }
 .timing-tile-count { forced-color-adjust:none; color:CanvasText; background:Canvas; outline:1px solid CanvasText }
}
</style>
