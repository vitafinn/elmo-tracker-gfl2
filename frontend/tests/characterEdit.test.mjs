import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import ts from 'typescript'
import {parse} from '@vue/compiler-sfc'
import {computed as vueComputed, reactive, ref as vueRef, watch as vueWatch} from 'vue'
import {createPinia, defineStore} from 'pinia'
import {STANDARD_TARGET_POOL, supportsBannerTargets} from '../src/utils/bannerTargets.ts'
import {eligibleReviewPull, isRecordedPullId, isSelectorReviewPool} from '../src/utils/pullReview.ts'
import {appearancePreviewMessages} from '../src/i18n/appearancePreview.ts'
import {defaultAppearance, defaultFrame, defaultPortraitSize, defaultShowPortraitNames, defaultReviewButtons} from '../src/store/themeStore.ts'
import {characterDetailsMessages} from '../src/i18n/characterDetails.ts'

function setup(component, deps, bindings) {
 const source=fs.readFileSync(new URL(`../src/components/${component}.vue`,import.meta.url),'utf8')
 return runScript(parse(source).descriptor.scriptSetup.content, deps, `{${bindings}}`)
}

function runScript(source, deps, result) {
 const script=source.replace(/^import \{[^}]+\} from .*$/gm,'').replace(/^import .*$/gm,'').replace(/^export /gm,'')
 const js=ts.transpileModule(script,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.None}}).outputText
 return new Function(...Object.keys(deps),`${js};return ${result};`)(...Object.values(deps))
}

const ref=value=>({value})
const computed=fn=>({get value(){return fn()}})

function harness({review=false,fail=false,refreshFails=false,itemType=10,poolType=-6,recordId='9007199254740993',reviewEntry,targetState=()=>'ready',refreshTargets,lookup=async()=>null}={}) {
 const record={ID:recordId,ItemID:10,ItemType:itemType,PoolType:poolType,Annotation:'',Outcome:'initial'}
 const otherCopy={...record,ID:'9007199254740992'}
 const scroller={scrollTop:500,scrollTo:({top})=>{scroller.scrollTop=top}}
 const anchor={isConnected:true,getBoundingClientRect:()=>({top:200}),focus:()=>{anchor.focused=true}}
 const row={dataset:{copyId:record.ID},querySelector:()=>review ? null : anchor}
 const focus=[]
 const calls=[]
 const props={record,review,reviewEntry,targetState,refreshTargets}
 let onSelectionChange
 const users={userId:1}
 const pool={loadError:false,updatePoolInfo:async silent=>{calls.push(['refresh',silent]);pool.loadError=refreshFails}}
 let resolve
 const response=new Promise(r=>{resolve=r})
 const api=setup('CharacterDetails',{
  characterDetailsMessages,
  ref,computed,watch:(_,callback,options)=>{if(options?.immediate){onSelectionChange=callback;callback()}},nextTick:async()=>{},
  defineProps:()=>props,defineEmits:()=>(event, selected)=>{
   if(event==='details'){
    calls.push(['details',selected.ID])
    Object.assign(props,{record:selected,review:false})
    onSelectionChange()
   }
  },useUserStore:()=>users,usePoolStore:()=>pool,
  useI18n:()=>({t:key=>key,te:()=>true}),
  GetItemHistory:(...args)=>{calls.push(['history',...args]);return response},
  GetDollWeaponHistory:async(...args)=>{calls.push(['weapon',...args]);return lookup()},
  SetSelectorOutcome:async(...args)=>{calls.push(['save',...args]);if(fail)throw Error('save failed')},
  STANDARD_TARGET_POOL,eligibleReviewPull,isRecordedPullId,isSelectorReviewPool,summarizeCopies:()=>({}),withFirstWeapon:()=>({}),outcomeKey:x=>x,oddsFor:()=> '50/50'
 },'records,loading,content,startEdit,save,editing,choice,visibleCopies,savedCopy,failedCopy,onDialogOpen,error,committed,openDetails,weaponLookup,weapon,selectedIndex,load,visibleTargetEntry,openTargetEditor,targetEditing,openEditor')
 api.content.value={closest:()=>scroller,querySelectorAll:()=>[row],querySelector:selector=>({focus:()=>focus.push(selector)})}
 return {api,record,otherCopy,resolve,anchor,scroller,focus,calls,users}
}

test('each pool opens only its own editor in direct review and full details', async () => {
 const roster = pull => ({pull:{recordId:pull.ID,eligible:true,outcome:'unknown',reviewed:true}})
 const event = {currentTarget:{closest:()=>null}}
 for (const review of [false,true]) {
  for (const reviewEntry of [undefined, roster]) {
   const standard = harness({review,poolType:1,reviewEntry})
   standard.resolve([standard.record])
   if(!review) await settled()
   assert.equal(Boolean(standard.api.visibleTargetEntry(standard.record)), review && Boolean(reviewEntry))
   if(!review) await standard.api.openTargetEditor(standard.record,event)
   await standard.api.openEditor(standard.record)
   await standard.api.save(standard.record)
   assert.equal(Boolean(standard.api.visibleTargetEntry(standard.record)), Boolean(reviewEntry))
   assert.equal(standard.api.editing.value,null)
   assert.equal(standard.calls.some(([name])=>name==='save'),false)
   if (!review && reviewEntry) {
    await standard.api.openTargetEditor(standard.record,event)
    assert.equal(standard.api.visibleTargetEntry(standard.record),undefined)
   }
   for (const poolType of [6,7,-6,-7]) {
    const selector = harness({review,poolType,reviewEntry})
    selector.resolve([selector.otherCopy,selector.record])
    if(!review) await settled()
    assert.equal(selector.api.editing.value, review ? selector.record.ID : null)
    await selector.api.openTargetEditor(selector.record,event)
    assert.equal(selector.api.visibleTargetEntry(selector.record),undefined)
    if(!review) await selector.api.openEditor(selector.record)
    assert.equal(selector.api.editing.value,selector.record.ID)
    selector.api.choice.value='win'
    await selector.api.save(selector.record)
    assert.deepEqual(selector.calls.filter(([name])=>name==='save'),[['save',1,selector.record.ID,'win']])
    assert.equal(selector.api.editing.value,null)
    assert.equal(selector.api.visibleTargetEntry(selector.record),undefined)
   }
  }
 }
})

test('manual outcome review survives roster failure and rejects synthetic non-record IDs', async () => {
 const refreshes = []
 const failedRoster = harness({review:true,poolType:7,targetState:()=> 'failed',
  refreshTargets: async (...args) => { refreshes.push(args); return true },
 })
 failedRoster.resolve([failedRoster.record])
 assert.equal(failedRoster.api.editing.value, failedRoster.record.ID)
 await failedRoster.api.save(failedRoster.record)
 assert.deepEqual(refreshes, [[1,7,false]])
 assert.equal(failedRoster.api.savedCopy.value, failedRoster.record.ID)
 const invalid = harness({review:true,recordId:'copy-2'})
 await invalid.api.openEditor(invalid.record)
 await invalid.api.save(invalid.record)
 assert.equal(invalid.api.editing.value,null)
 assert.deepEqual(invalid.calls,[])
})

test('saving from details keeps the statistics mounted and returns focus to the same copy',async()=>{
 const h=harness()
 h.resolve([h.otherCopy,h.record]);await settled()
 h.api.startEdit(h.record)
 const pending=h.api.save(h.record);await Promise.resolve();await Promise.resolve()
 assert.equal(h.api.loading.value,false)
 assert.deepEqual(h.api.visibleCopies.value,[h.otherCopy,h.record])
 await pending
 assert.equal(h.api.savedCopy.value,'9007199254740993');assert.equal(h.api.editing.value,null)
 assert.equal(h.scroller.scrollTop,500);assert.equal(h.anchor.focused,true)
})

test('direct Reunion review opens the exact copy immediately and refreshes its saved Unknown label',async()=>{
 const h=harness({review:true})
 assert.deepEqual(h.calls,[])
 assert.deepEqual(h.api.visibleCopies.value,[h.record])
 assert.equal(h.api.editing.value,'9007199254740993')
 assert.equal(h.api.choice.value,'auto')
 h.api.onDialogOpen()
 assert.deepEqual(h.focus,['.review-context'])
 assert.equal(h.scroller.scrollTop,0)
 h.api.choice.value='unknown'
 const saved={...h.record,Annotation:'unknown',Outcome:'unknown'}
 const pending=h.api.save(h.record)
 h.resolve([h.otherCopy,saved]);await pending
 assert.deepEqual(h.calls,[['save',1,'9007199254740993','unknown'],['history',1,10],['refresh',true]])
 assert.deepEqual(h.api.visibleCopies.value,[saved])
 assert.equal(h.api.savedCopy.value,'9007199254740993');assert.equal(h.api.editing.value,null)
 assert.equal(h.focus.at(-1),'.review-saved')
})

test('after direct review, full details fetch the selected item and its own weapon while retaining the exact copy',async()=>{
 const weapon={ItemID:91,Name:'Linked weapon',Records:[]}
 const h=harness({review:true,lookup:async()=>weapon})
 assert.deepEqual(h.calls,[])
 h.api.choice.value='win'
 const saved={...h.record,Annotation:'win',Outcome:'win'}
 const pending=h.api.save(h.record)
 h.resolve([h.otherCopy,saved]);await pending
 assert.deepEqual(h.calls,[['save',1,'9007199254740993','win'],['history',1,10],['refresh',true]])
 await h.api.openDetails(h.api.visibleCopies.value[0])
 await settled()
 assert.deepEqual(h.calls.slice(3),[['details','9007199254740993'],['history',1,10],['weapon',1,10]])
 assert.deepEqual(h.api.visibleCopies.value,[h.otherCopy,saved])
 assert.equal(h.api.selectedIndex.value,1)
 assert.equal(h.api.weapon.value,weapon)
 assert.equal(h.focus.at(-1),'.detail-scope')
})

test('skipping the direct editor opens full details without saving',async()=>{
 const h=harness({review:true})
 h.api.choice.value='loss'
 h.resolve([h.otherCopy,h.record])
 await h.api.openDetails(h.record)
 await settled()
 assert.deepEqual(h.calls,[['details','9007199254740993'],['history',1,10],['weapon',1,10]])
 assert.equal(h.api.selectedIndex.value,1)
})

test('a weapon lookup failure leaves doll history available and a retry can return no verified link',async()=>{
 let attempts=0
 const unlinked={ItemID:0,Name:'',Records:[]}
 const h=harness({lookup:async()=>{
  if(++attempts===1) throw Error('table unavailable')
  return unlinked
 }})
 h.resolve([h.otherCopy,h.record]);await new Promise(resolve=>setImmediate(resolve))
 assert.deepEqual(h.api.weaponLookup.value,{status:'error',message:'Error: table unavailable'})
 assert.deepEqual(h.api.visibleCopies.value,[h.otherCopy,h.record])
 await h.api.load()
 assert.deepEqual(h.api.weaponLookup.value,{status:'ready',history:unlinked})
})

test('full weapon details load only that item history',async()=>{
 const h=harness({itemType:20})
 h.resolve([h.record]);await new Promise(resolve=>setImmediate(resolve))
 assert.deepEqual(h.calls,[['history',1,10]])
 assert.deepEqual(h.api.visibleCopies.value,[h.record])
})

test('a rejected save preserves the direct editor and focuses the inline error',async()=>{
 const h=harness({review:true,fail:true})
 h.api.choice.value='loss'
 await h.api.save(h.record)
 assert.deepEqual(h.calls,[['save',1,'9007199254740993','loss']])
 assert.equal(h.api.choice.value,'loss')
 assert.equal(h.api.editing.value,'9007199254740993');assert.equal(h.api.failedCopy.value,'9007199254740993');assert.equal(h.api.savedCopy.value,null)
 assert.equal(h.api.committed.value,false)
 assert.match(h.api.error.value,/save failed/)
 assert.equal(h.focus.at(-1),'.outcome-editor [role="alert"]')
})

test('a stats refresh failure keeps the chosen label available for retry',async()=>{
 const h=harness({review:true,refreshFails:true})
 h.api.choice.value='guaranteed'
 const pending=h.api.save(h.record)
 h.resolve([{...h.record,Annotation:'guaranteed',Outcome:'guaranteed'}]);await pending
 assert.equal(h.api.choice.value,'guaranteed')
 assert.equal(h.api.editing.value,'9007199254740993');assert.equal(h.api.failedCopy.value,'9007199254740993');assert.equal(h.api.savedCopy.value,null)
 assert.equal(h.focus.at(-1),'.outcome-editor [role="alert"]')
})

test('an incomplete history refresh keeps the exact copy open and reports a refresh failure',async()=>{
 const h=harness({review:true})
 h.api.choice.value='unknown'
 const pending=h.api.save(h.record)
 h.resolve([h.otherCopy]);await pending
 assert.equal(h.api.committed.value,true)
 assert.equal(h.api.editing.value,'9007199254740993')
 assert.equal(h.api.failedCopy.value,'9007199254740993')
 assert.equal(h.api.savedCopy.value,null)
 assert.deepEqual(h.api.visibleCopies.value,[h.record])
})

test('an account switch during a save stops the old review from refreshing or showing feedback',async()=>{
 const h=harness({review:true})
 const pending=h.api.save(h.record)
 h.users.userId=2
 await pending
 assert.deepEqual(h.calls,[['save',1,'9007199254740993','auto']])
 assert.equal(h.api.savedCopy.value,null)
 assert.equal(h.api.failedCopy.value,null)
 assert.deepEqual(h.focus,[])
})

function poolHarness(userId, getNavigation) {
 const users = reactive({userId})
 const values = new Map()
 const localStorage = {getItem: key => values.get(key) ?? null, setItem: (key, value) => values.set(key, value), removeItem: key => values.delete(key)}
 const document = {documentElement: {dataset: {}, style: {setProperty() {}}}}
 const source = name => fs.readFileSync(new URL(`../src/store/${name}.ts`, import.meta.url), 'utf8')
 const pinia = createPinia()
 const workspaceSource = fs.readFileSync(new URL('../src/utils/workspacePreferences.ts', import.meta.url), 'utf8')
 const preferences = runScript(workspaceSource, {localStorage}, '{readPreference,writePreference,readPoolPreference,readRecentPools,savePoolPreference,saveRecentPools}')
 const useThemeStore = runScript(source('themeStore'), {defineStore, ref: vueRef, localStorage, document, ...preferences}, 'useThemeStore')
 const theme = useThemeStore(pinia)
 const calls = []
 const usePoolStore = runScript(source('poolStore'), {
  defineStore, ref: vueRef, computed: vueComputed, watch: vueWatch, ...preferences,
  useUserStore: () => users, useThemeStore: () => theme,
  GetPoolNavigation: id => { calls.push(['navigation', id]); return getNavigation(id) },
  GetPoolInfo: async (id, type) => { calls.push(['pool', id, type]); return {id, type} },
  GetOutfitInfo: async (id, type) => { calls.push(['outfit', id, type]); return {id, type} },
  NotifyError: () => {}
 }, 'usePoolStore')
 return {users, theme, calls, localStorage, useThemeStore, pools: usePoolStore(pinia)}
}

const navItem = (poolType, unused = false) => ({poolType, unused})
const settled = () => new Promise(resolve => setImmediate(resolve))

test('pool navigation preserves a visible choice, filters locally and refreshes selector and Outfit details', async () => {
 let items = [navItem(1), navItem(-6), navItem(9), navItem(10, true)]
 const {pools, calls, theme} = poolHarness(1, async () => items)
 await pools.updatePoolInfo()
 assert.deepEqual(calls, [['navigation', 1], ['pool', 1, 1]])
 assert.deepEqual(pools.poolTypes, [1, -6, 9])
 assert.equal(pools.hiddenPoolCount, 1)
 pools.selectPool(-6)
 await settled()
 await pools.updatePoolInfo(true)
 assert.deepEqual(calls.slice(2), [['pool', 1, -6], ['navigation', 1], ['pool', 1, -6]])
 theme.updateHideUnusedPools(false)
 assert.equal(pools.poolType, -6)
 assert.equal(pools.hiddenPoolCount, 0)
 pools.selectPool(10)
 await settled()
 assert.deepEqual(pools.outfitInfo, {id: 1, type: 10})
 assert.equal(pools.poolInfo, undefined)
 theme.updateHideUnusedPools(true)
 await settled()
 assert.equal(pools.poolType, -6)
 assert.deepEqual(calls.slice(5), [['outfit', 1, 10], ['pool', 1, -6]])
 items = [navItem(1, true), navItem(9), navItem(10)]
 await pools.updatePoolInfo()
 assert.deepEqual(pools.poolTypes, [9, 10])
 assert.equal(pools.poolType, 9)
 assert.deepEqual(calls.slice(-2), [['navigation', 1], ['outfit', 1, 9]])
})

test('all-hidden and first-run states avoid detail calls and Show all restores the first pool', async () => {
 const {pools, users, theme, calls, localStorage, useThemeStore} = poolHarness(0, async () => [navItem(9, true), navItem(1, true)])
 await pools.updatePoolInfo()
 assert.deepEqual(calls, [])
 users.userId = 1
 await pools.updatePoolInfo()
 assert.deepEqual(calls, [['navigation', 1]])
 assert.deepEqual(pools.poolTypes, [])
 assert.equal(pools.hiddenPoolCount, 2)
 assert.equal(pools.poolType, undefined)
 const sidebar = setup('AppMain', {
  ref: vueRef, watch: vueWatch, nextTick: async () => {}, onMounted: () => {}, onBeforeUnmount: () => {},
  usePoolStore: () => pools, useThemeStore: () => theme, useUserStore: () => users
 }, 'showAllPools,poolToggle')
 let focused = false
 sidebar.poolToggle.value = {focus: () => { focused = true }}
 await sidebar.showAllPools()
 assert.equal(focused, true)
 assert.equal(localStorage.getItem('hideUnusedPools'), 'false')
 assert.equal(useThemeStore(createPinia()).hideUnusedPools, false)
 assert.equal(pools.poolType, 9)
 assert.deepEqual(calls, [['navigation', 1], ['outfit', 1, 9]])
})

test('same-account refresh keeps the current dashboard and failed switches never show a previous account', async () => {
 let result = Promise.resolve([navItem(1), navItem(-6)])
 const {pools, users, calls} = poolHarness(1, () => result)
 await pools.updatePoolInfo()
 let finishOld
 result = new Promise(resolve => { finishOld = resolve })
 const old = pools.updatePoolInfo(true)
 assert.deepEqual(pools.poolTypes, [1, -6])
 assert.deepEqual(pools.poolInfo, {id: 1, type: 1})
 assert.equal(pools.loading, false)
 users.userId = 2
 assert.deepEqual(pools.poolTypes, [])
 assert.equal(pools.poolInfo, undefined)
 result = Promise.reject(Error('account 2 unavailable'))
 await pools.updatePoolInfo()
 finishOld([navItem(9)])
 await old
 assert.equal(pools.loadError, true)
 assert.deepEqual(pools.poolTypes, [])
 assert.deepEqual(calls, [['navigation', 1], ['pool', 1, 1], ['navigation', 1], ['navigation', 2]])
 result = Promise.resolve([navItem(10)])
 await pools.updatePoolInfo()
 assert.equal(pools.loadError, false)
 assert.deepEqual(pools.outfitInfo, {id: 2, type: 10})
 result = Promise.reject(Error('refresh unavailable'))
 await pools.updatePoolInfo()
 assert.equal(pools.loadError, true)
 assert.deepEqual(pools.poolTypes, [10])
 assert.deepEqual(pools.outfitInfo, {id: 2, type: 10})
})

function mountAppearance(theme, bindings) {
 return setup('ButtonColorPalette', {
  ref: vueRef, computed: vueComputed, useThemeStore: () => theme,
  defaultFrame, defaultAppearance, defaultPortraitSize, defaultShowPortraitNames, defaultReviewButtons, appearancePreviewMessages, readPreference: () => null,
  hasBundledRewardArtwork: true,
  useI18n: () => ({t: key => key, locale: vueRef('en')}),
 }, bindings)
}

test('portrait, density and font changes stay local until Apply and can be canceled or reset', () => {
 const {theme, localStorage} = poolHarness(undefined, async () => [])
 const mount = () => mountAppearance(theme, 'draft,previewStyle,cancel,apply,restoreDefaults')
 const readDraft = panel => [panel.draft.value.density, panel.draft.value.portraitSize, panel.draft.value.showPortraitNames, panel.draft.value.size]
 const defaults = ['comfortable', 96, true, 'comfortable']
 const panel = mount()
 assert.deepEqual(readDraft(panel), defaults)
 panel.draft.value.portraitSize = 160
 panel.draft.value.showPortraitNames = false
 panel.draft.value.density = 'compact'
 assert.equal(panel.previewStyle.value['--text-scale'], 1)
 assert.equal(panel.previewStyle.value['--sample-portrait-size'], '160px')
 panel.draft.value.size = 'large'
 assert.equal(panel.previewStyle.value['--text-scale'], 1.15)
 assert.equal(panel.previewStyle.value['--sample-portrait-size'], '160px')
 assert.deepEqual(readDraft(mount()), defaults)
 assert.equal(localStorage.getItem('portraitSize'), null)
 panel.apply()
 const selected = ['compact', 160, false, 'large']
 assert.deepEqual(readDraft(mount()), selected)
 panel.restoreDefaults()
 assert.deepEqual(readDraft(panel), defaults)
 assert.deepEqual(readDraft(mount()), selected)
 panel.cancel()
 assert.deepEqual(readDraft(panel), selected)
 panel.restoreDefaults()
 panel.apply()
 assert.deepEqual(readDraft(mount()), defaults)
})

test('appearance stages the checkbox until Apply, and Cancel resets the draft', () => {
 const {theme, localStorage} = poolHarness(undefined, async () => [])
 const mountPanel = () => mountAppearance(theme, 'cancel,apply,draft')
 const panel = mountPanel()
 assert.equal(panel.draft.value.hideUnusedPools, true)
 panel.draft.value.hideUnusedPools = false
 assert.equal(theme.hideUnusedPools, true)
 assert.equal(localStorage.getItem('hideUnusedPools'), null)
 assert.equal(mountPanel().draft.value.hideUnusedPools, true)
 panel.cancel()
 assert.equal(panel.draft.value.hideUnusedPools, true)
 panel.draft.value.hideUnusedPools = false
 panel.apply()
 assert.equal(theme.hideUnusedPools, false)
 assert.equal(localStorage.getItem('hideUnusedPools'), 'false')
})
