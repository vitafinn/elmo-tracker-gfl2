import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import ts from 'typescript'
import {parse} from '@vue/compiler-sfc'
import {computed as vueComputed, reactive, ref as vueRef, watch as vueWatch} from 'vue'
import {createPinia, defineStore} from 'pinia'

function setup(component, deps, bindings) {
 const source=fs.readFileSync(new URL(`../src/components/${component}.vue`,import.meta.url),'utf8')
 return runScript(parse(source).descriptor.scriptSetup.content, deps, `{${bindings}}`)
}

function runScript(source, deps, result) {
 const script=source.replace(/^import .*$/gm,'').replace(/^export /gm,'')
 const js=ts.transpileModule(script,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.None}}).outputText
 return new Function(...Object.keys(deps),`${js};return ${result};`)(...Object.values(deps))
}

const ref=value=>({value})
const computed=fn=>({get value(){return fn()}})

function harness({review=false,fail=false,refreshFails=false,itemType=10,lookup=async()=>null}={}) {
 const record={ID:'copy-2',ItemID:10,ItemType:itemType,PoolType:-6,Annotation:'',Outcome:'initial'}
 const otherCopy={...record,ID:'copy-1'}
 const scroller={scrollTop:500,scrollTo:({top})=>{scroller.scrollTop=top}}
 const anchor={isConnected:true,getBoundingClientRect:()=>({top:200}),focus:()=>{anchor.focused=true}}
 const row={dataset:{copyId:'copy-2'},querySelector:()=>review ? null : anchor}
 const focus=[]
 const calls=[]
 const props={record,review}
 let onSelectionChange
 const users={userId:1}
 const pool={loadError:false,updatePoolInfo:async silent=>{calls.push(['refresh',silent]);pool.loadError=refreshFails}}
 let resolve
 const response=new Promise(r=>{resolve=r})
 const api=setup('CharacterDetails',{
  ref,computed,watch:(_,callback,options)=>{onSelectionChange=callback;if(options?.immediate)callback()},nextTick:async()=>{},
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
  summarizeCopies:()=>({}),withFirstWeapon:()=>({}),outcomeKey:x=>x,oddsFor:()=> '50/50'
 },'records,loading,content,startEdit,save,editing,choice,visibleCopies,savedCopy,failedCopy,onDialogOpen,error,committed,openDetails,weaponLookup,weapon,selectedIndex,load')
 api.content.value={closest:()=>scroller,querySelectorAll:()=>[row],querySelector:selector=>({focus:()=>focus.push(selector)})}
 return {api,record,otherCopy,resolve,anchor,scroller,focus,calls,users}
}

test('saving from details keeps the statistics mounted and returns focus to the same copy',async()=>{
 const h=harness()
 h.resolve([h.otherCopy,h.record]);await settled()
 h.api.startEdit(h.record)
 const pending=h.api.save(h.record);await Promise.resolve();await Promise.resolve()
 assert.equal(h.api.loading.value,false)
 assert.deepEqual(h.api.visibleCopies.value,[h.otherCopy,h.record])
 await pending
 assert.equal(h.api.savedCopy.value,'copy-2');assert.equal(h.api.editing.value,null)
 assert.equal(h.scroller.scrollTop,500);assert.equal(h.anchor.focused,true)
})

test('direct Reunion review opens the exact copy immediately and refreshes its saved Unknown label',async()=>{
 const h=harness({review:true})
 assert.deepEqual(h.calls,[])
 assert.deepEqual(h.api.visibleCopies.value,[h.record])
 assert.equal(h.api.editing.value,'copy-2')
 assert.equal(h.api.choice.value,'auto')
 h.api.onDialogOpen()
 assert.deepEqual(h.focus,['.review-context'])
 assert.equal(h.scroller.scrollTop,0)
 h.api.choice.value='unknown'
 const saved={...h.record,Annotation:'unknown',Outcome:'unknown'}
 const pending=h.api.save(h.record)
 h.resolve([h.otherCopy,saved]);await pending
 assert.deepEqual(h.calls,[['save',1,'copy-2','unknown'],['history',1,10],['refresh',true]])
 assert.deepEqual(h.api.visibleCopies.value,[saved])
 assert.equal(h.api.savedCopy.value,'copy-2');assert.equal(h.api.editing.value,null)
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
 assert.deepEqual(h.calls,[['save',1,'copy-2','win'],['history',1,10],['refresh',true]])
 await h.api.openDetails(h.api.visibleCopies.value[0])
 await settled()
 assert.deepEqual(h.calls.slice(3),[['details','copy-2'],['history',1,10],['weapon',1,10]])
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
 assert.deepEqual(h.calls,[['details','copy-2'],['history',1,10],['weapon',1,10]])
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
 assert.deepEqual(h.calls,[['save',1,'copy-2','loss']])
 assert.equal(h.api.choice.value,'loss')
 assert.equal(h.api.editing.value,'copy-2');assert.equal(h.api.failedCopy.value,'copy-2');assert.equal(h.api.savedCopy.value,null)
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
 assert.equal(h.api.editing.value,'copy-2');assert.equal(h.api.failedCopy.value,'copy-2');assert.equal(h.api.savedCopy.value,null)
 assert.equal(h.focus.at(-1),'.outcome-editor [role="alert"]')
})

test('an incomplete history refresh keeps the exact copy open and reports a refresh failure',async()=>{
 const h=harness({review:true})
 h.api.choice.value='unknown'
 const pending=h.api.save(h.record)
 h.resolve([h.otherCopy]);await pending
 assert.equal(h.api.committed.value,true)
 assert.equal(h.api.editing.value,'copy-2')
 assert.equal(h.api.failedCopy.value,'copy-2')
 assert.equal(h.api.savedCopy.value,null)
 assert.deepEqual(h.api.visibleCopies.value,[h.record])
})

test('an account switch during a save stops the old review from refreshing or showing feedback',async()=>{
 const h=harness({review:true})
 const pending=h.api.save(h.record)
 h.users.userId=2
 await pending
 assert.deepEqual(h.calls,[['save',1,'copy-2','auto']])
 assert.equal(h.api.savedCopy.value,null)
 assert.equal(h.api.failedCopy.value,null)
 assert.deepEqual(h.focus,[])
})

test('search reopens a matching disclosure that a user previously collapsed',()=>{
 let searchChanged
 const api=setup('SelectorStats',{
  ref,computed,watch:(_,callback,options)=>{assert.equal(options?.flush,'post');searchChanged=callback},
  defineProps:()=>({info:{}}),defineEmits:()=>()=>{},useI18n:()=>({t:key=>key,locale:ref('en')})
 },'history')
 const disclosure={open:false}
 api.history.value={querySelectorAll:()=>[disclosure]}
 searchChanged('same doll')
 assert.equal(disclosure.open,true)
 disclosure.open=false
 searchChanged('')
 assert.equal(disclosure.open,false)
 searchChanged('same doll')
 assert.equal(disclosure.open,true)
})

function poolHarness(userId, getNavigation) {
 const users = reactive({userId})
 const values = new Map()
 const localStorage = {getItem: key => values.get(key) ?? null, setItem: (key, value) => values.set(key, value)}
 const document = {documentElement: {dataset: {}, style: {setProperty() {}}}}
 const source = name => fs.readFileSync(new URL(`../src/store/${name}.ts`, import.meta.url), 'utf8')
 const pinia = createPinia()
 const useThemeStore = runScript(source('themeStore'), {defineStore, ref: vueRef, localStorage, document}, 'useThemeStore')
 const theme = useThemeStore(pinia)
 const calls = []
 const usePoolStore = runScript(source('poolStore'), {
  defineStore, ref: vueRef, computed: vueComputed, watch: vueWatch,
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
 assert.equal(pools.poolType, 1)
 assert.deepEqual(calls.slice(5), [['outfit', 1, 10], ['pool', 1, 1]])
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
  ref: vueRef, nextTick: async () => {}, usePoolStore: () => pools, useThemeStore: () => theme, useUserStore: () => users
 }, 'showAllPools,content')
 let focused = false
 sidebar.content.value = {focus: () => { focused = true }}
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

test('settings stage the checkbox until Apply and reopening discards a canceled edit', () => {
 const {theme, localStorage} = poolHarness(undefined, async () => [])
 const panel = setup('ButtonColorPalette', {ref: vueRef, useThemeStore: () => theme}, 'open,apply,visible,hideUnusedPools')
 assert.equal(theme.hideUnusedPools, true)
 panel.open()
 panel.hideUnusedPools.value = false
 panel.visible.value = false
 assert.equal(theme.hideUnusedPools, true)
 assert.equal(localStorage.getItem('hideUnusedPools'), null)
 panel.open()
 assert.equal(panel.hideUnusedPools.value, true)
 panel.hideUnusedPools.value = false
 panel.apply()
 assert.equal(theme.hideUnusedPools, false)
 assert.equal(localStorage.getItem('hideUnusedPools'), 'false')
 assert.equal(panel.visible.value, false)
})
