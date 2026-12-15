import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import test from 'node:test'
import {compileScript, parse} from '@vue/compiler-sfc'
import {renderToString} from '@vue/server-renderer'
import ts from 'typescript'
import * as Vue from 'vue'
import * as VueI18n from 'vue-i18n'
import {poolSummaryMessages} from '../src/i18n/poolSummaries.ts'
import * as poolSummaries from '../src/utils/poolSummaries.ts'

function loadComponent(name) {
  const filename = `${name}.vue`
  const source = readFileSync(new URL(`../src/components/${filename}`, import.meta.url), 'utf8')
  const {descriptor, errors} = parse(source, {filename})
  assert.deepEqual(errors, [])
  const compiled = compileScript(descriptor, {id: name, inlineTemplate: true})
  const {outputText} = ts.transpileModule(compiled.content, {
    compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022},
  })
  const modules = {
    vue: Vue,
    'vue-i18n': VueI18n,
    '../i18n/poolSummaries': {poolSummaryMessages},
    '../utils/poolSummaries': poolSummaries,
    './RewardIcon.vue': {default: {
      props: ['itemId', 'itemType'],
      setup: ({itemId, itemType}) => () => Vue.h('i', {'data-item-id': itemId, 'data-item-type': itemType}),
    }},
  }
  const exports = {}
  new Function('require', 'exports', outputText)(key => modules[key], exports)
  return exports.default
}

const StarterSummary = loadComponent('StarterSummary')
const StandardStats = loadComponent('StandardStats')

function render(component, props, locale = 'en') {
  const app = Vue.createSSRApp(component, props)
  app.use(VueI18n.createI18n({legacy: false, locale}))
  return renderToString(app)
}

const first = {Name: 'Synthetic first doll', Count: 17, SequenceEstimated: false}
const early = {totalCount: 31, rank5Count: 2, rank4Count: 5, recordList: [{Name: 'Synthetic later doll', Count: 6}, first]}

test('beginner uses the oldest 5★ position, preserves remaining pulls, and displays recorded rarity counts', async () => {
  const html = await render(StarterSummary, {info: early, poolType: 5, detailed: false})
  assert.match(html, /Beginner Procurement/)
  assert.match(html, /19 pulls left/)
  assert.match(html, /<progress[^>]*aria-label="Recorded pulls"[^>]*value="31"[^>]*max="50"/)
  assert.match(html, /First 5★ at pull 17.*Synthetic first doll/)
  assert.match(html, /<dt>4★<\/dt><dd[^>]*>5<\/dd>/)
  assert.match(html, /No second guarantee\. No target selection\./)
  assert.doesNotMatch(html, /Completed|Synthetic later doll|40 tickets/)
})

test('exclusive completes at 50 pulls and gives a conditional ticket example', async () => {
  const info = {totalCount: 50, rank5Count: 1, rank4Count: 7, recordList: [{...first, Count: 50}]}
  const html = await render(StarterSummary, {info, poolType: -5, detailed: true})
  assert.match(html, /Exclusive Procurement/)
  assert.match(html, /Completed/)
  assert.match(html, /First 5★ at pull 50/)
  assert.match(html, /Each 5★ drop follows the selection at the time of that pull\. You can change your selection\./)
  assert.match(html, /Five discounted ten-pulls would cost 40 tickets/)
})

test('incomplete starter history avoids exact progress and first positions', async () => {
  const html = await render(StarterSummary, {info: {...early, starterUncertain: true}, poolType: -5, detailed: true})
  assert.match(html, /Pull history may be incomplete/)
  assert.match(html, /first pull position unavailable/)
  assert.match(html, /<dt>Recorded pulls<\/dt><dd>31/)
  assert.doesNotMatch(html, /pulls left|<progress|First 5★ at pull|Completed/)
  const estimated = {...early, recordList: [early.recordList[0], {...first, SequenceEstimated: true}]}
  assert.equal(poolSummaries.starterProgress(estimated).firstAt, null)
  assert.equal(poolSummaries.starterProgress({...early, recordList: [first]}).firstAt, null)
  assert.equal(poolSummaries.starterProgress({...early, totalCount: 51}).remaining, null)
  assert.equal(poolSummaries.starterProgress({totalCount: 0}).remaining, 50)
})

test('a capped starter history without a 5★ is uncertain for either category', async () => {
  for (const poolType of [5, -5]) {
    const info = {totalCount: 50, rank5Count: 0, rank4Count: 5, recordList: []}
    const html = await render(StarterSummary, {info, poolType, detailed: false})
    assert.match(html, /Pull history may be incomplete/)
    assert.match(html, /No 5★ recorded/)
    assert.doesNotMatch(html, /pulls? left|<progress|Completed|guarantee|<dd>50.*\/ 50/)
    const partial = await render(StarterSummary, {info: {...info, totalCount: 49, starterUncertain: true}, poolType, detailed: false})
    assert.doesNotMatch(partial, /pulls? left|<progress|Completed|guarantee/)
  }
  const info = {...early, totalCount: 49}
  const html = await render(StarterSummary, {info, poolType: 5, detailed: false})
  assert.match(html, />1 pull left</)
})

const options = [{id: 101, name: 'Synthetic shared name', kind: 'doll'}, {id: 202, name: 'Synthetic shared name', kind: 'weapon'}]
const result = (recordId, targetId, outcome, itemId = 900) => ({recordId, targetId, outcome, itemId, name: 'Synthetic pulled reward'})
const miss = result('9007199254740992', 101, 'loss', 202)
const banners = [
  {options, results: [miss, result('9007199254740993', 101, 'guaranteed'), result('3', 202, 'win')]},
  {options, results: [miss, result('4', 303, 'unknown'), result('5', 0, 'unselected'), result('6', 101, 'beforeSelector')]},
]

test('Standard aggregates once per pull by selected ID, including losses that produced another target', () => {
  const summary = poolSummaries.standardTargets(banners)
  assert.equal(summary.resultCount, 6)
  assert.deepEqual(summary.totals, {wins: 1, misses: 1, guaranteed: 1, unknown: 1, unselected: 1, beforeSelector: 1})
  assert.deepEqual(summary.targets.map(({id, wins, misses, guaranteed, unknown}) => [id, wins, misses, guaranteed, unknown]), [
    [101, 0, 1, 1, 0], [202, 1, 0, 0, 0], [303, 0, 0, 0, 1],
  ])
})

test('Standard rate comes from PoolInfo and detailed mode adds categories, a disclosure, and ID-based portraits', async () => {
  const info = {targetWins: 3, targetAttempts: 4, rank5Count: 6, unknownOutcomes: 1, beforeSelectorCount: 1}
  const compact = await render(StandardStats, {info, detailed: false, banners})
  assert.match(compact, /75%.*3 wins \/ 4 attempts/)
  assert.doesNotMatch(compact, /<details|Guaranteed/)
  const detailed = await render(StandardStats, {info, detailed: true, banners})
  assert.match(detailed, /<details[^>]*><summary[^>]*>By selected target<\/summary>/)
  for (const label of ['Wins', 'Misses', 'Guaranteed', 'Unknown', 'Unselected', 'Pre-selector']) {
    assert.match(detailed, new RegExp(`<dt[^>]*>${label}</dt><dd[^>]*>[1-3]</dd>`))
  }
  assert.match(detailed, /data-item-id="101" data-item-type="10"/)
  assert.match(detailed, /data-item-id="202" data-item-type="20"/)
  assert.match(detailed, /portrait-fallback.*Target #303/)
  assert.doesNotMatch(detailed, /Synthetic pulled reward|data-item-id="900"/)
})

test('Standard distinguishes zero attempts, an observed 0% rate, and unavailable data', async () => {
  const none = await render(StandardStats, {info: {targetWins: 0, targetAttempts: 0, rank5Count: 1}, detailed: true, banners: []})
  assert.match(none, /0 wins \/ 0 attempts.*No classified 50\/50 attempts/)
  assert.match(none, /Target results unavailable/)
  assert.doesNotMatch(none, /0%/)
  const zero = await render(StandardStats, {info: {targetWins: 0, targetAttempts: 1}, detailed: false, banners: []})
  assert.match(zero, /0%.*0 wins \/ 1 attempt</)
  const one = await render(StandardStats, {info: {targetWins: 1, targetAttempts: 1}, detailed: false, banners: []})
  assert.match(one, /100%.*1 win \/ 1 attempt</)
  const absent = await render(StandardStats, {info: {}, detailed: false, banners: []})
  assert.match(absent, /Unavailable/)
  assert.doesNotMatch(absent, /NaN|0%|attempts/)
  const summary = poolSummaries.standardTargets([])
  const details = poolSummaries.standardDetails({rank5Count: 2, recordList: [{Outcome: 'unselected'}, {Outcome: 'guaranteed'}]}, summary)
  assert.equal(details.guaranteed, 1)
  assert.equal(details.unselected, 1)
})

test('all five locale packs preserve labels and interpolation fields', async () => {
  const names = {
    en: ['Beginner Procurement', 'Exclusive Procurement'],
    ja: ['スタートダッシュ訪問', '限定訪問'],
    kr: ['시작 발주', '독점 발주'],
    'zh-CN': ['初始采购', '独家采购'],
    'zh-TW': ['初始採購', '獨家採購'],
  }
  const fields = messages => Object.entries(messages).flatMap(([section, values]) =>
    Object.entries(values).map(([key, text]) => [section, key, [...text.matchAll(/\{(\w+)\}/g)].map(match => match[1]).sort()]))
  for (const locale of ['en', 'ja', 'kr', 'zh-CN', 'zh-TW']) {
    const messages = poolSummaryMessages[locale]
    assert.deepEqual(fields(messages), fields(poolSummaryMessages.en))
    const starter = await render(StarterSummary, {info: early, poolType: 5, detailed: true}, locale)
    assert.ok(starter.includes(`aria-label="${names[locale][0]}"`))
    assert.ok(starter.includes(messages.starter.costExample))
    const exclusive = await render(StarterSummary, {info: early, poolType: -5, detailed: true}, locale)
    assert.ok(exclusive.includes(`aria-label="${names[locale][1]}"`))
    for (const html of [starter, exclusive]) assert.doesNotMatch(html, /<h2>/)
    const standard = await render(StandardStats, {info: {targetWins: 1, targetAttempts: 2}, detailed: false, banners: []}, locale)
    assert.ok(standard.includes(messages.standard.rate))
  }
})
