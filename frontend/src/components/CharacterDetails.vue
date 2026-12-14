<script setup lang="ts">
import {computed,ref,watch,nextTick} from 'vue'
import {useI18n} from 'vue-i18n'
import {handler} from '../../wailsjs/go/models'
import {GetItemHistory,GetDollWeaponHistory,SetSelectorOutcome} from '../../wailsjs/go/handler/App'
import {useUserStore} from '../store/userStore'
import {usePoolStore} from '../store/poolStore'
import {summarizeCopies,withFirstWeapon,outcomeKey,oddsFor} from '../utils/itemHistory'
import CopyAcquisition from './CopyAcquisition.vue'
import PullTiming from './PullTiming.vue'
import {characterDetailsMessages} from '../i18n/characterDetails'
import RewardIcon from './RewardIcon.vue'
import MilestoneLuck from './MilestoneLuck.vue'
import PullTargetReview from './PullTargetReview.vue'
import {eligibleReviewPull, isRecordedPullId, isSelectorReviewPool, type ReviewBanner} from '../utils/pullReview'
import {STANDARD_TARGET_POOL} from '../utils/bannerTargets'
const props = defineProps<{
 record: handler.DisplayRecord | null; review?: boolean;
 reviewEntry?: (record: handler.DisplayRecord) => ReviewBanner | undefined;
 targetState?: (type: number) => 'loading' | 'ready' | 'failed';
 refreshTargets?: (userId: number, type: number, requireCatalog?: boolean) => Promise<boolean>;
 retryTargets?: (type: number, force: boolean) => Promise<boolean>;
}>()
const emit = defineEmits<{close:[]; closed:[]; details:[record:handler.DisplayRecord]; reviewTypes:[types: number[]]}>()
const users=useUserStore(), pools=usePoolStore()
const {t,te,locale}=useI18n()
const {t: detailText}=useI18n({useScope:'local', messages:characterDetailsMessages})
const records=ref<handler.DisplayRecord[]>([])
const content=ref<HTMLElement|null>(null)
const selectedIndex=computed(()=>records.value.findIndex(pull=>pull.ID===props.record?.ID))
const selectedCopy=computed(()=>records.value[selectedIndex.value])
const showSummary=()=>content.value?.closest('.el-dialog__body')?.scrollTo({top:0})
function returnToSummary() {
 showSummary()
 content.value?.querySelector<HTMLElement>('.detail-summary-title, .detail-scope')?.focus({preventScroll:true})
}
function copyRow(id: string) {
 return Array.from(content.value?.querySelectorAll<HTMLElement>('[data-copy-id]') || []).find(row=>row.dataset.copyId===id)
}
function focusSection(element: HTMLElement | null | undefined) {
 element?.scrollIntoView({block:'start',behavior:'instant'})
 element?.focus({preventScroll:true})
}
function locate(id: string) {
 focusSection(copyRow(id))
}
function jumpToCopy(event: Event) {
 const select = event.currentTarget as HTMLSelectElement
 if (select.value) locate(select.value)
 select.value = ''
}
function showWeaponHistory() {
 const history = content.value?.querySelector<HTMLDetailsElement>('.signature-weapon-history')
 if (history) history.open = true
 focusSection(history?.querySelector('summary'))
}
const weaponLookup=ref<{status:'ready'; history:handler.DollWeaponHistory|null} | {status:'error'; message:string} | null>(null)
const weapon=computed(()=>weaponLookup.value?.status==='ready' ? weaponLookup.value.history : null)
const loading=ref(false), error=ref(''), saving=ref(false)
const committed=ref(false)
const editing=ref<string|null>(null), choice=ref('auto')
const savedCopy=ref<string|null>(null),failedCopy=ref<string|null>(null)
let generation=0
let editorRevision=0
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
const targetBusy = ref(false)
const targetEditing = ref<string | null>(null)
const dialogBusy = computed(() => saving.value || targetBusy.value)
function targetEntry(pull: handler.DisplayRecord) {
 const entry = props.reviewEntry?.(pull)
 return pull.PoolType === STANDARD_TARGET_POOL && entry && eligibleReviewPull(entry.pull) ? entry : undefined
}
function pastTarget(pull: handler.DisplayRecord) {
 const entry = props.reviewEntry?.(pull)
 if (!entry || entry.pull.targetId <= 0) return ''
 return entry.banner.options.find(option => option.id === entry.pull.targetId)?.name || t('recordedPulls.itemId', {id: entry.pull.targetId})
}
function visibleTargetEntry(pull: handler.DisplayRecord) {
 if (editing.value === pull.ID) return
 return props.review || targetEditing.value === pull.ID ? targetEntry(pull) : undefined
}
async function openTargetEditor(pull: handler.DisplayRecord, event: MouseEvent) {
 if (dialogBusy.value || !targetEntry(pull)) return
 const row = (event.currentTarget as HTMLElement).closest('article')
 targetEditing.value = targetEditing.value === pull.ID ? null : pull.ID
 if (!targetEditing.value) return
 editing.value = null
 clearFeedback()
 await nextTick()
 row?.querySelector<HTMLElement>('.target-review select')?.focus()
}
function syncReviewTypes() {
 emit('reviewTypes', [...new Set(visibleCopies.value.map(pull => pull.PoolType).filter(type => type === STANDARD_TARGET_POOL || isSelectorReviewPool(type)))])
}
async function refreshTargetReview(userId: number, type: number) {
 const active = generation
 const selected = props.record
 if (!selected || users.userId !== userId || !props.refreshTargets) return false
 const [targets, history] = await Promise.all([
  props.refreshTargets(userId, type),
  load(true, targetEditing.value ?? selected.ID),
 ])
 return generation === active + 1 && users.userId === userId && targets && (props.review || !!history)
}
const totals=computed(()=>summarizeCopies(records.value))
const pullsRange = (low: number, high: number) => low === high
  ? t('guide.pulls', {count:low}) : t('acquisition.range', {low, high})
const paired=computed(()=>withFirstWeapon(records.value,weapon.value?.Records || []))
const weaponRarityEstimated=computed(()=>totals.value.rarityEstimated || weaponCoverage.value.rarityEstimated)
const weaponCoverage=computed(()=>summarizeCopies((weapon.value?.Records || []).slice(0,paired.value.v6r6!==null ? 6 : 1)))
const isDoll=computed(()=>props.record?.ItemType===10)
const currentOutcome = (record: handler.DisplayRecord) => record.PoolType === STANDARD_TARGET_POOL && props.targetState?.(record.PoolType) === 'ready'
 ? props.reviewEntry?.(record)?.pull.outcome ?? record.Outcome : record.Outcome
const label=(record:handler.DisplayRecord)=>t(outcomeKey(currentOutcome(record)),{odds:oddsFor(record.PoolType)})
const category=(type:number)=>te(`gacha.type.${type}`)?t(`gacha.type.${type}`):t('gacha.unknownType',{id:type})
const options=['auto','win','loss','initial','guaranteed','unknown']
const isSelector=(record:handler.DisplayRecord)=>isSelectorReviewPool(record.PoolType)
const canReviewOutcome = (record: handler.DisplayRecord) => isSelector(record) && isRecordedPullId(record.ID)
function copyDate(pull: handler.DisplayRecord) {
 const when = new Date(pull.Timestamp * 1000)
 const language = locale?.value === 'kr' ? 'ko' : locale?.value
 return pull.Timestamp > 0 && Number.isFinite(when.getTime())
  ? when.toLocaleString(language, {dateStyle: 'medium', timeStyle: 'medium'}) : t('selector.unknownDate')
}
function reviewLabel(pull: handler.DisplayRecord) {
 return t('pullReview.open', {name: pull.Name, date: copyDate(pull)})
}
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
 editorRevision++
 records.value=[]; weaponLookup.value=null; loading.value=false
 editing.value=null; targetEditing.value=null; targetBusy.value=false; saving.value=false; clearFeedback()
 if(reviewCopy.value && canReviewOutcome(reviewCopy.value)) startEdit(reviewCopy.value)
 else if(!props.review) void load()
},{immediate:true,flush:'sync'})
watch(visibleCopies, syncReviewTypes, {flush:'post'})
const openEditor=async(record:handler.DisplayRecord)=>{
 if (dialogBusy.value || !canReviewOutcome(record)) return
 targetEditing.value=null
 startEdit(record)
 await nextTick()
 focusEditor()
}
const cancelEdit=async(event:Event)=>{
 if(props.review){ close(); return }
 const row=(event.currentTarget as HTMLElement).closest('article')
 editing.value=null; clearFeedback()
 await nextTick()
 row?.querySelector<HTMLElement>('.review-result-button')?.focus()
}
const focusReviewContext=()=>content.value?.querySelector<HTMLElement>('.review-context')?.focus({preventScroll:true})
const onDialogOpen=()=>{
 showSummary()
 if(props.review)focusReviewContext()
}
const save=async(record:handler.DisplayRecord)=>{
 if(!users.userId || dialogBusy.value || !canReviewOutcome(record)) return
 const account=users.userId,review=props.review,revision=editorRevision
 const current=()=>revision===editorRevision && account===users.userId
 const scroller=content.value?.closest('.el-dialog__body')
 const row=copyRow(record.ID)
 const anchor=row?.querySelector<HTMLElement>('.review-result-button')
 const before=anchor?.getBoundingClientRect().top
 saving.value=true;error.value='';failedCopy.value=null
 try {
  if (!committed.value) {
   await SetSelectorOutcome(account,record.ID,choice.value)
   if(!current()) return
   committed.value=true
  }
  const refreshed=await load(true,record.ID)
  if(!current()) return
  const statsReady = props.refreshTargets ? await props.refreshTargets(account, record.PoolType, false) : (await pools.updatePoolInfo(true), !pools.loadError)
  if(!current()) return
  if((refreshed || record.ItemType == null) && statsReady){
   editing.value=null; savedCopy.value=record.ID
  } else failedCopy.value=record.ID
 } catch(err) {
  if(current()){ error.value=String(err); failedCopy.value=record.ID }
 } finally {
  if(current()) saving.value=false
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
 if(dialogBusy.value)return
 emit('details',record)
 await nextTick()
 if(!props.review && props.record?.ID===record.ID){
  showSummary()
  content.value?.querySelector<HTMLElement>('.detail-scope')?.focus({preventScroll:true})
 }
}
const close=(done?:()=>void)=>{if(dialogBusy.value)return;generation++;emit('close');done?.()}
</script>
<template>
 <el-dialog :model-value="!!record" class="import-dialog character-dialog" modal-class="app-dialog-overlay" align-center append-to-body :width="review ? 740 : 850" :before-close="close" :close-on-click-modal="!dialogBusy" :close-on-press-escape="!dialogBusy" @opened="onDialogOpen" @closed="emit('closed')" @update:model-value="(value:boolean)=>{if(!value)close()}">
  <template #header="{titleId, titleClass}">
   <div class="character-title">
    <RewardIcon :item-id="record?.ItemID" :item-type="record?.ItemType"/>
    <span :id="titleId" :class="titleClass" role="heading" aria-level="2">{{ record?.Name }}</span>
   </div>
  </template>
  <div class="character-content" ref="content">
   <template v-if="!review">
   <section v-if="selectedCopy && !loading" class="selected-copy-overview" :data-selected-copy-id="selectedCopy.ID">
    <header class="detail-copy-header">
     <h3 class="detail-summary-title" tabindex="-1">{{ t('copyLocation.selected',{number:selectedIndex+1,total:records.length}) }}</h3>
     <span class="copy-date">{{ copyDate(selectedCopy) }}</span>
    </header>
    <p class="copy-category">{{ selectedCopy.BannerName || category(selectedCopy.PoolType) }} · {{ t('selector.banner',{id:selectedCopy.BannerID}) }}</p>
    <CopyAcquisition :pull="selectedCopy"/>
    <div class="detail-navigation">
     <button type="button" class="action-button find-selected-copy" @click="locate(selectedCopy.ID)">{{ t('copyLocation.jump') }}</button>
     <button v-if="paired.first" type="button" class="action-button find-weapon-history" @click="showWeaponHistory">{{ t('weapon.history') }}</button>
    </div>
   </section>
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
    <p v-if="totals.estimates || totals.unknown" class="cost-caveat">{{ t('acquisition.coverage',{estimates:totals.estimates,unknown:totals.unknown}) }}</p>
    <section class="cost-overview">
      <div class="cost-legend"><span><i class="direct-swatch"></i>{{ t('acquisition.direct') }} <strong>{{ totals.pulls }}</strong></span><span><i class="loss-swatch"></i>{{ t('acquisition.losses') }} <strong>{{ totals.lossPulls }}</strong></span></div>
      <div v-if="totals.acquisition" class="cost-bar" role="img" :aria-label="t('acquisition.split',{direct:totals.pulls,loss:totals.lossPulls,total:totals.acquisition})"><span class="direct-segment" :style="{width:100*totals.pulls/totals.acquisition+'%'}"></span><span class="loss-segment" :style="{width:100*totals.lossPulls/totals.acquisition+'%'}"></span></div>
      <dl class="cost-ranges">
        <div><dt>{{ t('acquisition.costRange') }}</dt><dd>{{ pullsRange(totals.cheapest, totals.highest) }}</dd></div>
        <div><dt>{{ t('acquisition.sequenceRange') }}</dt><dd>{{ pullsRange(totals.shortestSequence, totals.longestSequence) }}</dd></div>
      </dl>
      <button v-if="records.length > 1 && totals.highestRecord" type="button" class="action-button find-highest-copy"
        @click="locate(totals.highestRecord.ID)">
        {{ t('acquisition.highestCopy') }} · {{ t('character.copy',{count:records.indexOf(totals.highestRecord)+1}) }}
      </button>
    </section>
    <section v-if="isDoll" class="weapon-panel">
      <header class="weapon-heading"><h3>{{ t('weapon.title') }}</h3><span class="detail-note" v-if="weapon?.ItemID">{{ t('weapon.source') }}</span></header>
      <template v-if="weapon?.ItemID">
        <div class="signature-weapon-name"><RewardIcon :item-id="weapon.ItemID" :item-type="20"/><p class="weapon-name">{{ weapon.Name }}</p></div>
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
          <details class="signature-weapon-history"><summary>{{ t('weapon.history') }} · {{ t('weapon.copies',{count:weapon.Records.length}) }}</summary>
            <article v-for="(copy,index) in weapon.Records" :key="copy.ID" class="weapon-copy">
              <header class="detail-copy-header"><h4>{{ t('character.copy',{count:index+1}) }}</h4><span class="copy-date">{{ copyDate(copy) }}</span></header>
              <p class="copy-category">{{ copy.BannerName || category(copy.PoolType) }} · {{ t('selector.banner',{id:copy.BannerID}) }}</p>
              <CopyAcquisition :pull="copy"/>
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
    <p class="detail-note">{{ isDoll ? t('acquisition.note') : detailText('copyDetails.equipmentNote') }}</p>
    <details class="help-panel"><summary>{{ t('character.howCalculated') }}</summary>
      <p v-if="isDoll" class="detail-note mt-3">{{ t('character.vertebraeNote',{count:totals.duplicates}) }}</p>
      <p class="detail-note mt-3">{{ t('acquisition.method') }}</p>
      <p class="detail-note mt-3">{{ t('luck.assumption') }}</p>
      <p class="detail-note mt-3">{{ t('luck.model') }}</p>
      <p class="detail-note mt-3">{{ t('luck.bands') }}</p>
      <p class="detail-note mt-3">{{ t('luck.chart') }}</p>
    </details>
    <section class="copy-history-heading">
     <h3 class="section-heading">{{ t('character.history') }}</h3>
     <div class="detail-navigation">
      <select v-if="records.length > 1" class="copy-history-picker" :aria-label="detailText('copyDetails.jump')" value="" @change="jumpToCopy">
       <option value="">{{ detailText('copyDetails.jump') }}</option>
       <option v-for="(copy,index) in records" :key="copy.ID" :value="copy.ID">
        {{ t('character.copy',{count:index+1}) }} · {{ copyDate(copy) }}
       </option>
      </select>
     </div>
    </section>
   </template>
   <p v-else-if="!loading && !error">{{ t('guide.noRecords') }}</p>
   <div v-if="error && !failedCopy" class="guide-error" role="alert"><p>{{ t('character.failed') }}</p><button class="action-button" :disabled="saving" @click="load()">{{ t('guide.retry') }}</button><details><summary>{{ t('guide.technical') }}</summary>{{ error }}</details></div>
   </template>
   <template v-if="review || !loading">
    <article v-for="(pull,index) in visibleCopies" :key="pull.ID" :data-copy-id="pull.ID" tabindex="-1" :class="review ? 'review-copy' : ['copy-row',{'selected-copy':pull.ID===record?.ID}]">
     <div v-if="review" class="review-context" tabindex="-1">
      <p>{{ pull.BannerName || category(pull.PoolType) }} · {{ t('selector.banner',{id:pull.BannerID}) }}</p>
      <p class="detail-note">{{ copyDate(pull) }}</p>
      <p v-if="isSelector(pull) && !targetBusy" class="detail-note">{{ t('character.currentLabel',{label:label(pull),source:t(isAutomatic(pull) ? 'selector.outcome.auto' : 'character.manual')}) }}</p>
      <p v-else-if="targetEntry(pull) && !targetBusy && targetState?.(pull.PoolType) === 'ready'" class="detail-note">{{ label(pull) }}</p>
     </div>
     <template v-else>
     <header class="detail-copy-header">
      <h4>{{ t('character.copy',{count:index+1}) }}</h4>
      <span v-if="pull.ID===record?.ID" class="selected-copy-badge">{{ t('copyLocation.badge') }}</span>
      <span class="copy-date">{{ copyDate(pull) }}</span>
     </header>
     <p class="copy-category">{{ pull.BannerName || category(pull.PoolType) }} · {{ t('selector.banner',{id:pull.BannerID}) }}</p>
     <CopyAcquisition :pull="pull"/>
     <PullTiming :pool-type="pull.PoolType" :count="pull.Count" :uncertain="pull.SequenceEstimated" expanded/>
     <div v-if="!targetBusy && (isSelector(pull) || (pull.PoolType === 1 && targetState?.(pull.PoolType) === 'ready'))" class="copy-outcome">
      <span class="outcome-pill" :class="`outcome-${currentOutcome(pull)}`">{{ label(pull) }}</span>
      <span v-if="isSelector(pull)" class="detail-note">{{ t(isAutomatic(pull) ? 'selector.outcome.auto' : 'character.manual') }}</span>
      <button v-if="canReviewOutcome(pull)" type="button" class="action-button review-result-button" :disabled="dialogBusy" :aria-label="reviewLabel(pull)" :aria-expanded="editing===pull.ID" @click="editing === pull.ID ? cancelEdit($event) : openEditor(pull)">{{ t('pullReview.action') }}</button>
      <button v-else-if="targetEntry(pull)" type="button" class="action-button review-result-button" :disabled="dialogBusy"
        :aria-label="reviewLabel(pull)" :aria-expanded="targetEditing===pull.ID" @click="openTargetEditor(pull, $event)">{{ t('pullReview.action') }}</button>
     </div>
     </template>
     <p v-if="isSelector(pull) && pastTarget(pull)" class="detail-note">{{ t('pullReview.target', {target: pastTarget(pull)}) }}</p>
     <template v-for="entry in [visibleTargetEntry(pull)]" :key="pull.ID">
      <PullTargetReview v-if="entry && users.userId && refreshTargets" :user-id="users.userId" :pool-type="pull.PoolType"
        :entry="entry" :disabled="saving || targetState?.(pull.PoolType) !== 'ready'"
        :load-failed="targetState?.(pull.PoolType) === 'failed'" :refresh="refreshTargetReview" @busy="targetBusy = $event"/>
     </template>
     <p v-if="review && pull.PoolType === STANDARD_TARGET_POOL && targetState?.(pull.PoolType) === 'loading'" role="status" class="detail-note">{{ t('guide.loading') }}</p>
     <div v-if="pull.PoolType === STANDARD_TARGET_POOL && (review || targetEditing===pull.ID || pull.ID===record?.ID) && targetState?.(pull.PoolType) === 'failed' && !visibleTargetEntry(pull) && !targetBusy" class="guide-error" role="status">
      {{ t('pullReview.loadFailed') }}
      <button type="button" class="action-button" :disabled="dialogBusy" @click="retryTargets?.(pull.PoolType, true)">{{ t('guide.retry') }}</button>
     </div>
     <form v-if="editing===pull.ID && canReviewOutcome(pull)" class="outcome-editor" @submit.prevent="save(pull)">
      <fieldset :disabled="dialogBusy || committed"><legend tabindex="-1">{{ t('character.question') }}</legend>
       <div class="outcome-choices"><label v-for="option in options" :key="option" class="outcome-option" :class="{chosen:choice===option}">
        <input v-model="choice" type="radio" :value="option" :name="`outcome-${pull.ID}`" :aria-labelledby="`label-${pull.ID}-${option}`" :aria-describedby="`help-${pull.ID}-${option}`">
        <span><strong :id="`label-${pull.ID}-${option}`">{{ t(`selector.outcome.${option}`) }}</strong><small :id="`help-${pull.ID}-${option}`">{{ t(`character.optionHelp.${option}`) }}</small></span>
       </label></div>
      </fieldset>
      <p class="detail-note outcome-save-help">{{ t('character.saveNote') }}</p>
      <p v-if="failedCopy===pull.ID" class="guide-error" role="alert" tabindex="-1">{{ t(committed ? 'character.labelRefreshFailed' : 'character.failed') }} {{ error }}</p>
      <div class="editor-actions">
       <button class="action-button primary-action" type="submit" :disabled="dialogBusy">{{ t(saving?'character.saving':committed?'guide.retry':'character.save') }}</button>
       <button type="button" class="action-button" :disabled="dialogBusy" @click="cancelEdit">{{ t('character.cancel') }}</button>
       <button v-if="review" type="button" class="action-button details-button" :disabled="dialogBusy" @click="openDetails(pull)">{{ t('character.view') }}</button>
      </div>
     </form>
     <p v-if="savedCopy===pull.ID" class="save-confirmation" :class="{'review-saved':review}" :tabindex="review ? -1 : undefined" role="status">✓ {{ t('character.saved') }}</p>
     <div v-if="review && editing !== pull.ID" class="editor-actions">
      <button type="button" class="action-button primary-action" :disabled="dialogBusy" @click="openDetails(pull)">{{ t('character.view') }}</button>
      <button type="button" class="action-button" :disabled="dialogBusy" @click="close()">{{ t('character.done') }}</button>
     </div>
    </article>
   </template>

  </div>
  <template #footer v-if="!review && records.length && !loading">
   <button type="button" class="text-link back-to-detail-summary" @click="returnToSummary">{{ t('copyLocation.summary') }}</button>
  </template>
 </el-dialog>
</template>

<style scoped>
.character-title { display:flex; align-items:center; gap:.5rem; min-width:0; overflow-wrap:anywhere }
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
.selected-copy-overview {
 display:grid; gap:8px; padding:clamp(10px, 2.5vw, 18px); min-width:0;
 border:1px solid var(--ui-action); border-radius:10px; background:var(--ui-surface);
}
.detail-copy-header, .copy-history-heading, .detail-navigation, .signature-weapon-name, .weapon-panel .weapon-heading {
 display:flex; align-items:baseline; flex-wrap:wrap; justify-content:flex-start; gap:.35rem .75rem;
}
.signature-weapon-name { align-items:center }
.detail-copy-header :is(h3,h4) { margin:0; color:var(--ui-text); font-weight:650 }
.detail-copy-header h3 { font-size:calc(18px * var(--text-scale)) }
.detail-copy-header .copy-date { margin:0; margin-inline-start:auto }
.copy-category { margin:0 }
.copy-row { display:grid; gap:10px; scroll-margin-block:4px }
.copy-row.selected-copy { scroll-margin-block:4px }
.copy-history-heading { justify-content:space-between }
.copy-history-heading > *, .detail-navigation > * { min-width:0; max-width:100% }
.copy-history-picker { min-height:44px; padding:.35rem .5rem; background:var(--ui-input); color:var(--ui-text); border:1px solid var(--ui-control-border); border-radius:6px }
.detail-navigation > button, .find-highest-copy { min-height:44px; white-space:normal; text-align:start }
.find-highest-copy { margin-top:10px }
.back-to-detail-summary { min-height:36px; max-width:100%; overflow-wrap:anywhere }
.detail-summary-title:focus-visible, .signature-weapon-history summary:focus-visible, .copy-history-picker:focus-visible { outline:2px solid var(--ui-focus); outline-offset:2px }
.weapon-error { display:grid; justify-items:start; gap:8px }
.weapon-error [role=alert] { color:var(--ui-warning) }
.editor-actions .details-button, .outcome-choices .outcome-option { border-color:var(--ui-control-border) }
.editor-actions .details-button:hover, .outcome-choices .outcome-option:is(:hover,.chosen) { border-color:var(--ui-action) }
.save-confirmation { color:var(--ui-success); background:var(--ui-success-bg); border:1px solid var(--ui-success-border) }
.review-context { display:grid; gap:4px; overflow-wrap:anywhere }
.review-copy .outcome-editor { padding:clamp(10px, 2vw, 18px) }
.outcome-editor legend:focus-visible { outline:2px solid var(--ui-focus); outline-offset:3px }
.outcome-choices .outcome-option { align-items:flex-start; overflow-wrap:anywhere }
.outcome-choices .outcome-option input { margin-top:4px }
.editor-actions { flex-wrap:wrap }
.editor-actions button { min-height:44px }
</style>
