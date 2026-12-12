import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import ts from 'typescript'
import {parse} from '@vue/compiler-sfc'
import {computed, effectScope, nextTick, reactive, ref, watch} from 'vue'
import {setTimeout as delay} from 'node:timers/promises'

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
  return run(scriptSetup.content, {computed, nextTick, ref, watch, ...dependencies}, bindings)
}

const {matchesRecord, useRecordedPulls} = run(readSource('utils/recordSearch.ts'), {ref, watch}, 'matchesRecord,useRecordedPulls')
const {mysteryBoxRange, mysteryBoxRangeLabel} = run(readSource('utils/mysteryBoxRange.ts'), {}, 'mysteryBoxRange,mysteryBoxRangeLabel')
const useI18n = () => ({t: (key, params) => key === 'pullControl.details' ? params : params?.tier ? `${key} ${params.tier}` : key, locale: ref('en')})
const reward = {itemId: 42, name: 'Synthetic doll', rank: 4, count: 3}
const sameName = {...reward, itemId: 17, count: 1}

function historyHarness(t, poolType = 8) {
  const owner = effectScope()
  t.after(() => owner.stop())
  const pool = reactive({poolType, poolInfo: {totalCount: 63}})
  const users = reactive({userId: 1})
  const calls = []
  const focus = []
  const request = (method, args) => new Promise(resolve => calls.push({method, args, resolve}))
  const api = owner.run(() => setup('PoolMain', {
    defineEmits: () => () => {}, useI18n, useRecordedPulls, matchesRecord,
    usePoolStore: () => pool, useUserStore: () => users,
    GetMysteryBoxPulls: (...args) => request('mystery', args),
    GetMysteryBoxPullsInRange: (...args) => request('mysteryRange', args), mysteryBoxRangeLabel,
    GetRecordedPulls: (...args) => request('normal', args),
  }, 'history,views,changeView,setRewardFilter,rewardFilterStatus,recordedStatus,result,state,allQuery,page,boxTierNote,toggleBoxTier,moveBoxTab,pagedDetail,pagedDetailLabel,selection,openDetails,restoreTrigger,clearHistoryDate,streak'))
  const anchor = name => ({
    focus: options => focus.push([name, 'focus', options]),
    scrollIntoView: options => focus.push([name, 'scroll', options]),
  })
  api.rewardFilterStatus.value = anchor('filter')
  api.recordedStatus.value = anchor('results')
  return {api, pool, users, calls, focus}
}

const page = (records = [], total = records.length) => ({page: 1, pageSize: 50, records, total})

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
  assert.deepEqual(calls[0].args, [1, false, 0, 0, '', 1])
  api.page.value = 2
  await delay(0)
  assert.deepEqual(calls[1].args, [1, false, 0, 0, '', 2])
  calls[0].resolve(page([sameName]))
  calls[1].resolve({...page([{...reward, dropTier: 3}], 63), page: 2})
  await Promise.resolve()
  key('Home')
  assert.equal(api.history.value.view, 'dolls')
  key('End')
  assert.deepEqual(keys, ['ArrowRight', '#box-tab-all', 'Home', '#box-tab-dolls', 'End', '#box-tab-all'])
  assert.equal(api.history.value.view, 'all')
  assert.equal(api.result.value.page, 2)
  assert.equal(api.result.value.records[0].rank, 4)
  await delay(0)
  assert.equal(calls.length, 2)
})

test('reward and tier filters compose, reset paging and discard stale account results', async t => {
  const {api, calls, focus, users, pool} = historyHarness(t)
  await api.setRewardFilter({...reward, itemId: -1})
  assert.equal(api.history.value.view, 'dolls')
  assert.deepEqual(focus, [])
  await api.setRewardFilter(reward)
  assert.deepEqual(focus, [['filter', 'focus', {preventScroll: true}], ['filter', 'scroll', {block: 'nearest'}]])
  await delay(0)
  assert.deepEqual(calls[0].args, [1, false, 42, 0, '', 1])
  api.page.value = 2
  await delay(0)
  assert.deepEqual(calls[1].args, [1, false, 42, 0, '', 2])
  api.toggleBoxTier()
  await delay(0)
  assert.deepEqual(calls[2].args, [1, false, 42, 5, '', 1])
  await api.setRewardFilter(sameName)
  await delay(0)
  assert.deepEqual(calls[3].args, [1, false, 17, 0, '', 1])
  for (const call of calls.slice(0, 3)) call.resolve(page([reward]))
  await Promise.resolve()
  assert.equal(api.result.value, undefined)
  api.allQuery.value = 'Synthetic'
  await api.setRewardFilter()
  await delay(0)
  assert.deepEqual(calls[4].args, [1, false, 0, 0, 'Synthetic', 1])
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
  assert.deepEqual(calls.at(-1).args, [2, 3, '', 1])
  assert.equal(calls.at(-1).method, 'normal')
  pool.poolType = 8
  assert.deepEqual(api.history.value, {view: 'dolls'})
})

test('a selected date range applies to exact reward history without affecting the doll streak', async t => {
  const {api, calls, pool} = historyHarness(t)
  pool.poolInfo.mysteryBox = {fiveStarDoll: {itemId:42, name:'Peritya'}, dolls: [{itemId:42, pullsSinceLast:0, lastPulled:150}]}
  assert.equal(api.streak.value.pulls, 0)
  const range = {startInclusive:100, endExclusive:200}
  await api.setRewardFilter(reward, range)
  await delay(0)
  assert.deepEqual(calls.at(-1).args, [1, 42, 0, 100, 200, '', 1])
  api.page.value = 2
  await delay(0)
  assert.deepEqual(calls.at(-1).args, [1, 42, 0, 100, 200, '', 2])
  await api.setRewardFilter()
  await delay(0)
  assert.deepEqual(calls.at(-1).args, [1, 0, 0, 100, 200, '', 1])
  await api.clearHistoryDate()
  await delay(0)
  assert.deepEqual(calls.at(-1).args, [1, false, 0, 0, '', 1])
  assert.equal(api.streak.value.pulls, 0)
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
  const record = {ID: '9', ItemID: 42, BannerID: 20, PoolType: 8, Name: 'Peritya', Count: 1200, Timestamp: 1767225600}
  const pull = {id: '9', itemId: 42, bannerId: 20}
  pool.poolInfo.recordList = [record]
  assert.deepEqual(api.pagedDetail(pull), record)
  assert.equal(api.pagedDetail({...pull, bannerId: 21}), undefined)
  assert.equal(api.pagedDetail({...pull, itemId: 12}), undefined)
  assert.deepEqual(api.pagedDetailLabel(record), {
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
