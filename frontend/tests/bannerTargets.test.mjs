import test from 'node:test'
import {readFileSync} from 'node:fs'
import {compileScript, parse} from '@vue/compiler-sfc'
import {renderToString} from '@vue/server-renderer'
import * as Vue from 'vue'
import ts from 'typescript'
import * as targetUtils from '../src/utils/bannerTargets.ts'
import assert from 'node:assert/strict'
import {
  bannerStatusAt, countPulledTargets, createRequestGuard, nextBannerExpiry, supportsBannerTargets,
} from '../src/utils/bannerTargets.ts'
import {bannerTargetsMessages} from '../src/i18n/bannerTargets.ts'
import {filteredHistoryMessages} from '../src/i18n/filteredHistory.ts'
import {importSuccessMessages} from '../src/i18n/importSuccess.ts'

test('active targets include the complete last second and Standard has no closing time', () => {
  const timed = {status:'active', endTime:100}
  const standard = {status:'active', endTime:0}
  const unknown = {status:'unknown', endTime:0}
  const all = [timed, standard, unknown]
  assert.equal(bannerStatusAt(timed, 100.999), 'active')
  assert.equal(nextBannerExpiry(all, 100.999), 101)
  assert.deepEqual(all.map(banner => bannerStatusAt(banner, 101)), ['expired', 'active', 'unknown'])
  assert.equal(nextBannerExpiry(all, 101), null)
})

test('target progress counts distinct pulled types and preserves game order', () => {
  const options = Object.freeze([{id: 9, copies: 4}, {id: 2, copies: 0}, {id: 6, copies: 1}, {id: 9, copies: 4}])
  assert.equal(countPulledTargets(options), 2)
  assert.deepEqual(options.map(option => option.id), [9, 2, 6, 9])
  assert.equal(countPulledTargets([]), 0)
  assert.equal(countPulledTargets([{id: 2, copies: 0}]), 0)
})

test('target requests ignore stale responses and run only for supported pools', () => {
  const start = createRequestGuard(), old = start(), current = start()
  assert.equal(old(), false)
  assert.equal(current(), true)
  assert.deepEqual([1,2,3,4,5,6,7,8,9,10,-6,-7].filter(supportsBannerTargets), [1,6,7,-6,-7])
})

test('the compact read-only roster reports obtained copies and banner availability', async () => {
  const banners = [
    {bannerId: 1, name: 'Synthetic active banner', status: 'active', endTime: 0,
      options: [{id: 5, name: 'Synthetic owned target', copies: 2}, {id: 6, name: 'Synthetic missing target', copies: 0}]},
    {bannerId: 2, name: 'Synthetic expired banner', status: 'expired', endTime: 0,
      options: [{id: 5, name: 'Synthetic owned target', copies: 1}]},
    {bannerId: 3, name: 'Synthetic unknown banner', status: 'unknown', endTime: 0, options: []},
  ]
  const filename = 'BannerTargets.vue'
  const source = readFileSync(new URL('../src/components/BannerTargets.vue', import.meta.url), 'utf8')
  const {descriptor} = parse(source, {filename})
  const compiled = compileScript(descriptor, {id: 'banner-targets-test', inlineTemplate: true})
  const {outputText} = ts.transpileModule(compiled.content, {
    compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022},
  })
  const messages = bannerTargetsMessages.en.bannerTargets
  const modules = {
    vue: Vue,
    'vue-i18n': {useI18n: () => ({
      t: (key, values) => messages[key.split('.')[1]].replace(/\{(\w+)\}/g, (_, name) => values[name]),
      locale: Vue.ref('en'),
    })},
    '../i18n/bannerTargets': {bannerTargetsMessages},
    '../utils/bannerTargets': targetUtils,
    './RewardIcon.vue': {default: () => null},
  }
  const exports = {}
  new Function('require', 'exports', outputText)(key => modules[key], exports)
  const html = await renderToString(Vue.createSSRApp(exports.default, {banners, poolType: 7, loadState: 'ready'}))
  assert.match(html, /<details class="roster"><summary>/)
  assert.ok(html.includes(messages.pulledTargets.replace('{pulled}', '1').replace('{count}', '2')))
  assert.match(html, /Synthetic owned target.*?\u2713 \u00D72.*?Synthetic missing target/s)
  assert.ok(html.includes(messages.copies.replace('{count}', '2')))
  assert.ok(html.includes(messages.closed))
  assert.ok(html.includes(messages.unknown))
  assert.ok(html.includes(messages.noOptions))
  assert.doesNotMatch(html, /Current target|<(?:select|input|form|button)\b/)
})

test('target, receipt and history messages preserve every label and placeholder in all five languages', () => {
  function entries(object) {
    return Object.fromEntries(Object.entries(object).flatMap(([k,v]) => typeof v === 'string'
      ? [[k, [...v.matchAll(/\{(\w+)\}/g)].map(m => m[1]).sort()]]
      : Object.entries(entries(v)).map(([name,vars]) => [k+'.'+name,vars])))
  }
  for (const pack of [bannerTargetsMessages, filteredHistoryMessages, importSuccessMessages]) {
    for (const locale of ['ja','kr','zh-CN','zh-TW']) assert.deepEqual(entries(pack[locale]), entries(pack.en), locale)
  }
})
