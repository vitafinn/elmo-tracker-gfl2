<script setup lang="ts">
import {computed,ref,watch,nextTick} from 'vue'
import {useI18n} from 'vue-i18n'
import {handler} from '../../wailsjs/go/models'
import {GetItemHistory,GetDollWeaponHistory,SetSelectorOutcome} from '../../wailsjs/go/handler/App'
import {useUserStore} from '../store/userStore'
import {usePoolStore} from '../store/poolStore'
import {summarizeCopies,withFirstWeapon,outcomeKey,oddsFor} from '../utils/itemHistory'
import PullTiming from './PullTiming.vue'
import MilestoneLuck from './MilestoneLuck.vue'
const props = defineProps<{record:handler.DisplayRecord | null; review?:boolean}>()
const emit = defineEmits<{close:[]; closed:[]; details:[record:handler.DisplayRecord]}>()
const users=useUserStore(), pools=usePoolStore()
const {t,te}=useI18n()
const records=ref<handler.DisplayRecord[]>([])
const content=ref<HTMLElement|null>(null)
const selectedIndex=computed(()=>records.value.findIndex(pull=>pull.ID===props.record?.ID))
const showSummary=()=>content.value?.closest('.el-dialog__body')?.scrollTo({top:0})
const locate=async()=>{
 await nextTick()
 const element=content.value?.querySelector<HTMLElement>('.selected-copy')
 element?.scrollIntoView({block:'center',behavior:'instant'})
 element?.focus({preventScroll:true})
}
const weaponLookup=ref<{status:'ready'; history:handler.DollWeaponHistory|null} | {status:'error'; message:string} | null>(null)
const weapon=computed(()=>weaponLookup.value?.status==='ready' ? weaponLookup.value.history : null)
const loading=ref(false), error=ref(''), saving=ref(false)
const committed=ref(false)
const editing=ref<string|null>(null), choice=ref('auto')
const savedCopy=ref<string|null>(null),failedCopy=ref<string|null>(null)
let generation=0
const load=async(background=false, expectedCopy?:string)=>{
  const request=++generation
  if(!props.record || !users.userId) return
  if(!background)loading.value=true; error.value=''
  try {
    const [history,related]=await Promise.allSettled([
      GetItemHistory(users.userId,props.record.ItemID),
      !props.review && props.record.ItemType===10 ? GetDollWeaponHistory(users.userId,props.record.ItemID) : Promise.resolve(null)
    ])
    if(request!==generation)return false
    const refreshed=history.status==='fulfilled' && (!expectedCopy || !!history.value?.some(pull=>pull.ID===expectedCopy))
    if(history.status==='rejected') error.value=String(history.reason)
    else if(refreshed) records.value=history.value || []
    weaponLookup.value=related.status==='fulfilled'
      ? {status:'ready',history:related.value}
      : {status:'error',message:String(related.reason)}
    return refreshed
  }
  catch(err) { if(request===generation) error.value=String(err) }
  finally { if(request===generation) loading.value=false }
}
const reviewCopy=computed(() => props.review && props.record
 ? records.value.find(pull => pull.ID===props.record?.ID) ?? props.record
 : null)
const visibleCopies=computed(() => reviewCopy.value ? [reviewCopy.value] : records.value)
const totals=computed(()=>summarizeCopies(records.value))
const pullsRange = (low: number, high: number) => low === high
  ? t('guide.pulls', {count:low}) : t('acquisition.range', {low, high})
const paired=computed(()=>withFirstWeapon(records.value,weapon.value?.Records || []))
const weaponRarityEstimated=computed(()=>totals.value.rarityEstimated || weaponCoverage.value.rarityEstimated)
const weaponCoverage=computed(()=>summarizeCopies((weapon.value?.Records || []).slice(0,paired.value.v6r6!==null ? 6 : 1)))
const isDoll=computed(()=>props.record?.ItemType===10)
const hasSelector=computed(()=>records.value.some(pull=>[6,7,-6,-7].includes(pull.PoolType)))
const label=(record:handler.DisplayRecord)=>t(outcomeKey(record.Outcome),{odds:oddsFor(record.PoolType)})
const category=(type:number)=>te(`gacha.type.${type}`)?t(`gacha.type.${type}`):t('gacha.unknownType',{id:type})
const options=['auto','win','loss','initial','guaranteed','unknown']
const isSelector=(record:handler.DisplayRecord)=>[6,7,-6,-7].includes(record.PoolType)
const isAutomatic=(record:handler.DisplayRecord)=>!record.Annotation || record.Annotation==='auto'
const focusEditor=()=>content.value?.querySelector<HTMLElement>('.outcome-editor legend')?.focus()
const clearFeedback=()=>{
 committed.value=false
 savedCopy.value=null
 failedCopy.value=null
 error.value=''
}
const startEdit=(record:handler.DisplayRecord)=>{
 editing.value=record.ID
 choice.value=options.includes(record.Annotation) ? record.Annotation : 'auto'
 clearFeedback()
}
watch(()=>[props.record?.ID,props.review,users.userId],()=>{
 generation++
 records.value=[]; weaponLookup.value=null; loading.value=false
 editing.value=null; clearFeedback()
 if(reviewCopy.value) startEdit(reviewCopy.value)
 else void load()
},{immediate:true})
const openEditor=async(record:handler.DisplayRecord)=>{
 startEdit(record)
 await nextTick()
 focusEditor()
}
const cancelEdit=async(event:Event)=>{
 if(props.review){ close(); return }
 const row=(event.currentTarget as HTMLElement).closest('.copy-row')
 editing.value=null; failedCopy.value=null; error.value=''
 await nextTick()
 row?.querySelector<HTMLElement>('.review-result-button')?.focus()
}
const focusReviewContext=()=>content.value?.querySelector<HTMLElement>('.review-context')?.focus({preventScroll:true})
const onDialogOpen=()=>{
 showSummary()
 if(props.review)focusReviewContext()
}
const save=async(record:handler.DisplayRecord)=>{
 if(!users.userId || saving.value) return
 const account=users.userId,item=props.record?.ID,review=props.review
 const current=()=>account===users.userId && item===props.record?.ID && review===props.review
 const scroller=content.value?.closest('.el-dialog__body')
 const row=Array.from(content.value?.querySelectorAll<HTMLElement>('[data-copy-id]') || []).find(el=>el.dataset.copyId===record.ID)
 const anchor=row?.querySelector<HTMLElement>('.review-result-button')
 const before=anchor?.getBoundingClientRect().top
 saving.value=true;error.value='';failedCopy.value=null
 try {
  committed.value=false
  await SetSelectorOutcome(account,record.ID,choice.value)
  if(!current()) return
  committed.value=true
  const refreshed=await load(true,record.ID)
  if(!current()) return
  await pools.updatePoolInfo(true)
  if(!current()) return
  if(refreshed && !pools.loadError){
   editing.value=null; savedCopy.value=record.ID
  } else failedCopy.value=record.ID
 } catch(err) {
  if(current()){ error.value=String(err); failedCopy.value=record.ID }
 } finally {
  saving.value=false
  await nextTick()
  if(current()){
   const succeeded=savedCopy.value===record.ID
   if(anchor?.isConnected){
    if(scroller && before!==undefined)scroller.scrollTop+=anchor.getBoundingClientRect().top-before
    if(succeeded)anchor.focus({preventScroll:true})
   }
   if(review && succeeded)showSummary()
   if(!succeeded || review){
    content.value?.querySelector<HTMLElement>(succeeded ? '.review-saved' : '.outcome-editor [role="alert"]')?.focus()
   }
  }
 }
}
const openDetails=async(record:handler.DisplayRecord)=>{
 if(saving.value)return
 emit('details',record)
 await nextTick()
 if(!props.review && props.record?.ID===record.ID){
  showSummary()
  content.value?.querySelector<HTMLElement>('.detail-scope')?.focus({preventScroll:true})
 }
}
const close=(done?:()=>void)=>{if(saving.value)return;generation++;emit('close');done?.()}
</script>
<template>
 <el-dialog :model-value="!!record" class="import-dialog character-dialog" modal-class="app-dialog-overlay" align-center append-to-body :width="review ? 740 : 850" :title="record?.Name" :before-close="close" :close-on-click-modal="!saving" @opened="onDialogOpen" @closed="emit('closed')" @update:model-value="(value:boolean)=>{if(!value)close()}">
  <div class="character-content" ref="content">
   <template v-if="!review">
   <p v-if="selectedIndex>=0" class="detail-note">{{ t('copyLocation.selected',{number:selectedIndex+1,total:records.length}) }}</p>
   <p class="detail-scope" tabindex="-1">{{ t('character.scope') }}</p>
   <p v-if="loading" role="status">{{ t('guide.loading') }}</p>
   <template v-else-if="records.length">
    <div class="character-metrics">
     <div><span>{{ t('character.copies') }}</span><strong>{{ totals.copies }}</strong></div>
     <div v-if="isDoll"><span>{{ t('character.vertebrae') }}</span><strong>V{{ Math.min(totals.duplicates,6) }}</strong></div>
     <div class="acquisition-total"><span>{{ t('acquisition.total') }}</span><strong>{{ totals.acquisition }}</strong></div>
     <div><span>{{ t('acquisition.average') }}</span><strong>{{ totals.acquisitionAverage.toFixed(1) }}</strong></div>
    </div>
    <p v-if="totals.rarityEstimated" class="cost-caveat">{{ t('uncertainty.cost') }}</p>
    <section class="cost-overview">
      <div class="cost-legend"><span><i class="direct-swatch"></i>{{ t('acquisition.direct') }} <strong>{{ totals.pulls }}</strong></span><span><i class="loss-swatch"></i>{{ t('acquisition.losses') }} <strong>{{ totals.lossPulls }}</strong></span></div>
      <div v-if="totals.acquisition" class="cost-bar" role="img" :aria-label="t('acquisition.split',{direct:totals.pulls,loss:totals.lossPulls,total:totals.acquisition})"><span class="direct-segment" :style="{width:100*totals.pulls/totals.acquisition+'%'}"></span><span class="loss-segment" :style="{width:100*totals.lossPulls/totals.acquisition+'%'}"></span></div>
      <dl class="cost-ranges">
        <div><dt>{{ t('acquisition.costRange') }}</dt><dd>{{ pullsRange(totals.cheapest, totals.highest) }}</dd></div>
        <div><dt>{{ t('acquisition.sequenceRange') }}</dt><dd>{{ pullsRange(totals.shortestSequence, totals.longestSequence) }}</dd></div>
      </dl>
      <section v-if="totals.highestRecord?.PreviousLoss" class="highest-copy-cost">
        <h4>{{ t('acquisition.highestCopy') }}</h4>
        <dl>
          <div><dt>{{ t('acquisition.previousLoss') }} · <strong>{{ totals.highestRecord.PreviousLoss.Name }}</strong></dt><dd>{{ t('guide.pulls', {count:totals.highestRecord.PreviousLoss.Count}) }}</dd></div>
          <div><dt>{{ t('acquisition.obtained') }} · <strong>{{ record?.Name }}</strong></dt><dd>{{ t('guide.pulls', {count:totals.highestRecord.Count}) }}</dd></div>
          <div class="highest-copy-total"><dt>{{ t('acquisition.highestTotal') }}</dt><dd>{{ t('guide.pulls', {count:totals.highest}) }}</dd></div>
        </dl>
        <p v-if="!['linked','recordedLoss'].includes(totals.highestRecord.CostBasis)" class="detail-note">{{ t('acquisition.basis.' + totals.highestRecord.CostBasis) }}</p>
      </section>
    </section>
    <section v-if="isDoll" class="weapon-panel">
      <header class="weapon-heading"><h3>{{ t('weapon.title') }}</h3><span class="detail-note" v-if="weapon?.ItemID">{{ t('weapon.source') }}</span></header>
      <template v-if="weapon?.ItemID">
        <p class="weapon-name">{{ weapon.Name }}</p>
        <template v-if="paired.first">
          <div class="character-metrics">
            <div><span>{{ t('weapon.first') }}</span><strong>{{ paired.weaponCost }} <small>{{ t('character.pullsUnit') }}</small></strong></div>
            <div class="acquisition-total"><span>{{ t('weapon.combined',{level:paired.level}) }}</span><strong>{{ paired.combined }} <small>{{ t('character.pullsUnit') }}</small></strong></div>
            <div v-if="paired.v6r6!==null" class="acquisition-total"><span>{{ t('weapon.v6r6') }}</span><strong>{{ paired.v6r6 }} <small>{{ t('character.pullsUnit') }}</small></strong></div>
          </div>
          <p v-if="weaponRarityEstimated" class="cost-caveat">{{ t('uncertainty.cost') }}</p>
          <p class="weapon-equation">{{ t('weapon.formula',{doll:paired.dollCost,weapon:paired.weaponCost,total:paired.combined}) }}</p>
          <p v-if="paired.v6r6!==null" class="detail-note">{{ t('weapon.v6r6Note') }}</p>
          <p v-if="paired.first.CostBasis && paired.first.CostBasis!=='direct'" :class="['linked','recordedLoss'].includes(paired.first.CostBasis)?'detail-note':'cost-caveat'">{{ t(`acquisition.basis.${paired.first.CostBasis}`,{count:paired.first.PreviousLoss?.Count,odds:oddsFor(paired.first.PoolType)}) }}</p>
          <p v-if="weaponCoverage.estimates || weaponCoverage.unknown" class="cost-caveat">{{ t('acquisition.coverage',{estimates:weaponCoverage.estimates,unknown:weaponCoverage.unknown}) }}</p>
          <details><summary>{{ t('weapon.history') }} · {{ t('weapon.copies',{count:weapon.Records.length}) }}</summary>
            <article v-for="(copy,index) in weapon.Records" :key="copy.ID" class="weapon-copy">
              <header><strong>{{ t('character.copy',{count:index+1}) }}</strong><strong>{{ t('guide.pulls',{count:copy.AcquisitionCount || copy.Count}) }}</strong></header>
              <p class="detail-note">{{ new Date(copy.Timestamp*1000).toLocaleDateString($i18n.locale==='kr'?'ko':$i18n.locale) }} · {{ copy.BannerName || category(copy.PoolType) }}</p>
              <p v-if="copy.PreviousLoss" class="weapon-loss">{{ t('weapon.loss',{count:copy.PreviousLoss.Count,name:copy.PreviousLoss.Name}) }} +</p>
              <p>{{ t('weapon.sequence',{count:copy.Count}) }}</p>
              <p v-if="copy.CostBasis && copy.CostBasis!=='direct'" class="detail-note">{{ t(`acquisition.basis.${copy.CostBasis}`,{count:copy.PreviousLoss?.Count,odds:oddsFor(copy.PoolType)}) }}</p>
              <PullTiming :pool-type="copy.PoolType" :count="copy.Count" :uncertain="copy.SequenceEstimated"/>
            </article>
          </details>
          <p class="detail-note">{{ t('weapon.note') }}</p>
        </template>
        <p v-else class="detail-note">{{ t('weapon.noRecords') }}</p>
      </template>
      <div v-else-if="weaponLookup?.status==='error'" class="weapon-error">
        <p role="alert">{{ t('weapon.failed') }}</p>
        <button type="button" class="action-button" @click="load()">{{ t('guide.retry') }}</button>
        <details><summary>{{ t('guide.technical') }}</summary><p>{{ weaponLookup.message }}</p></details>
      </div>
      <p v-else-if="weaponLookup?.status==='ready'" class="detail-note">{{ t('weapon.noLink') }}</p>
    </section>
    <MilestoneLuck v-if="isDoll" :key="record?.ItemID" :dolls="records" :weapons="weapon?.Records || []"/>
    <p class="detail-note">{{ t('acquisition.note') }}</p>
    <p v-if="totals.estimates || totals.unknown" class="cost-caveat">{{ t('acquisition.coverage',{estimates:totals.estimates,unknown:totals.unknown}) }}</p>
    <details class="help-panel"><summary>{{ t('character.howCalculated') }}</summary>
      <p v-if="isDoll" class="detail-note mt-3">{{ t('character.vertebraeNote',{count:totals.duplicates}) }}</p>
      <p class="detail-note mt-3">{{ t('acquisition.method') }}</p>
      <p class="detail-note mt-3">{{ t('luck.assumption') }}</p>
      <p class="detail-note mt-3">{{ t('luck.model') }}</p>
      <p class="detail-note mt-3">{{ t('luck.bands') }}</p>
      <p class="detail-note mt-3">{{ t('luck.chart') }}</p>
    </details>
    <h3 class="section-heading">{{ t('character.history') }}</h3>
    <aside v-if="hasSelector" class="result-review-note"><strong>{{ t('character.reviewTitle') }}</strong><p>{{ t('character.editHint') }}</p></aside>
   </template>
   <p v-else-if="!loading && !error">{{ t('guide.noRecords') }}</p>
   <div v-if="error && !failedCopy" class="guide-error" role="alert"><p>{{ t('character.failed') }}</p><button class="action-button" :disabled="saving" @click="load()">{{ t('guide.retry') }}</button><details><summary>{{ t('guide.technical') }}</summary>{{ error }}</details></div>
   </template>
   <template v-if="review || !loading">
    <article v-for="(pull,index) in visibleCopies" :key="pull.ID" :data-copy-id="pull.ID" tabindex="-1" :class="review ? 'review-copy' : ['copy-row',{'selected-copy':pull.ID===record?.ID}]">
     <div v-if="review" class="review-context" tabindex="-1">
      <p>{{ pull.BannerName || category(pull.PoolType) }} · {{ t('selector.banner',{id:pull.BannerID}) }}</p>
      <p class="detail-note">{{ pull.Timestamp ? new Date(pull.Timestamp*1000).toLocaleString($i18n.locale==='kr'?'ko':$i18n.locale) : t('selector.unknownDate') }}</p>
      <p class="detail-note">{{ t('character.currentLabel',{label:label(pull),source:t(isAutomatic(pull) ? 'selector.outcome.auto' : 'character.manual')}) }}</p>
      <p v-if="isAutomatic(pull)" class="detail-note">{{ t('character.autoReview') }}</p>
     </div>
     <template v-else>
     <span v-if="pull.ID===record?.ID" class="selected-copy-badge">{{ t('copyLocation.badge') }}</span>
     <header><div><strong>{{ t('character.copy',{count:index+1}) }}</strong><span class="copy-date">{{ new Date(pull.Timestamp*1000).toLocaleString($i18n.locale==='kr'?'ko':$i18n.locale) }}</span></div><div class="copy-total"><strong class="copy-cost">{{ t('guide.pulls',{count:pull.AcquisitionCount || pull.Count}) }}</strong><small>{{ t('acquisition.copyTotal') }}</small></div></header>
     <p class="copy-category">{{ pull.BannerName || category(pull.PoolType) }} · {{ t('selector.banner',{id:pull.BannerID}) }}</p>
     <div v-if="pull.PreviousLoss" class="acquisition-chain">
       <div class="loss-step"><span>{{ t('acquisition.previousLoss') }}</span><strong>{{ pull.PreviousLoss.Name }}</strong><b>{{ t('guide.pulls',{count:pull.PreviousLoss.Count}) }}</b><small>{{ t('selector.banner',{id:pull.PreviousLoss.BannerID}) }}</small></div>
       <span class="chain-plus" aria-hidden="true">+</span>
       <div class="obtained-step"><span>{{ t('acquisition.obtained') }}</span><strong>{{ pull.Name }}</strong><b>{{ t('guide.pulls',{count:pull.Count}) }}</b></div>
     </div>
     <p v-if="pull.CostBasis && pull.CostBasis !== 'direct'" :class="['detail-note','cost-basis',{'cost-caveat':!['linked','recordedLoss'].includes(pull.CostBasis)}]">{{ t(`acquisition.basis.${pull.CostBasis}`,{count:pull.PreviousLoss?.Count,odds:oddsFor(pull.PoolType)}) }}</p>
     <PullTiming :pool-type="pull.PoolType" :count="pull.Count" :uncertain="pull.SequenceEstimated" expanded/>
     <div v-if="isSelector(pull)" class="copy-outcome">
      <span class="outcome-pill" :class="`outcome-${pull.Outcome}`">{{ label(pull) }}</span>
      <span class="detail-note">{{ t(isAutomatic(pull) ? 'selector.outcome.auto' : 'character.manual') }}</span>
      <button type="button" class="action-button review-result-button" :disabled="saving" :aria-expanded="editing===pull.ID" @click="openEditor(pull)">{{ t('character.correct') }} <span aria-hidden="true">✎</span></button>
     </div>
     <p v-if="isSelector(pull) && isAutomatic(pull)" class="detail-note">{{ t('character.autoReview') }}</p>
     </template>
     <form v-if="editing===pull.ID" class="outcome-editor" @submit.prevent="save(pull)">
      <fieldset :disabled="saving"><legend tabindex="-1">{{ t('character.question') }}</legend>
       <div class="outcome-choices"><label v-for="option in options" :key="option" class="outcome-option" :class="{chosen:choice===option}">
        <input v-model="choice" type="radio" :value="option" :name="`outcome-${pull.ID}`" :aria-labelledby="`label-${pull.ID}-${option}`" :aria-describedby="`help-${pull.ID}-${option}`">
        <span><strong :id="`label-${pull.ID}-${option}`">{{ t(`selector.outcome.${option}`) }}</strong><small :id="`help-${pull.ID}-${option}`">{{ t(`character.optionHelp.${option}`) }}</small></span>
       </label></div>
      </fieldset>
      <p class="detail-note outcome-save-help">{{ t('character.saveNote') }}</p>
      <p v-if="failedCopy===pull.ID" class="guide-error" role="alert" tabindex="-1">{{ t(committed ? 'character.labelRefreshFailed' : 'character.failed') }} {{ error }}</p>
      <div class="editor-actions">
       <button class="action-button primary-action" type="submit" :disabled="saving">{{ t(saving?'character.saving':'character.save') }}</button>
       <button type="button" class="action-button" :disabled="saving" @click="cancelEdit">{{ t('character.cancel') }}</button>
       <button v-if="review" type="button" class="action-button details-button" :disabled="saving" @click="openDetails(pull)">{{ t('character.view') }}</button>
      </div>
     </form>
     <p v-if="savedCopy===pull.ID" class="save-confirmation" :class="{'review-saved':review}" :tabindex="review ? -1 : undefined" role="status">✓ {{ t('character.saved') }}</p>
     <div v-if="review && savedCopy===pull.ID" class="editor-actions">
      <button type="button" class="action-button primary-action" @click="openDetails(pull)">{{ t('character.view') }}</button>
      <button type="button" class="action-button" @click="close()">{{ t('character.done') }}</button>
     </div>
    </article>
   </template>

  </div>
  <template #footer v-if="!review && selectedIndex>=0"><div class="copy-bottom-nav"><button class="text-link" @click="showSummary">{{ t('copyLocation.summary') }}</button><button class="copy-bubble" @click="locate"><span aria-hidden="true">↥</span>{{ t('copyLocation.jump') }} <small>#{{ selectedIndex+1 }}</small></button></div></template>
 </el-dialog>
</template>

<style scoped>
.character-content { min-width:0; overflow-wrap:anywhere; gap:clamp(12px, 2vw, 18px) }
.character-metrics { grid-template-columns:repeat(auto-fit,minmax(min(9rem,100%),1fr)) }
.character-metrics > div { min-width:0; padding:clamp(10px, 2vw, 16px) }
.character-metrics span { min-height:0 }
.cost-overview, .weapon-panel, .copy-row { padding:clamp(10px, 2.5vw, 18px) }
.cost-legend, .cost-ranges { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(10rem,100%),1fr)); font-size:calc(14px * var(--text-scale)); color:var(--ui-muted) }
.cost-legend > span { flex-wrap:wrap }
.cost-legend i { flex:none }
.cost-ranges { gap:14px; margin:0; padding-top:14px; border-top:1px solid var(--ui-border) }
.cost-ranges dd { margin:3px 0 0; color:var(--ui-text); font-size:calc(17px * var(--text-scale)); font-weight:650; font-variant-numeric:tabular-nums }
.highest-copy-cost { display:grid; gap:8px; margin-top:14px; padding:12px; border-radius:8px; background:var(--ui-input) }
.highest-copy-cost h4 { font-weight:650; color:var(--ui-text) }
.highest-copy-cost dl { margin:0 }
.highest-copy-cost dl > div { display:flex; justify-content:space-between; flex-wrap:wrap; gap:3px 12px; padding:6px 0 }
.highest-copy-cost dt strong, .highest-copy-cost dd { color:var(--ui-text) }
.highest-copy-cost dd { font-weight:650; font-variant-numeric:tabular-nums }
.highest-copy-cost .highest-copy-total { border-top:1px solid var(--ui-border); font-weight:650; color:var(--ui-text) }
.copy-row header, .weapon-copy header { flex-wrap:wrap; gap:8px }
.copy-total { text-align:start }
.acquisition-chain { display:grid; grid-template-columns:minmax(0,1fr) auto minmax(0,1fr) }
.weapon-error { display:grid; justify-items:start; gap:8px }
.weapon-error [role=alert] { color:var(--ui-warning) }
.editor-actions .details-button, .outcome-choices .outcome-option { border-color:var(--ui-control-border) }
.editor-actions .details-button:hover, .outcome-choices .outcome-option:is(:hover,.chosen) { border-color:var(--ui-action) }
.save-confirmation { color:var(--ui-success); background:var(--ui-success-bg); border:1px solid var(--ui-success-border) }
@media (max-width: 480px) {
 .acquisition-chain { grid-template-columns:minmax(0,1fr); gap:4px }
 .acquisition-chain .chain-plus { justify-self:center }
}
.review-context { display:grid; gap:4px; overflow-wrap:anywhere }
.review-copy .outcome-editor { padding:clamp(10px, 2vw, 18px) }
.outcome-editor legend:focus-visible { outline:2px solid var(--ui-focus); outline-offset:3px }
.outcome-choices .outcome-option { align-items:flex-start; overflow-wrap:anywhere }
.outcome-choices .outcome-option input { margin-top:4px }
.editor-actions { flex-wrap:wrap }
.editor-actions button { min-height:44px }
</style>
