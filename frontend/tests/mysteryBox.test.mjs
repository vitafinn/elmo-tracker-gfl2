import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import ts from 'typescript'
import {parse} from '@vue/compiler-sfc'
import {computed, effectScope, nextTick, onScopeDispose, reactive, ref, shallowRef, watch} from 'vue'
import {setTimeout as delay} from 'node:timers/promises'
import * as reviewUtils from '../src/utils/pullReview.ts'
import {supportsBannerTargets} from '../src/utils/bannerTargets.ts'

function readSource(path) {
  return fs.readFileSync(new URL(`../src/${path}`, import.meta.url), 'utf8')
}

function run(source, dependencies, bindings) {
  const script = source.replace(/^import .*$/gm, '').replace(/^export /gm, '')
  const js = ts.transpileModule(script, {compilerOptions: {target: ts.ScriptTarget.ES2022}}).outputText
  return new Function(...Object.keys(dependencies), `${js};return {${bindings}}`)(...Object.values(dependencies))
}

function setup(component, dependencies, bindings) {
  const {scriptSetup} = parse(readSource(`components/${component}.vue`)).descriptor
  return run(scriptSetup.content, {computed, nextTick, onScopeDispose, ref, shallowRef, watch, defineExpose: () => {}, ...dependencies}, bindings)
}

const {useRecordedPulls} = run(readSource('utils/recordSearch.ts'), {ref, shallowRef, watch}, 'useRecordedPulls')
const {canOpenPull} = run(readSource('utils/itemHistory.ts'), {}, 'canOpenPull')
const {localDate, mysteryBoxRange, mysteryBoxRangeLabel} = run(readSource('utils/mysteryBoxRange.ts'), {}, 'localDate,mysteryBoxRange,mysteryBoxRangeLabel')
const {filteredHistoryMessages} = run(readSource('i18n/filteredHistory.ts'), {}, 'filteredHistoryMessages')
const useI18n = () => ({t: (key, params) => key === 'pullControl.details' ? params : params?.tier ? `${key} ${params.tier}` : key, locale: ref('en')})
const reward = {itemId: 42, name: 'Synthetic doll', rank: 4, count: 3}
const sameName = {...reward, itemId: 17, count: 1}

function historyHarness(t, poolType = 8, GetBannerTargets = async () => []) {
  const owner = effectScope()
  t.after(() => owner.stop())
  const pool = reactive({poolType, poolInfo: {totalCount: 63}, async updatePoolInfo() {
    this.poolInfo = {...this.poolInfo}
  }})
  const users = reactive({userId: 1})
  const calls = []
  const focus = []
  const request = (method, args) => new Promise(resolve => calls.push({method, args, resolve}))
  const historyAdapter = run(readSource('utils/filteredHistory.ts'), {
    localDate,
    GetFilteredHistory: (...args) => request('GetFilteredHistory', args),
    ExportFilteredHistoryCSV: (...args) => request('ExportFilteredHistoryCSV', args),
  }, 'getFilteredHistory,exportFilteredHistory,historyDateBounds')
  const api = owner.run(() => setup('PoolMain', {
    defineEmits: () => () => {}, useI18n, useRecordedPulls, filteredHistoryMessages,
    readPreference: () => null, writePreference: () => {},
    usePoolStore: () => pool, useUserStore: () => users,
    useThemeStore: () => ({density: 'comfortable', portraitSize: 96, showPortraitNames: true}),
    mysteryBoxRange, mysteryBoxRangeLabel, ...reviewUtils, supportsBannerTargets, GetBannerTargets,
    ClipboardSetText: async name => name === 'Loreley', ...historyAdapter, canOpenPull,
    GetItemHistory: (...args) => request('GetItemHistory', args),
  }, 'rosterSnapshot,choosePeriod,copyNotice,copyName,history,historyLayout,activeLayout,views,changeView,setRewardFilter,rewardFilterStatus,recordedStatus,result,state,allQuery,page,boxTierNote,toggleBoxTier,moveBoxTab,pagedDetail,pagedDetailLabel,selection,openDetails,openPagedDetails,hasRemoteDetails,detailError,restoreTrigger,clearHistoryDate,streak,acrossPools,changeScope,selectBanner,periodScope,choosePeriodBanner,viewBanner,bannerFilterStatus,filterCount,clearFilters,fromDate,throughDate,rank,outcome,exportMatches,exportNotice,range,turnPage,savePageSize,pageSize,historyTable,canLoadMore,loadMore,refreshBannerTargetResults'))
  const anchor = name => ({
    focus: options => focus.push([name, 'focus', options]),
    scrollIntoView: options => focus.push([name, 'scroll', options]),
  })
  api.rewardFilterStatus.value = anchor('filter')
  api.recordedStatus.value = anchor('results')
  return {api, pool, users, calls, focus}
}

const page = (records = [], total = records.length) => ({
  page: 1, pageSize: 50, records, total, banners: [],
  coverage: {saved: total, undated: 0, unknownRank: 0, first: 0, last: 0},
})

function assertHistoryCall(call, {userId = 1, poolType = 8, page = 1, ...filters} = {}) {
  assert.equal(call.method, 'GetFilteredHistory')
  assert.deepEqual(call.args, [userId, {
    poolType, acrossPools: false, banner: '', query: '', startInclusive: 0, endExclusive: 0,
    rank: 0, outcome: '', itemId: 0, boxTier: 0, pageSize: 50, ...filters,
  }, page])
}

test('a new Custom or Reunion period replaces cached targets without reloading history', async t => {
  for (const type of [6, 7, -6, -7]) {
    const catalogs = []
    const {api, calls, pool} = historyHarness(t, type, (userId, category) => {
      assert.deepEqual([userId, category], [1, type])
      return new Promise(resolve => catalogs.push(resolve))
    })
    await delay(0)
    assert.equal(catalogs.length, 1)
    const count = calls.length
    const period = {id: 901, status:'active'}
    pool.poolInfo = {totalCount: 63, bannerPeriods: [period]}
    await nextTick()
    assert.equal(catalogs.length, 2)
    catalogs[1]([{bannerId: 901}])
    await nextTick()
    catalogs[0]([])
    await nextTick()
    assert.deepEqual(api.rosterSnapshot.value, {state:'ready',banners:[{bannerId:901}]})
    pool.poolInfo = {totalCount: 63, bannerPeriods: [{...period}]}
    await nextTick()
    assert.equal(catalogs.length, 2)
    pool.poolInfo.bannerPeriods[0].status = 'expired'
    await nextTick()
    assert.equal(catalogs.length, 3)
    assert.equal(calls.length, count)
  }
})

test('unchanged background snapshots retain page two, changed history reloads in place', async t => {
  for (const type of [6, 7, -6, -7, 9, 10]) {
    const {api, calls, pool, users} = historyHarness(t, type)
    api.page.value = 2
    await delay(0)
    const shown = {...page([reward], 51), page: 2}
    calls.at(-1).resolve(shown)
    await nextTick()
    const count = calls.length
    pool.poolInfo = {...pool.poolInfo}
    await nextTick()
    await delay(0)
    assert.equal(calls.length, count)
    assert.equal(api.result.value, shown)
    users.historyCheckRevision = 1
    await nextTick()
    await delay(0)
    assert.equal(calls.length, count + 1)
    assert.equal(calls.at(-1).args[2], 2)
    assert.equal(api.result.value, shown)
    calls.at(-1).resolve({...shown, records: [sameName]})
    await nextTick()
    assert.equal(api.result.value.records[0], sameName)
    users.userId++
    assert.equal(api.result.value, undefined)
  }
})

test('changing page size retains the first record and rejects invalid sizes', async t => {
  const {api, calls} = historyHarness(t, 3)
  api.page.value = 3
  await delay(0)
  calls.at(-1).resolve({...page([reward], 402), page:3})
  await nextTick()
  api.savePageSize(25)
  await delay(0)
  assertHistoryCall(calls.at(-1), {poolType:3, page:5, pageSize:25, rank:5})
  assert.equal(api.result.value.records[0], reward)
  calls.at(-1).resolve({...page([reward], 402), page:5, pageSize:25})
  await nextTick()
  api.savePageSize(0)
  assert.equal(api.pageSize.value, 25)
  api.savePageSize(200)
  await delay(0)
  assertHistoryCall(calls.at(-1), {poolType:3, page:1, pageSize:200, rank:5})
})

test('history shortcuts preserve filters and use local calendar days across a DST change', async t => {
  const {api, calls} = historyHarness(t, 3)
  const now = new Date(2026, 2, 10, 21)
  api.outcome.value = 'featured'
  api.choosePeriod('last30', now)
  await delay(5)
  assert.equal(api.fromDate.value, '2026-02-09')
  assert.equal(api.throughDate.value, '2026-03-10')
  assertHistoryCall(calls.at(-1), {poolType: 3, rank: 5, outcome: 'featured',
    startInclusive: new Date(2026, 1, 9).getTime()/1000, endExclusive: new Date(2026, 2, 11).getTime()/1000})
  api.choosePeriod('month', now)
  assert.equal(api.fromDate.value, '2026-03-01')
  api.choosePeriod('lifetime', now)
  await delay(5)
  assertHistoryCall(calls.at(-1), {poolType: 3, rank: 5, outcome: 'featured'})
  await api.copyName('Loreley')
  assert.equal(api.copyNotice.value, 'historyFilters.copied')
  await api.copyName('copy failed')
  assert.equal(api.copyNotice.value, 'historyFilters.copyFailed')
  api.page.value = 2
  assert.equal(api.copyNotice.value, '')
})

test('date shortcuts replace a Mystery Box date drill-down and keep the selected reward', async t => {
  const {api, calls} = historyHarness(t)
  await api.setRewardFilter(reward, {startInclusive: 10, endExclusive: 30})
  api.choosePeriod('month', new Date(2026, 11, 12))
  await delay(5)
  assertHistoryCall(calls.at(-1), {itemId: reward.itemId,
    startInclusive: new Date(2026, 11, 1).getTime()/1000, endExclusive: new Date(2026, 11, 13).getTime()/1000})
})

test('Mystery Box defaults to copy history and preserves the All Pulls page across keyboard tab changes', async t => {
  const {api, calls} = historyHarness(t)
  assert.deepEqual(api.views.value, ['dolls', 'all'])
  assert.equal(api.history.value.view, 'dolls')
  await delay(0)
  assert.equal(calls.length, 0)
  const keys = []
  const key = key => api.moveBoxTab({key, preventDefault: () => keys.push(key), currentTarget: {
    querySelector: selector => ({focus: () => keys.push(selector)}),
  }})
  key('ArrowRight')
  await delay(0)
  assertHistoryCall(calls[0])
  api.page.value = 2
  await delay(0)
  assertHistoryCall(calls[1], {page: 2})
  calls[1].resolve({...page([{...reward, dropTier: 3}], 51), page: 2})
  await Promise.resolve()
  calls[0].resolve(page([sameName]))
  await Promise.resolve()
  key('Home')
  assert.equal(api.history.value.view, 'dolls')
  key('End')
  assert.deepEqual(keys, ['ArrowRight', '#box-tab-all', 'Home', '#box-tab-dolls', 'End', '#box-tab-all'])
  assert.equal(api.history.value.view, 'all')
  assert.equal(api.result.value.page, 2)
  assert.equal(api.result.value.records[0].rank, 4)
  assert.deepEqual(api.range.value, {start: 51, end: 51, total: 51})
  await delay(0)
  assert.equal(calls.length, 2)
})

test('manual load more keeps the Mystery Box page and moves focus only for keyboard activation', async t => {
  const {api, calls, focus} = historyHarness(t)
  api.changeView('all')
  await delay(0)
  const rows = (start, count) => Array.from({length:count}, (_, i) => ({...reward, id:String(start + i)}))
  const total = 101
  const first = rows(1, 50)
  calls[0].resolve(page(first, total))
  await nextTick()
  assert.equal(api.canLoadMore.value, true)
  const button = {isConnected:true, ownerDocument:{}}
  button.ownerDocument.activeElement = button
  const row = index => ({
    focus: options => focus.push([index, 'focus', options]),
    scrollIntoView: options => focus.push([index, 'scroll', options]),
  })
  api.historyTable.value = {querySelectorAll: () => Array.from({length:total}, (_, index) => row(index))}

  const pointer = api.loadMore({detail:1, currentTarget:button})
  assertHistoryCall(calls[1], {page:2})
  const middle = rows(51, 50)
  calls[1].resolve({...page(middle, total), page:2})
  await pointer
  assert.deepEqual(focus, [])
  assert.deepEqual(api.result.value.records, [...first, ...middle])
  assert.deepEqual(api.range.value, {start:1, end:100, total})
  assert.equal(api.result.value.page, 1)

  const keyboard = api.loadMore({detail:0, currentTarget:button})
  assertHistoryCall(calls[2], {page:3})
  calls[2].resolve({...page(rows(101, 1), total), page:3})
  await keyboard
  assert.deepEqual(focus, [[100, 'focus', {preventScroll:true}], [100, 'scroll', {block:'nearest', inline:'nearest'}]])
  assert.deepEqual(api.range.value, {start:1, end:101, total})
  assert.equal(api.canLoadMore.value, false)
  api.turnPage(2)
  await delay(0)
  assertHistoryCall(calls[3], {page:2})
  calls[3].resolve({...page(middle, total), page:2})
  await nextTick()
  assert.deepEqual(api.range.value, {start:51, end:100, total})
})

test('reward and tier filters compose, reset paging and discard stale account results', async t => {
  const {api, calls, focus, users, pool} = historyHarness(t)
  await api.setRewardFilter({...reward, itemId: -1})
  assert.equal(api.history.value.view, 'dolls')
  assert.deepEqual(focus, [])
  await api.setRewardFilter(reward)
  assert.deepEqual(focus, [['filter', 'focus', {preventScroll: true}], ['filter', 'scroll', {block: 'nearest'}]])
  await delay(0)
  assertHistoryCall(calls[0], {itemId: 42})
  api.page.value = 2
  await delay(0)
  assertHistoryCall(calls[1], {itemId: 42, page: 2})
  api.toggleBoxTier()
  await delay(0)
  assertHistoryCall(calls[2], {itemId: 42, boxTier: 5})
  await api.setRewardFilter(sameName)
  await delay(0)
  assertHistoryCall(calls[3], {itemId: 17})
  for (const call of calls.slice(0, 3)) call.resolve(page([reward]))
  await Promise.resolve()
  assert.equal(api.result.value, undefined)
  api.allQuery.value = 'Synthetic'
  await api.setRewardFilter()
  await delay(0)
  assertHistoryCall(calls[4], {query: 'Synthetic'})
  users.userId = 2
  await delay(0)
  assert.deepEqual(api.history.value, {view: 'dolls'})
  assert.equal(calls.length, 5)
  calls[3].resolve(page([sameName]))
  calls[4].resolve(page([reward]))
  await Promise.resolve()
  assert.equal(api.result.value, undefined)
  pool.poolType = 3
  assert.deepEqual(api.history.value, {view: 'fiveStar'})
  api.changeView('all')
  await delay(0)
  assertHistoryCall(calls.at(-1), {userId: 2, poolType: 3})
  pool.poolType = 8
  assert.deepEqual(api.history.value, {view: 'dolls'})
})

test('a selected date range applies to exact reward history without affecting the doll streak', async t => {
  const {api, calls, pool, focus} = historyHarness(t)
  pool.poolInfo.mysteryBox = {fiveStarDoll: {itemId:42, name:'Peritya'}, dolls: [{itemId:42, pullsSinceLast:0, lastPulled:150}]}
  assert.equal(api.streak.value.pulls, 0)
  const range = {startInclusive:100, endExclusive:200}
  await api.setRewardFilter(reward, range)
  await delay(0)
  assertHistoryCall(calls.at(-1), {...range, itemId: 42})
  api.toggleBoxTier()
  await delay(0)
  assertHistoryCall(calls.at(-1), {...range, itemId: 42, boxTier: 5})
  api.page.value = 2
  await delay(0)
  assertHistoryCall(calls.at(-1), {...range, itemId: 42, boxTier: 5, page: 2})
  await api.setRewardFilter()
  await delay(0)
  assertHistoryCall(calls.at(-1), {...range, boxTier: 5})
  await api.clearHistoryDate()
  await delay(0)
  assertHistoryCall(calls.at(-1), {boxTier: 5})
  assert.deepEqual(focus.at(-1), ['results', 'focus', {preventScroll: true}])
  assert.equal(api.streak.value.pulls, 0)
})

test('banner, dates, rarity, outcome and search compose across pools for paging and export', async t => {
  const {api, calls} = historyHarness(t, 3)
  await delay(0)
  assertHistoryCall(calls[0], {poolType: 3, rank: 5})

  api.changeView('all')
  api.acrossPools.value = true
  api.changeScope()
  await delay(0)
  const banner = {id: 2147483649, name: 'Synthetic banner'}
  const across = calls.at(-1)
  assertHistoryCall(across, {poolType: 3, acrossPools: true})
  across.resolve({...page(), banners: [banner]})
  await Promise.resolve()
  await nextTick()
  api.selectBanner({target: {value: String(banner.id)}})
  api.fromDate.value = '2026-03-08'
  api.throughDate.value = '2026-03-08'
  api.rank.value = 4
  api.outcome.value = 'loss'
  api.allQuery.value = '  Synthetic  '
  const combined = {
    poolType: 3, acrossPools: true, banner: '2147483649', rank: 4, outcome: 'loss', query: 'Synthetic',
    startInclusive: new Date(2026, 2, 8).getTime() / 1000,
    endExclusive: new Date(2026, 2, 9).getTime() / 1000,
  }
  await delay(260)
  const first = calls.at(-1)
  assertHistoryCall(first, combined)
  first.resolve(page(Array.from({length: 50}, (_, index) => ({...reward, id: String(51 - index)})), 51))
  await nextTick()

  api.turnPage(2)
  await delay(0)
  const second = calls.at(-1)
  assertHistoryCall(second, {...combined, page: 2})
  second.resolve({...page([{...reward, id: '1'}], 51), page: 2})
  await nextTick()
  assert.deepEqual(api.range.value, {start: 51, end: 51, total: 51})
  api.turnPage(3)
  assert.equal(api.page.value, 2)

  const exported = api.exportMatches()
  const csv = calls.at(-1)
  assert.equal(csv.method, 'ExportFilteredHistoryCSV')
  assert.deepEqual(csv.args, first.args.slice(0, 2))
  csv.resolve(true)
  await exported
  assert.equal(api.exportNotice.value, 'historyFilters.exported')

  api.acrossPools.value = false
  api.changeScope()
  assert.equal(api.page.value, 1)
  await delay(0)
  const local = calls.at(-1)
  const localFilters = {...combined, acrossPools: false, banner: '', outcome: ''}
  assertHistoryCall(local, localFilters)

  api.throughDate.value = '2026-03-07'
  local.resolve(page([reward]))
  await delay(0)
  assert.equal(calls.at(-1), local)
  assert.equal(api.state.value, 'idle')
  assert.equal(api.result.value, undefined)

  api.throughDate.value = ''
  await delay(0)
  assertHistoryCall(calls.at(-1), {...localFilters, endExclusive: 0})
})

test('each Custom and Reunion category keeps search, layout and filters across banner changes and CSV export', async t => {
  for (const poolType of [6, 7, -6, -7]) {
    const {api, calls, pool} = historyHarness(t, poolType)
    const first = {id: 111, name: 'Same label'}
    const second = {id: 112, name: 'Same label'}
    pool.poolInfo.bannerPeriods = [first, second]
    api.historyLayout.value = 'grid'
    api.allQuery.value = ' Tololo '
    api.fromDate.value = '2026-04-01'
    api.outcome.value = 'loss'
    api.page.value = 2
    api.choosePeriodBanner(first)
    const filters = {poolType, query: 'Tololo', rank: 5, outcome: 'loss', startInclusive: new Date(2026, 3, 1).getTime()/1000}
    await delay(5)
    const pending = calls.at(-1)
    assertHistoryCall(pending, {...filters, banner: '111'})
    assert.equal(api.filterCount.value, 2)
    api.choosePeriodBanner(second)
    await delay(5)
    assertHistoryCall(calls.at(-1), {...filters, banner: '112'})
    calls.at(-1).resolve(page([{...reward, name: 'Tololo', rank: 5, bannerId: second.id}]))
    await nextTick()
    pending.resolve(page())
    await nextTick()
    assert.equal(api.result.value.records[0].bannerId, second.id)
    const saving = api.exportMatches()
    const exportCall = calls.at(-1)
    assert.equal(exportCall.method, 'ExportFilteredHistoryCSV')
    assert.deepEqual(exportCall.args, calls.at(-2).args.slice(0, 2))
    exportCall.resolve(true)
    await saving
    api.choosePeriodBanner(undefined)
    await delay(5)
    assertHistoryCall(calls.at(-1), filters)
    assert.equal(api.activeLayout.value, 'grid')
    assert.equal(api.allQuery.value, ' Tololo ')
    assert.equal(api.filterCount.value, 2)
    await api.viewBanner(first, {isConnected: true})
    await delay(5)
    assertHistoryCall(calls.at(-1), {...filters, banner: '111'})
    api.changeView('all')
    api.rank.value = 4
    api.outcome.value = ''
    api.choosePeriodBanner(second)
    await delay(5)
    assertHistoryCall(calls.at(-1), {...filters, rank: 4, outcome: '', banner: '112'})
    api.clearFilters()
    // Clearing search text uses the same debounce as typing into the field.
    await delay(270)
    assertHistoryCall(calls.at(-1), {poolType, banner: '112'})
    assert.equal(api.filterCount.value, 0)
    api.acrossPools.value = true
    api.changeScope()
    assert.equal(api.periodScope.value, false)
    assert.equal(api.history.value.banner, undefined)
    api.choosePeriodBanner(second)
    assert.equal(api.history.value.banner, undefined)
    await api.viewBanner(first, {isConnected: true})
    await delay(5)
    assertHistoryCall(calls.at(-1), {poolType, banner: '111'})
    pool.poolType = 1
    assert.equal(api.periodScope.value, false)
    assert.equal(api.history.value.banner, undefined)
  }
})

test('switching history layouts keeps the current request and page, and local Box history uses the list', async t => {
  const {api, calls} = historyHarness(t)
  api.changeView('all')
  await delay(0)
  assert.equal(api.activeLayout.value, 'list')
  api.acrossPools.value = true
  api.changeScope()
  await delay(0)
  assert.equal(api.activeLayout.value, 'cards')
  api.page.value = 2
  await delay(0)
  const pending = calls.at(-1)
  const requestCount = calls.length
  api.historyLayout.value = 'grid'
  await delay(0)
  assert.equal(api.activeLayout.value, 'grid')
  assert.equal(api.page.value, 2)
  assert.equal(calls.length, requestCount)
  assertHistoryCall(pending, {acrossPools: true, page: 2})
  pending.resolve({...page([reward], 51), page: 2})
  await nextTick()
  assert.equal(api.result.value.records[0], reward)
  api.acrossPools.value = false
  api.changeScope()
  assert.equal(api.activeLayout.value, 'list')
  assert.equal(api.historyLayout.value, 'grid')
})

test('returning to outfit-only history clears the hidden rarity filter', async t => {
  const {api, calls} = historyHarness(t, 9)
  api.acrossPools.value = true
  api.changeScope()
  api.rank.value = 5
  await delay(0)
  assertHistoryCall(calls[0], {poolType: 9, acrossPools: true, rank: 5})
  api.acrossPools.value = false
  api.changeScope()
  await delay(0)
  assertHistoryCall(calls[1], {poolType: 9})
})

test('range presets and custom inputs use complete local calendar days', () => {
  const now = new Date(2026, 11, 11, 17, 52)
  const day = (y,m,d) => new Date(y,m,d).getTime() / 1000
  assert.equal(mysteryBoxRange('lifetime', now), undefined)
  assert.deepEqual(mysteryBoxRange('month', now), {startInclusive:day(2026,11,1), endExclusive:day(2026,11,12)})
  assert.deepEqual(mysteryBoxRange('last30', now), {startInclusive:day(2026,10,12), endExclusive:day(2026,11,12)})
  assert.deepEqual(mysteryBoxRange('custom', now, '2026-03-08', '2026-03-08'), {startInclusive:day(2026,2,8), endExclusive:day(2026,2,9)})
  assert.equal(mysteryBoxRange('custom', now, '2026-02-29', '2026-03-03'), undefined)
  assert.equal(mysteryBoxRange('custom', now, '2026-12-02', '2026-12-01'), undefined)
})

test('paged details require a matching record and restore focus after closing', t => {
  const {api, pool} = historyHarness(t)
  const record = {ID: '9007199254740993', ItemID: 42, BannerID: 20, PoolType: 8, Name: 'Peritya', Count: 1200, Timestamp: 1767225600}
  const pull = {id: '9007199254740993', itemId: 42, bannerId: 20, poolType: 8, name: record.Name, timestamp: record.Timestamp}
  pool.poolInfo.recordList = [record]
  assert.deepEqual(api.pagedDetail(pull), record)
  assert.equal(api.pagedDetail({...pull, id: '9007199254740992'}), undefined)
  assert.equal(api.pagedDetail({...pull, poolType: 3}), undefined)
  assert.equal(api.pagedDetail({...pull, bannerId: 21}), undefined)
  assert.equal(api.pagedDetail({...pull, itemId: 12}), undefined)
  assert.deepEqual(api.pagedDetailLabel(pull, record), {
    name: 'Peritya', count: '1,200',
    date: new Intl.DateTimeFormat('en', {dateStyle: 'medium', timeStyle: 'medium'}).format(record.Timestamp * 1000),
  })
  const restored = []
  api.openDetails(record, {isConnected: true, focus: options => restored.push(options)})
  assert.deepEqual(api.selection.value, {record, review: false})
  api.restoreTrigger()
  assert.deepEqual(restored, [])
  api.selection.value = null
  api.restoreTrigger()
  api.restoreTrigger()
  assert.deepEqual(restored, [{preventScroll: true}])
})

test('remote details reject incompatible rows and ignore stale responses', async t => {
  const {api, calls, users, focus} = historyHarness(t, 3)
  const pull = {id: '9007199254740993', itemId: 42, bannerId: 20, poolType: 4, rank: 5}
  const record = {ID: pull.id, ItemID: pull.itemId, BannerID: pull.bannerId, PoolType: pull.poolType}
  const trigger = {isConnected: true, focus: options => focus.push(['trigger', 'focus', options])}
  const activate = (row = pull) => api.openPagedDetails({detail: 0, currentTarget: trigger}, row)
  activate()
  assert.equal(calls.length, 0)
  api.acrossPools.value = true
  for (const row of [{...pull, poolType: 3}, {...pull, rank: 4}, {...pull, poolType: 9}, {...pull, outfitCategory: 'main'}]) {
    assert.equal(api.hasRemoteDetails(row), false)
    activate(row)
  }
  assert.equal(calls.length, 0)
  activate()
  activate()
  assert.deepEqual(calls.map(({method, args}) => [method, args]), [['GetItemHistory', [1, 42]]])
  calls.at(-1).resolve([{...record, ID: '9007199254740992'}, {...record, ItemID: 43}, {...record, BannerID: 21}, {...record, PoolType: 6}])
  await nextTick()
  assert.equal(api.selection.value, null)
  assert.equal(api.detailError.value, true)

  activate()
  const stale = calls.at(-1)
  api.allQuery.value = 'changed scope'
  activate()
  stale.resolve([record])
  await nextTick()
  assert.equal(api.selection.value, null)
  calls.at(-1).resolve([record])
  await nextTick()
  assert.deepEqual(api.selection.value, {record, review: false})
  const count = calls.length
  activate()
  assert.equal(calls.length, count)
  api.selection.value = null
  trigger.isConnected = false
  api.restoreTrigger()
  assert.deepEqual(focus.at(-1), ['results', 'focus', {preventScroll: true}])

  trigger.isConnected = true
  activate()
  users.userId = 2
  calls.at(-1).resolve([record])
  await nextTick()
  assert.equal(api.selection.value, null)
})

test('copy history paginates saved dates and gaps and keeps rows without details', () => {
  const record = {ID: '52', ItemID: 42}
  const doll = {itemId: 42, name: 'Peritya', count: 52, copies: Array.from({length: 52}, (_, index) => ({
    id: String(52 - index), timestamp: index < 51 ? 1767225600 - index : 0,
    ...(index < 51 && {gap: 10 + index}),
  }))}
  const api = setup('MysteryBoxDolls', {
    defineProps: () => ({doll, total: 520, findRecord: (id, itemId) => id === '52' && itemId === 42 ? record : undefined}),
    defineEmits: () => () => {}, useI18n,
  }, 'page,pageCount,rows,rate')
  assert.equal(api.pageCount.value, 2)
  assert.equal(api.rate.value, '10%')
  assert.equal(api.rows.value.length, 50)
  assert.deepEqual(api.rows.value[0], {...doll.copies[0], record})
  api.page.value = 2
  assert.deepEqual(api.rows.value, doll.copies.slice(50).map(copy => ({...copy, record: undefined})))
})

test('Mystery Box rows show a tier note for mismatched or unknown tiers', t => {
  const {api} = historyHarness(t)
  assert.equal(api.boxTierNote({rank: 2, dropTier: 3}), 'mysteryBox.boxTier 3')
  assert.equal(api.boxTierNote({rank: 5, dropTier: 3}), 'mysteryBox.boxTier 3')
  assert.equal(api.boxTierNote({rank: 5, dropTier: 5}), undefined)
  assert.equal(api.boxTierNote({rank: 2}), 'mysteryBox.unknownBoxTier')
  assert.equal(api.boxTierNote({rank: 0, dropTier: 0}), 'mysteryBox.unknownBoxTier')
})

test('reward sorting and rarity mix use item grades while trends use box tiers', () => {
  const rarities = [{rank: 2, count: 4}, {rank: 4, count: 4}, {rank: 5, count: 4}]
  const info = reactive({totalCount: 12, rank5Count: 1, unknownRankCount: 1, mysteryBox: {
    rarities,
    rewards: [sameName, reward,
      {itemId: 53, name: 'Material', rank: 2, count: 4},
      {itemId: 54, name: 'Other material', rank: 5, count: 3},
      {itemId: 55, name: 'Peritya', rank: 5, count: 1},
    ],
    recent100: {pulls: 10, fiveStars: 0, unknown: 1},
    recent500: {pulls: 11, fiveStars: 1, unknown: 1},
    months: [{month: '2026-01', pulls: 11, fiveStars: 1}],
  }})
  const api = setup('MysteryBoxStats', {defineProps: () => ({info, userId: 1}), defineEmits: () => () => {}, useI18n, mysteryBoxRange, mysteryBoxRangeLabel}, 'rarities,rewards,sortBy,share,barWidth,samples,months,resourceAmount')
  const ids = () => api.rewards.value.map(row => row.itemId)
  assert.deepEqual(ids(), [53, 42, 54, 17, 55])
  api.sortBy('count')
  assert.deepEqual(ids(), [17, 55, 42, 54, 53])
  api.sortBy('name')
  assert.deepEqual(ids(), [53, 54, 55, 17, 42])
  api.sortBy('rank')
  assert.deepEqual(ids(), [54, 55, 17, 42, 53])
  assert.deepEqual(api.rarities.value, rarities)
  info.mysteryBox.rarities = [...rarities, {rank: 0, count: 1}]
  assert.deepEqual(api.rarities.value.at(-1), {rank: 0, count: 1})
  info.mysteryBox.rarities = undefined
  assert.deepEqual(api.rarities.value, [])
  assert.equal(api.share(4, 12), '33.33%')
  assert.equal(api.barWidth(4, 16), '25%')
  assert.deepEqual(api.samples.value.map(({pulls, fiveStars}) => [pulls, fiveStars]), [[10, 0], [11, 1], [12, 1]])
  assert.equal(api.months.value[0].fiveStars, 1)
  assert.equal(api.resourceAmount({resource: true}, 1200), '1,200')
  assert.equal(api.resourceAmount({resource: true}), 'mysteryBox.payoutUnknown')
  assert.equal(api.resourceAmount({resource: false}), '—')
})

test('saving a review refreshes the appended rows from a later numbered page', async t => {
  const {api, calls} = historyHarness(t, 6)
  const rows = (start, count) => Array.from({length:count}, (_, i) => ({...reward, id:String(start + i), rank:5, poolType:6}))
  const button = {isConnected:true, ownerDocument:{}}
  const middle = rows(51, 50)
  const last = rows(101, 5)
  api.page.value = 2
  await delay(0)
  assertHistoryCall(calls[0], {poolType:6, rank:5, page:2})
  calls[0].resolve({...page(middle, 105), page:2})
  await nextTick()
  const loading = api.loadMore({detail:1, currentTarget:button})
  assertHistoryCall(calls[1], {poolType:6, rank:5, page:3})
  calls[1].resolve({...page(last, 105), page:3})
  await loading

  // This is the refresh callback CharacterDetails invokes after saving a review.
  assert.equal(await api.refreshBannerTargetResults(1, 6), true)
  await delay(0)
  assertHistoryCall(calls[2], {poolType:6, rank:5, page:2})
  calls[2].resolve({...page(middle, 105), page:2})
  await nextTick()
  assertHistoryCall(calls[3], {poolType:6, rank:5, page:3})
  assert.deepEqual(api.range.value, {start:51, end:105, total:105})
  const reviewed = {...last[0], outcome:'win'}
  calls[3].resolve({...page([reviewed, ...last.slice(1)], 105), page:3})
  await delay(0)
  assert.deepEqual(api.result.value.records, [...middle, reviewed, ...last.slice(1)])
  assert.deepEqual(api.range.value, {start:51, end:105, total:105})
  assert.equal(api.page.value, 2)
  assert.equal(api.state.value, 'ready')

  api.savePageSize(100)
  await delay(0)
  assertHistoryCall(calls[4], {poolType:6, rank:5, pageSize:100})
  calls[4].resolve({...page(rows(1, 100), 105), pageSize:100})
  await delay(0)
  assert.deepEqual(api.range.value, {start:1, end:100, total:105})
  assert.equal(calls.length, 5)
})
