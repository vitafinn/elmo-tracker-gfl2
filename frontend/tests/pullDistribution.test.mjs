import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {compileScript, parse} from '@vue/compiler-sfc'
import {renderToString} from '@vue/server-renderer'
import * as Vue from 'vue'
import * as VueI18n from 'vue-i18n'
import ts from 'typescript'
import * as distributionUtils from '../src/utils/pullDistribution.ts'
import {pullDistributionMessages} from '../src/i18n/pullDistribution.ts'

const {buildPullDistribution} = distributionUtils
const record = (PoolType, Count, other = {}) => ({PoolType, Count, SequenceEstimated: false, ...other})
const frequencies = distribution => distribution.buckets.map(bucket => bucket.frequency)

const filename = 'PullDistribution.vue'
const source = readFileSync(new URL(`../src/components/${filename}`, import.meta.url), 'utf8')
const {descriptor, errors} = parse(source, {filename})
assert.deepEqual(errors, [])
const compiled = compileScript(descriptor, {id: 'pull-distribution-test', inlineTemplate: true})
const {outputText} = ts.transpileModule(compiled.content, {
  compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022},
})
const modules = {vue: Vue, 'vue-i18n': VueI18n, '../utils/pullDistribution': distributionUtils}
const exports = {}
new Function('require', 'exports', outputText)(key => modules[key], exports)

function render(props, locale = 'en') {
  const i18n = VueI18n.createI18n({legacy: false, locale, fallbackLocale: 'en', messages: pullDistributionMessages})
  return renderToString(Vue.createSSRApp(exports.default, props).use(i18n))
}

test('each supported category includes both edges of every 10-pull bucket through its cap', () => {
  for (const [poolType, cap] of [[1, 80], [3, 80], [6, 80], [-6, 80], [4, 70], [7, 70], [-7, 70]]) {
    const records = []
    for (let end = 10; end <= cap; end += 10) {
      records.push(record(poolType, end - 9), record(poolType, end))
    }
    records.push(record(poolType, cap + 1))
    const result = buildPullDistribution(poolType, records)
    assert.deepEqual(result, {
      buckets: Array.from({length: cap / 10}, (_, index) => ({from: index * 10 + 1, to: (index + 1) * 10, frequency: 2})),
      included: cap / 5,
      omitted: 1,
      peak: 2,
    }, String(poolType))
  }
})

test('a Standard weapon at 80 uses its own Count and leaves other buckets empty', () => {
  const records = Object.freeze([
    Object.freeze(record(1, 80, {ItemType: 20, AcquisitionCount: 154, IsMissing: true})),
    Object.freeze(record(3, 8, {AcquisitionCount: 79})),
    Object.freeze(record(4, 5, {SequenceEstimated: true})),
  ])
  const result = buildPullDistribution(1, records)
  assert.deepEqual(frequencies(result), [0, 0, 0, 0, 0, 0, 0, 1])
  assert.equal(result.included, 1)
  assert.equal(result.omitted, 0)
  assert.equal(result.peak, 1)
})

test('estimated and impossible counts are omitted without clamping or substituting acquisition totals', () => {
  const invalid = [0, -1, 70.5, 71, Infinity, NaN, undefined, '40']
  const records = [record(-7, 70, {SequenceEstimated: true}), ...invalid.map(count => record(-7, count, {AcquisitionCount: 40}))]
  const result = buildPullDistribution(-7, records)
  assert.equal(result.included, 0)
  assert.equal(result.omitted, records.length)
  assert.equal(result.peak, 0)
  assert.deepEqual(frequencies(result), [0, 0, 0, 0, 0, 0, 0])
})

test('a long full history retains its first and last samples and reports the highest bucket', () => {
  const records = Array.from({length: 100_000}, () => record(3, 23))
  records[0] = record(3, 1)
  records[records.length - 1] = record(3, 80)
  const result = buildPullDistribution(3, records)
  assert.deepEqual(frequencies(result), [1, 0, 99_998, 0, 0, 0, 0, 1])
  assert.equal(result.peak, 99_998)
  assert.equal(result.included, records.length)
})

test('unsupported categories and categories without records produce no disclosure', async () => {
  const cases = [
    ...[2, 5, 8, 9, 10, 11, undefined].map(poolType => ({poolType, records: [record(poolType, 8)]})),
    {poolType: 3},
    {poolType: 3, records: null},
    {poolType: 3, records: []},
    {poolType: 3, records: [record(1, 17)]},
  ]
  for (const props of cases) {
    assert.equal(buildPullDistribution(props.poolType, props.records), null)
    assert.match(await render(props), /^<!--[^<>]*-->$/)
  }
})

test('collapsed native disclosure exposes the sample count and keeps bucket headers and values readable', async () => {
  const html = await render({poolType: 4, records: [record(4, 10), record(4, 11), record(4, 20), record(4, 0)]})
  const [summary] = html.match(/<summary>.*?<\/summary>/s)
  assert.match(html, /^<details class="pull-distribution"><summary>/)
  assert.doesNotMatch(html, /\b(?:aria-expanded|tabindex|title)=|<button\b/)
  assert.match(summary, /5★ pull distribution.*3 included.*class="mini-histogram" aria-hidden="true"/s)
  assert.deepEqual([...summary.matchAll(/height:(\d+)%/g)].map(match => Number(match[1])), [50, 100, 0, 0, 0, 0, 0])
  assert.match(html, /All saved history in this category\. History filters don’t apply\./)
  assert.match(html, /<table aria-label="5★ pull distribution">/)
  assert.match(html, /<th scope="col">Pulls to 5★<\/th><th scope="col">5★ results<\/th>/)
  const rows = [...html.matchAll(/<th scope="row">([^<]+)<\/th><td>.*?aria-hidden="true".*?width:(\d+)%.*?<span>(\d+)<\/span>/gs)]
  assert.deepEqual(rows.map(match => match.slice(1)), [
    ['1–10', '50', '1'], ['11–20', '100', '2'], ['21–30', '0', '0'], ['31–40', '0', '0'],
    ['41–50', '0', '0'], ['51–60', '0', '0'], ['61–70', '0', '0'],
  ])
  assert.match(html, /1 omitted \(estimated or invalid pull counts\)\./)
})

test('all uncertain data stays discoverable with a readable empty state and an omission count', async () => {
  const html = await render({poolType: 1, records: [record(1, 14, {SequenceEstimated: true}), record(1, 81)]})
  assert.match(html, /<summary>.*0 included.*<\/summary>/s)
  assert.match(html, /No reliable pull counts yet\./)
  assert.match(html, /2 omitted \(estimated or invalid pull counts\)\./)
  assert.doesNotMatch(html, /<table\b|mini-histogram/)
})

test('all five locales provide labels and format samples, ranges, frequencies and omitted counts', async () => {
  const records = Array.from({length: 2_469}, (_, index) => record(1, index < 1_234 ? 80 : 0))
  const locales = ['en', 'ja', 'kr', 'zh-CN', 'zh-TW']
  assert.deepEqual(Object.keys(pullDistributionMessages), locales)
  for (const locale of locales) {
    const labels = pullDistributionMessages[locale].pullDistribution
    assert.deepEqual(Object.keys(labels), Object.keys(pullDistributionMessages.en.pullDistribution), locale)
    const number = new Intl.NumberFormat(locale === 'kr' ? 'ko' : locale)
    const html = await render({poolType: 1, records}, locale)
    assert.ok(html.includes(labels.title), locale)
    assert.ok(html.includes(labels.scope), locale)
    assert.ok(html.includes(labels.sample.replace('{count}', number.format(1_234))), locale)
    assert.ok(html.includes(labels.omitted.replace('{count}', number.format(1_235))), locale)
    assert.ok(html.includes(`<th scope="row">${labels.range.replace('{from}', number.format(71)).replace('{to}', number.format(80))}</th>`), locale)
    assert.ok(html.includes(`<span>${number.format(1_234)}</span>`), locale)
  }
})
