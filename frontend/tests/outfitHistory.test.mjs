import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {compileScript, parse} from '@vue/compiler-sfc'
import {computed, effectScope, nextTick, reactive, ref, watch} from 'vue'
import ts from 'typescript'
import {outfitHistoryMessages} from '../src/i18n/outfitHistory.ts'
import {matchesRecord} from '../src/utils/recordSearch.ts'

function setup(t, info) {
  const source = readFileSync(new URL('../src/components/OutfitStats.vue', import.meta.url), 'utf8')
  const {descriptor} = parse(source, {filename: 'OutfitStats.vue'})
  compileScript(descriptor, {id: 'outfit-history-test', inlineTemplate: true})
  const script = descriptor.scriptSetup.content.replace(/^import .*$/gm, '')
  const {outputText} = ts.transpileModule(script, {compilerOptions: {target: ts.ScriptTarget.ES2022}})
  const scope = effectScope()
  t.after(() => scope.stop())
  const searchInput = ref(null)
  const historyRows = ref([])
  const dependencies = {
    computed, nextTick, reactive, ref, watch, matchesRecord, outfitHistoryMessages,
    defineProps: () => ({info}),
    useTemplateRef: name => ({searchInput, historyRows})[name],
    useI18n: () => ({t: key => key, locale: ref('en')}),
    validBannerDate: timestamp => timestamp > 0,
    commonBannerDeadline: dates => dates[0],
    useBannerDeadlines: () => ({hasEnded: () => false}),
  }
  return scope.run(() => new Function(...Object.keys(dependencies), `${outputText}
    return {query, category, matchingCount, visibleGroups, filtered, rewardItems, views,
      clearFilters, jumpToSavedPull, showMore, searchInput, historyRows}
  `)(...Object.values(dependencies)))
}

const pull = (accessNumber, name, category, searchNames = []) => ({itemId: accessNumber, accessNumber, name, category, searchNames})
const season = (id, status, records, metadata = {}) => ({
  id, status, records, name: `Pool ${id}`, totalCount: records.length, startTime: 0, endTime: 0, ...metadata,
})

test('one outfit query filters active and saved seasons, with full counts and owner metadata intact', async t => {
  const active = season(1, 'active', [pull(1, 'Coat', 'limited', ['外套']), pull(2, 'Token', 'normal')], {
    themeName: 'Winter', dollName: 'Doll A', limitedCount: 1, normalCount: 1,
  })
  const archived = season(2, 'unknown', [pull(1, '外套', 'unknown')], {unknownCount: 1})
  const empty = season(3, 'active', [])
  const api = setup(t, {totalCount: 3, seasons: [active, archived, empty]})
  api.query.value = '外套'
  await nextTick()
  assert.equal(api.matchingCount.value, 2)
  const [[shownActive], [shownArchived]] = api.visibleGroups.value.map(group => group.seasons)
  assert.deepEqual([shownActive.title, shownActive.dollName, shownActive.totalCount, shownActive.normalCount, shownActive.open], ['Winter', 'Doll A', 2, 1, true])
  assert.deepEqual([shownArchived.status, shownArchived.dollName, shownArchived.unknownCount, shownArchived.open], ['unknown', undefined, 1, true])
  assert.equal(api.rewardItems.value[1][0].pulls.length, 1)

  api.category.value = 'unknown'
  await nextTick()
  assert.deepEqual(api.visibleGroups.value.map(group => group.seasons.map(value => value.id)), [[], [2]])
  api.query.value = 'Doll A'
  await nextTick()
  assert.equal(api.matchingCount.value, 0)

  let focused = false
  api.searchInput.value = {focus: () => { focused = true }}
  api.clearFilters()
  await nextTick()
  assert.equal(focused, true)
  assert.deepEqual(api.visibleGroups.value.map(group => group.seasons.map(value => value.id)), [[1, 3], [2]])
  assert.equal(api.matchingCount.value, 3)
})

test('featured and paginated outfit history bring the destination into focus', async t => {
  const records = Array.from({length: 52}, (_, index) => pull(index + 1, index ? 'Token' : 'Featured', index ? 'normal' : 'limited'))
  const featured = season(1, 'expired', records.reverse(), {mainOutfitAt: 1})
  const api = setup(t, {totalCount: records.length, seasons: [featured]})
  const calls = []
  const destination = {
    dataset: {seasonId: '1', pullNumber: '1'},
    focus: () => calls.push('focus'), scrollIntoView: () => calls.push('scroll'),
  }
  api.historyRows.value = [destination]
  api.query.value = 'Token'
  await nextTick()
  await api.jumpToSavedPull(featured)
  const view = api.views[1]
  assert.deepEqual([api.query.value, view.mode, view.limit, view.highlighted], ['', 'history', 100, 1])
  assert.deepEqual(calls, ['focus', 'scroll'])

  view.limit = 50
  await api.showMore({currentTarget: {previousElementSibling: {querySelectorAll(selector) {
    assert.equal(selector, 'tbody tr')
    assert.equal(view.limit, 100)
    return {50: destination}
  }}}}, view)
  assert.deepEqual(calls, ['focus', 'scroll', 'focus', 'scroll'])
})

test('all five outfit history locales provide the same messages and interpolation parameters', () => {
  assert.deepEqual(Object.keys(outfitHistoryMessages).sort(), ['en', 'ja', 'kr', 'zh-CN', 'zh-TW'])
  const english = outfitHistoryMessages.en.outfitHistory
  const placeholders = text => [...text.matchAll(/\{\w+\}/g)].map(match => match[0]).sort()
  for (const {outfitHistory} of Object.values(outfitHistoryMessages)) {
    assert.deepEqual(Object.keys(outfitHistory), Object.keys(english))
    for (const [key, text] of Object.entries(outfitHistory)) {
      assert.ok(text.trim())
      assert.deepEqual(placeholders(text), placeholders(english[key]))
    }
  }
})
