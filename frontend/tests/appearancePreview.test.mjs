import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import test from 'node:test'
import {createPinia, defineStore} from 'pinia'
import postcss from 'postcss'
import * as Vue from 'vue'
import {effectScope, computed, ref, watch} from 'vue'
import {compileScript, parse} from '@vue/compiler-sfc'
import {renderToString} from '@vue/server-renderer'
import ts from 'typescript'
import {appearancePreviewMessages} from '../src/i18n/appearancePreview.ts'
import {reviewButtonsMessages} from '../src/i18n/reviewButtons.ts'
import * as themeModule from '../src/store/themeStore.ts'
import {timingEstimate} from '../src/utils/luck.ts'

const {accentModes, appearanceModes} = themeModule

const read = path => readFileSync(new URL(`../src/${path}`, import.meta.url), 'utf8')
const hour = 3_600_000
const end = 1_800_000_000
const cutoff = (end + 1) * 1000

function loadDeadlineHook() {
  const source = ts.transpileModule(read('utils/bannerDeadlines.ts'), {
    compilerOptions: {module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2022},
  }).outputText.replace(/^import .*\n/gm, '').replace(/^export /gm, '')
  const locale = ref('en')
  const useI18n = () => ({locale, t: key => key})
  return new Function('computed', 'ref', 'watch', 'useI18n', `${source}; return useBannerDeadlines;`)(computed, ref, watch, useI18n)
}

test('mounted deadline hook switches inclusively at each threshold and at the final second', t => {
  t.mock.timers.enable({apis: ['Date', 'setTimeout']})
  const useBannerDeadlines = loadDeadlineHook()
  const thresholds = [
    [168, 'normal', 'blue'], [72, 'blue', 'gold'], [24, 'gold', 'orange'],
    [6, 'orange', 'coral'], [1, 'coral', 'red'], [0, 'red', 'ended'],
  ]
  for (const [hours, before, after] of thresholds) {
    const boundary = cutoff - hours * hour
    t.mock.timers.setTime(boundary - 1)
    const scope = effectScope()
    const hook = scope.run(() => useBannerDeadlines(() => [end, end + 3600]))
    try {
      assert.equal(hook.tone(end), before, `before ${hours} h`)
      assert.equal(hook.endingSoon(end), hours < 24)
      assert.equal(hook.hasEnded(end), false)
      t.mock.timers.tick(1)
      assert.equal(hook.tone(end), after, `at ${hours} h`)
      assert.equal(hook.endingSoon(end), hours > 0 && hours <= 24)
      assert.equal(hook.hasEnded(end), hours === 0)
      assert.equal(hook.tone(0), 'normal')
      assert.equal(hook.endingSoon(0), false)
    } finally {
      scope.stop()
    }
  }
})

function restoreTheme(storage, document) {
  const source = ['utils/workspacePreferences.ts', 'store/themeStore.ts'].map(path => ts.transpileModule(read(path), {
    compilerOptions: {module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2022},
  }).outputText.replace(/^import .*\n/gm, '').replace(/^export /gm, '')).join('\n')
  const loadStore = new Function('defineStore', 'ref', 'localStorage', 'document', `${source}; return useThemeStore;`)
  return loadStore(defineStore, ref, storage, document)(createPinia())
}

test('legacy Slate, text size, outer frame and navigation preferences survive appearance changes', () => {
  const values = new Map(Object.entries({appearance: 'slate', textSize: 'large', themeFrom: '#123456', themeTo: '#abcdef', hideUnusedPools: 'false'}))
  const style = new Map()
  const storage = {getItem: key => values.get(key) ?? null, setItem: (key, value) => values.set(key, value), removeItem: key => values.delete(key)}
  const document = {documentElement: {dataset: {}, style: {setProperty: (key, value) => style.set(key, value)}}}
  const theme = restoreTheme(storage, document)
  assert.equal(theme.appearance, 'midnight')
  assert.equal(values.get('appearance'), 'midnight')
  assert.equal(style.get('--text-scale'), '1.15')
  assert.equal(style.get('--theme-from'), '#123456')
  assert.equal(style.get('--theme-to'), '#abcdef')
  assert.equal(theme.hideUnusedPools, false)
  theme.updateAppearance('porcelain', 'large', 'compact', 'sky')
  assert.deepEqual(document.documentElement.dataset, {appearance: 'porcelain', density: 'compact', accent: 'sky'})
  assert.equal(values.get('themeTo'), '#abcdef')
  theme.resetFrame()
  assert.equal(values.has('themeFrom'), false)
  assert.equal(style.get('--theme-from'), '')
  for (const [stored, expected] of [[null, 'midnight'], ['invalid', 'midnight'], ['elmo', 'elmo'], ['porcelain', 'porcelain']]) {
    const theme = restoreTheme({...storage, getItem: key => key === 'appearance' ? stored : null}, document)
    assert.equal(theme.appearance, expected)
    assert.equal(document.documentElement.dataset.appearance, expected)
  }
})

test('legacy history layout migrates before reads and only writes changed preferences', () => {
  const layoutKey = 'workspace.historyLayout'
  const densityKey = 'appearanceDensity'
  const document = {documentElement: {dataset: {}, style: {setProperty() {}}}}
  const layoutCases = [
    ['portraits', 'dense', 'grid'], ['portraits', 'comfortable', 'cards'], ['portraits', 'compact', 'cards'],
    ['portraits', null, 'cards'], ['portraits', 'other', 'cards'], ['table', 'dense', 'list'], ['table', null, 'list'],
    [null, 'dense', 'list'], [null, null, null], [null, 'compact', null],
    ['grid', 'dense', 'grid'], ['list', 'dense', 'list'], ['cards', 'dense', 'cards'], ['other', 'dense', 'other'],
    ['grid', 'compact', 'grid'], ['list', null, 'list'], ['cards', 'comfortable', 'cards'],
  ]
  for (const [layout, spacing, expected] of layoutCases) {
    const untouched = {'workspace.privacy': 'hideUid', 'workspace.showMoreData': 'true', portraitSize: '52', showPortraitNames: 'false'}
    const values = new Map(Object.entries(untouched))
    if (layout !== null) values.set(layoutKey, layout)
    if (spacing !== null) values.set(densityKey, spacing)
    const writes = []
    const storage = {
      getItem: key => values.get(key) ?? null,
      setItem: (key, value) => { writes.push([key, value]); values.set(key, value) },
    }
    const theme = restoreTheme(storage, document)
    assert.equal(storage.getItem(layoutKey), expected, `${layout}, ${spacing}`)
    assert.equal(storage.getItem(densityKey), spacing === 'dense' ? 'compact' : spacing)
    assert.equal(theme.density, ['dense', 'compact'].includes(spacing) ? 'compact' : 'comfortable')
    assert.equal(theme.portraitSize, 52)
    assert.equal(theme.showPortraitNames, false)
    assert.deepEqual(writes, [
      ...(layout === expected ? [] : [[layoutKey, expected]]),
      ...(spacing === 'dense' ? [[densityKey, 'compact']] : []),
    ])
    writes.length = 0
    restoreTheme(storage, document)
    assert.deepEqual(writes, [])
    for (const [key, value] of Object.entries(untouched)) assert.equal(storage.getItem(key), value)
  }
})

test('interrupted migration retries without losing the legacy layout or density', () => {
  const layoutKey = 'workspace.historyLayout'
  const densityKey = 'appearanceDensity'
  const document = {documentElement: {dataset: {}, style: {setProperty() {}}}}
  for (const [blockedKey, intermediateLayout] of [[layoutKey, 'portraits'], [densityKey, 'grid']]) {
    const values = new Map([[layoutKey, 'portraits'], [densityKey, 'dense']])
    let blocked = true
    const storage = {
      getItem: key => values.get(key) ?? null,
      setItem(key, value) {
        if (blocked && key === blockedKey) throw new Error('Storage write unavailable')
        values.set(key, value)
      },
    }
    assert.equal(restoreTheme(storage, document).density, 'compact')
    assert.equal(storage.getItem(layoutKey), intermediateLayout)
    assert.equal(storage.getItem(densityKey), 'dense')
    blocked = false
    assert.equal(restoreTheme(storage, document).density, 'compact')
    assert.equal(storage.getItem(layoutKey), 'grid')
    assert.equal(storage.getItem(densityKey), 'compact')
  }
})

test('portrait preferences persist independently with a 96 px default and 40–160 px limits', () => {
  const values = new Map()
  const storage = {getItem: key => values.get(key) ?? null, setItem: (key, value) => values.set(key, value)}
  const document = {documentElement: {dataset: {}, style: {setProperty() {}}}}
  const restore = () => restoreTheme(storage, document)
  const prefs = theme => [theme.density, theme.portraitSize, theme.showPortraitNames]
  const theme = restore()
  assert.deepEqual(prefs(theme), ['comfortable', 96, true])
  theme.updateAppearance('jade', 'large', 'compact', 'sky', 160, false)
  assert.equal(document.documentElement.dataset.density, 'compact')
  assert.deepEqual(prefs(restore()), ['compact', 160, false])
  theme.updateAppearance('porcelain', 'comfortable')
  assert.deepEqual(prefs(restore()), ['compact', 160, false])
  values.set('appearanceDensity', 'other')
  values.set('showPortraitNames', 'invalid')
  for (const [input, expected] of [['', 96], ['bad', 96], ['Infinity', 96], ['33', 40], ['47', 48], ['52', 52], ['64', 64], ['912', 160]]) {
    values.set('portraitSize', input)
    assert.deepEqual(prefs(restore()), ['comfortable', expected, true])
  }
})

function luminance(hex) {
  const [red, green, blue] = hex.match(/[a-f\d]{2}/gi).map(channel => {
    const value = Number.parseInt(channel, 16) / 255
    return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue
}

function contrast(a, b) {
  const [low, high] = [luminance(a), luminance(b)].sort((x, y) => x - y)
  return (high + 0.05) / (low + 0.05)
}

function mixHex(a, b, fraction) {
  const channels = hex => hex.slice(1).match(/../g).map(channel => Number.parseInt(channel, 16))
  const other = channels(b)
  return '#' + channels(a).map((value, index) => Math.round(value + (other[index] - value) * fraction)
    .toString(16).padStart(2, '0')).join('')
}

test('every preset and accent meets text and focus contrast on dark and light UI surfaces', t => {
  const css = postcss.parse(read('style.css') + '\n' + read('appearance.css'))
  const tokens = selector => Object.fromEntries(css.nodes
    .filter(rule => rule.type === 'rule' && rule.selector === selector)
    .flatMap(rule => rule.nodes.filter(node => node.type === 'decl').map(node => [node.prop, node.value])))
  assert.equal(tokens('.dashboard-shell').background, 'var(--ui-bg)')
  assert.equal(tokens('.page-heading h1').color, 'var(--ui-text)')
  assert.equal(tokens('.pool-navigation').background, 'var(--ui-nav)')
  assert.equal(tokens('.pool-nav-item').color, 'var(--ui-muted)')
  assert.equal(tokens('.pool-nav-item:hover').color, 'var(--ui-text)')
  assert.equal(tokens('.pool-nav-item:hover').background, 'var(--ui-surface)')
  assert.equal(tokens('.pool-nav-item.is-selected').color, 'var(--ui-text)')
  assert.equal(tokens('.pool-nav-item.is-selected').background, 'var(--ui-selected)')
  assert.equal(tokens('.history-panel').color, 'var(--ui-text)')
  assert.equal(tokens('.history-panel').background, 'var(--ui-surface)')
  assert.doesNotMatch(read('components/SelectorStats.vue'), /text-gray-100/)
  assert.match(read('components/PoolMain.vue'), /\.history-filters select[^{}]*\{[^}]*background:var\(--ui-input\); color:var\(--ui-text\)/)
  const defaults = tokens(':root,[data-appearance]')
  const activeMix = defaults['--ui-action-active'].match(/^color-mix\(in srgb, var\(--ui-selected\) (\d+)%, var\(--ui-action\)\)$/)
  assert.ok(activeMix)
  const activeFraction = 1 - Number(activeMix[1]) / 100
  assert.equal(tokens('.action-button:hover').background, 'var(--ui-selected)')
  assert.equal(tokens('.copy-bubble:is(:hover,:active):enabled').background, 'var(--ui-action-active)')
  assert.equal(tokens('.copy-bubble small').color, 'var(--ui-action)')
  assert.equal(tokens('.status-badge.status-badge-active').color, 'var(--ui-success)')
  const minima = {text: Infinity, badge: Infinity, action: Infinity, focus: Infinity, scale: Infinity}
  const foregrounds = ['muted', 'rarity-five', 'rarity-four', 'rarity-three', 'success', 'warning', 'loss',
    'deadline-blue', 'deadline-gold', 'deadline-orange', 'deadline-coral', 'deadline-red']
  const badges = ['success', 'warning', 'loss', 'timing-typical', 'timing-very-late']
  const scale = ['success', 'timing-typical', 'warning', 'timing-very-late']
  const palettes = appearanceModes.map(mode => ({...defaults, ...tokens(`[data-appearance=${mode}]`)}))
  for (const key of [...new Set([...foregrounds, ...badges, 'selected', 'focus'])]) {
    assert.equal(new Set(palettes.map(palette => palette[`--ui-${key}`])).size, appearanceModes.length, key)
  }
  for (const [index, mode] of appearanceModes.entries()) {
    const palette = palettes[index]
    const color = key => palette[`--ui-${key}`]
    const surfaces = ['bg', 'nav', 'surface', 'raised', 'input', 'selected'].map(color)
    surfaces.push(...['surface', 'raised'].map(key => mixHex(color(key), '#ffffff', 3 / 255)))
    function check(group, foreground, background, minimum = 4.5) {
      const ratio = contrast(foreground, background)
      minima[group] = Math.min(minima[group], ratio)
      assert.ok(ratio >= minimum, `${mode} ${group} ${foreground} on ${background}: ${ratio.toFixed(2)} < ${minimum}`)
    }
    for (const bg of surfaces) {
      for (const key of ['text', ...foregrounds]) check('text', color(key), bg)
      check('focus', color('control-border'), bg, 3)
      check('focus', color('focus'), bg, 3)
    }
    for (const kind of badges) check('badge', color(kind), color(`${kind}-bg`))
    const [red, green, blue] = color('success').slice(1).match(/../g).map(channel => Number.parseInt(channel, 16))
    assert.ok(green > red && green > blue, `${mode} active status should stay green`)
    for (const bg of ['surface', 'raised', 'selected']) {
      check('focus', color('success-border'), color(bg), 3)
      for (const band of scale) check('scale', color(band), color(bg), 3)
    }
    for (const band of scale) check('scale', color(band), color('bg'), 3)
    check('scale', color('text'), color('bg'), 3)
    for (const accent of accentModes) {
      const action = accent === 'preset' ? color('preset-accent') : palette[`--accent-${accent}`]
      for (const bg of surfaces) check('action', action, bg)
      const active = mixHex(color('selected'), action, activeFraction)
      check('action', action, active)
      check('action', color('text'), active)
      check('focus', color('focus'), active, 3)
    }
    for (const bg of ['primary', 'primary-hover']) check('action', '#ffffff', color(bg))
  }
  t.diagnostic(Object.entries(minima).map(([group, ratio]) => `${group} ${ratio.toFixed(2)}:1`).join(', '))
  assert.equal(tokens('[data-appearance=porcelain]')['color-scheme'], 'light')
  assert.equal(tokens(':root,[data-appearance]')['color-scheme'], 'dark')
})

test('the timing scale uses the first pull in each band for both pity limits', async () => {
  const filename = 'components/PullTiming.vue'
  const {descriptor} = parse(read(filename), {filename})
  const compiled = compileScript(descriptor, {id: 'pull-timing', inlineTemplate: true})
  const source = ts.transpileModule(compiled.content, {
    compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022},
  }).outputText
  const modules = {vue: Vue, 'vue-i18n': {useI18n: () => ({t: key => key})}, '../utils/luck': {timingEstimate}}
  const exports = {}
  new Function('require', 'exports', source)(name => modules[name], exports)
  for (const [poolType, hard] of [[3, 80], [4, 70]]) {
    const bands = Array.from({length: hard}, (_, index) => timingEstimate(poolType, index + 1).band)
    const html = await renderToString(Vue.createSSRApp(exports.default, {poolType, count: hard, expanded: true}))
    assert.match(html, /timing-badge timing-veryLate/)
    assert.match(html, /left:100%/)
    for (const [name, band] of [['typical', 'typical'], ['late', 'late'], ['very-late', 'veryLate']]) {
      const first = bands.indexOf(band) + 1
      assert.ok(first > 0)
      assert.ok(html.includes(`--timing-${name}-start:${100 * first / hard}%`))
    }
    assert.doesNotMatch(html, /linear-gradient|#[\da-f]{6}/i)
    const unknown = await renderToString(Vue.createSSRApp(exports.default, {poolType, count: hard, expanded: true, uncertain: true}))
    assert.doesNotMatch(unknown, /timing-scale/)
  }
})

function loadSettingsComponent(filename, modules) {
  const {descriptor} = parse(read(filename), {filename})
  const compiled = compileScript(descriptor, {id: filename, inlineTemplate: true})
  const {outputText} = ts.transpileModule(compiled.content, {
    compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022},
  })
  const exports = {}
  new Function('require', 'exports', outputText)(name => {
    assert.ok(Object.hasOwn(modules, name), 'Unexpected import: ' + name)
    return modules[name]
  }, exports)
  return exports
}

const translate = (key, params) => params ? key + ' ' + Object.values(params).join(' ') : key

function appearancePanel({layout = null, detailed = null, missingReward, hasArtwork = true, locale = 'ja', overrides = {}, runtime = Vue} = {}) {
  const values = new Map(Object.entries({appearance: 'porcelain', appearanceDensity: 'compact', appearanceAccent: 'rose', textSize: 'large', portraitSize: '52', showPortraitNames: hasArtwork ? 'true' : 'false'}))
  if (layout !== null) values.set('workspace.historyLayout', layout)
  if (detailed !== null) values.set('workspace.showMoreData', detailed)
  const writes = []
  const storage = {
    getItem: key => values.get(key) ?? null,
    setItem(key, value) { writes.push(key); values.set(key, value) },
    removeItem(key) { writes.push(key); values.delete(key) },
  }
  const document = {documentElement: {dataset: {}, style: {setProperty() {}}}}
  const theme = restoreTheme(storage, document)
  Object.assign(theme, overrides)
  const modules = {
    vue: runtime,
    'vue-i18n': {useI18n: () => ({t: translate, locale: ref(locale)})},
    '@element-plus/icons-vue': {CopyDocument: {render: () => Vue.h('svg')}},
    '../i18n/appearancePreview': {appearancePreviewMessages},
    '../i18n/reviewButtons': {reviewButtonsMessages},
    '../utils/luck': {timingEstimate},
    '../utils/workspacePreferences': {readPreference: storage.getItem},
    './RewardIcon.vue': {hasBundledRewardArtwork: hasArtwork, default: {props: ['itemId', 'itemType'], setup: props => () =>
      hasArtwork && props.itemId !== missingReward ? Vue.h('img', {class: 'reward-icon', 'data-reward': props.itemId}) : null}},
    '../store/themeStore': {...themeModule, useThemeStore: () => theme},
  }
  modules['./GridPortraitFields.vue'] = loadSettingsComponent('components/GridPortraitFields.vue', modules)
  modules['./PullTiming.vue'] = loadSettingsComponent('components/PullTiming.vue', modules)
  const component = loadSettingsComponent('components/ButtonColorPalette.vue', modules).default
  const render = () => renderToString(Vue.createSSRApp(component))
  return {render, component, theme, writes, values}
}

test('Settings uses the Appearance heading in all five locales', async () => {
  const locale = ref('en')
  const empty = {default: {render: () => null}}
  const {default: component} = loadSettingsComponent('components/AppSettings.vue', {
    vue: Vue,
    'vue-i18n': {useI18n: () => ({locale})},
    '../i18n/appearancePreview': {appearancePreviewMessages},
    '../store/importStore': {useImportStore: () => ({})},
    '../utils/workspacePreferences': {privacyModes: ['normal']},
    './ButtonColorPalette.vue': empty,
    './ButtonVersion.vue': empty,
    './CaptureSecurity.vue': empty,
    './DataSettings.vue': empty,
    './SelectorLanguage.vue': empty,
  })
  for (const [language, messages] of Object.entries(appearancePreviewMessages)) {
    locale.value = language
    const app = Vue.createSSRApp(component, {modelValue: true, privacy: 'normal', version: '', update: '', releases: ''})
    app.config.globalProperties.$t = key => key === 'workspace.settings' ? 'Settings' : key
    app.component('el-dialog', {props: ['title'], setup: (props, {slots}) => () => Vue.h('div', [Vue.h('h1', props.title), slots.default()])})
    const html = await renderToString(app)
    assert.equal([...html.matchAll(/>Settings</g)].length, 1)
    assert.ok(html.includes('<summary><h2>' + messages.title + '</h2></summary>'), language)
  }
})

test('history preview opens in the saved layout and renders the corresponding synthetic records', async () => {
  const list = await appearancePanel({layout: 'list', detailed: 'true'}).render()
  assert.match(list, /data-preview-layout="list" data-preview-detailed="true"/)
  assert.match(list, /<table class="preview-list">.*?<th scope="col">recordedPulls.reward<\/th>/s)
  assert.equal([...list.matchAll(/class="timing-track"/g)].length, 3)
  assert.equal([...list.matchAll(/class="preview-copy"/g)].length, 3)
  assert.equal([...list.matchAll(/<time /g)].length, 3)

  for (const layout of [null, 'invalid', 'cards']) {
    const cards = await appearancePanel({layout}).render()
    assert.match(cards, /data-preview-layout="cards" data-preview-detailed="false" data-appearance="porcelain" data-accent="rose" data-density="compact"/)
    assert.match(cards, /class="preview-tiles preview-cards"/)
    assert.match(cards, /data-cap="80"/)
    assert.match(cards, /\u52DF\u96C6\u5C65\u6B74\u306E\u30D7\u30EC\u30D3\u30E5\u30FC/)
    assert.equal([...cards.matchAll(/name="appearance-mode"/g)].length, 8)
    assert.equal([...cards.matchAll(/name="appearance-preview-layout"/g)].length, 3)
    assert.doesNotMatch(cards, /<table|class="preview-copy"|<option value="dense"/)
  }
})

test('a preview without artwork keeps fallback labels and hides portrait settings in every locale', async () => {
  for (const [locale, labels] of Object.entries(appearancePreviewMessages)) {
    const html = await appearancePanel({layout: 'grid', detailed: 'true', locale, hasArtwork: false}).render()
    assert.match(html, /data-preview-layout="grid" data-preview-detailed="true"/)
    assert.match(html, /--sample-portrait-size:96px/)
    assert.equal([...html.matchAll(/name="appearance-preview-layout"/g)].length, 3)
    assert.doesNotMatch(html, /type="range"|appearance-grid-options|data-reward=|preview-name-hidden/)
    for (const label of [labels.portraits, labels.portraitSize, labels.portraitHelp, labels.showPortraitNames]) {
      assert.ok(!html.includes(label), locale)
    }
    for (const name of labels.portraitNames) {
      assert.ok(html.includes('<span class="preview-art-fallback">' + name + '</span>'), locale)
    }
  }
})

test('Detailed Grid shows one count, adjacent visual Copy, outcome, localizable date, and metadata per portrait', async () => {
  const html = await appearancePanel({layout: 'grid', detailed: 'true'}).render()
  assert.match(html, /data-preview-layout="grid" data-preview-detailed="true"/)
  assert.match(html, /--text-scale:1\.15;--sample-portrait-size:52px/)
  assert.match(html, /<legend>\u30B0\u30EA\u30C3\u30C9\u306E\u30DD\u30FC\u30C8\u30EC\u30FC\u30C8<\/legend>/)
  assert.match(html, /type="range"[^>]*min="40"[^>]*max="160"[^>]*step="4"[^>]*aria-valuetext="52 px"/)
  const entries = [...html.matchAll(/<li class="preview-entry">(.*?)<\/li>/gs)].map(match => match[1])
  assert.equal(entries.length, 3)
  for (const [index, [id, count, outcome, name]] of [[1021, 62, 'guaranteed', '\u30DA\u30EA\u30C6\u30A3\u30A2'], [1025, 9, 'loss', '\u30C8\u30ED\u30ED'], [1027, 68, 'win', '\u74CA\u7396']].entries()) {
    const entry = entries[index]
    assert.ok(entry.includes('data-reward="' + id + '"'))
    assert.deepEqual([...entry.matchAll(/class="timing-tile-count [^"]+">(\d+)<\/span>/g)].map(match => Number(match[1])), [count])
    assert.ok(entry.includes('<strong>' + name + '</strong><span class="preview-copy" role="img"'))
    assert.ok(entry.includes('data-outcome="' + outcome + '"'))
    assert.match(entry, /<time class="preview-date"[^>]+>[^<]+ \u00B7 [^<]+<\/time>/)
    assert.ok(entry.includes('recordedPulls.itemId ' + id))
    assert.doesNotMatch(entry, /timing-track|timing-badge|<button|tabindex/)
  }

  const basic = await appearancePanel({layout: 'grid', overrides: {portraitSize: 160, showPortraitNames: false}, missingReward: 1025}).render()
  assert.match(basic, /--sample-portrait-size:160px/)
  assert.match(basic, /class="preview-name-line preview-name-hidden"/)
  assert.match(basic, /class="preview-art-fallback">\u30C8\u30ED\u30ED<\/span>/)
  assert.doesNotMatch(basic, /data-reward="1025"|class="preview-copy"|<time /)
})

function mountAppearance(t, options) {
  const runtime = {...Vue, vModelRadio: {}, vModelCheckbox: {}, vModelSelect: {}, vModelText: {}}
  const panel = appearancePanel({...options, runtime})
  const root = {children: []}
  const makeNode = (tag, text) => ({tag, text, props: {}, children: []})
  function remove(node) {
    if (!node.parent) return
    const siblings = node.parent.children
    siblings.splice(siblings.indexOf(node), 1)
    node.parent = null
  }
  const renderer = Vue.createRenderer({
    createElement: tag => makeNode(tag),
    createText: text => makeNode(null, text),
    createComment: text => makeNode(null, text),
    setText: (node, text) => { node.text = text },
    setElementText: (node, text) => { node.children.length = 0; node.text = text },
    patchProp: (node, prop, _old, value) => { node.props[prop] = value },
    insert: (node, parent, anchor) => {
      remove(node)
      parent.children.splice(anchor ? parent.children.indexOf(anchor) : parent.children.length, 0, node)
      node.parent = parent
    },
    remove,
    parentNode: node => node.parent,
    nextSibling: node => node.parent?.children[node.parent.children.indexOf(node) + 1] ?? null,
  })
  const app = renderer.createApp(panel.component)
  app.mount(root)
  t.after(() => app.unmount())
  const descendants = node => node.children.flatMap(child => [child, ...descendants(child)])
  const get = (prop, value = '') => {
    const match = descendants(root).find(node => node.props[prop] === value)
    assert.ok(match, prop + '=' + value)
    return match.props
  }
  async function update(props, value) {
    for (const handler of [props['onUpdate:modelValue']].flat()) handler(value)
    await Vue.nextTick()
  }
  async function action(name) {
    get('data-appearance-action', name).onClick()
    await Vue.nextTick()
  }
  return {...panel, get, update, action}
}

test('layout and detail previews stay local while portrait, name and density drafts apply or cancel together', async t => {
  const {get, update, action, theme, writes, values} = mountAppearance(t, {layout: 'list', detailed: 'true'})
  await update(get('data-appearance-density'), 'comfortable')
  assert.equal(get('data-preview-layout', 'list')['data-density'], 'comfortable')
  await update(get('type', 'range'), 160)
  assert.match(get('data-preview-layout', 'grid').style['--sample-portrait-size'], /^160px$/)
  await update(get('data-preview-details'), false)
  assert.equal(get('data-preview-layout', 'grid')['data-preview-detailed'], false)
  assert.deepEqual(writes, [])

  await action('cancel')
  assert.equal(get('data-preview-layout', 'list')['data-density'], 'compact')
  assert.equal(get('data-preview-layout', 'list')['data-preview-detailed'], true)
  assert.equal(get('type', 'range')['aria-valuetext'], '52 px')
  assert.deepEqual(writes, [])

  await update(get('type', 'range'), 40)
  await update(get('data-appearance-density'), 'comfortable')
  await update(get('data-preview-details'), false)
  await action('apply')
  assert.equal(theme.portraitSize, 40)
  assert.equal(theme.density, 'comfortable')
  assert.equal(values.get('workspace.historyLayout'), 'list')
  assert.equal(values.get('workspace.showMoreData'), 'true')
  assert.ok(!writes.some(key => key.startsWith('workspace.')))

  const writesAfterApply = writes.length
  await action('defaults')
  assert.equal(theme.portraitSize, 40)
  assert.equal(get('type', 'range')['aria-valuetext'], '96 px')
  assert.equal(writes.length, writesAfterApply)
  await action('cancel')
  assert.equal(get('type', 'range')['aria-valuetext'], '40 px')
})

test('applying appearance defaults without art preserves stored portrait and history preferences', async t => {
  const {action, get, update, theme, writes, values} = mountAppearance(t, {layout: 'grid', detailed: 'true', hasArtwork: false})
  for (const layout of ['list', 'cards', 'grid']) {
    await update(get('value', layout), layout)
    assert.equal(get('data-preview-layout', layout)['data-preview-detailed'], true)
  }
  await action('defaults')
  await action('apply')
  assert.equal(theme.density, 'comfortable')
  assert.deepEqual([theme.portraitSize, theme.showPortraitNames], [52, false])
  assert.equal(values.get('portraitSize'), '52')
  assert.equal(values.get('showPortraitNames'), 'false')
  assert.equal(values.get('workspace.historyLayout'), 'grid')
  assert.equal(values.get('workspace.showMoreData'), 'true')
  assert.ok(!writes.some(key => key === 'portraitSize' || key === 'showPortraitNames' || key.startsWith('workspace.')))
})

test('review buttons use a draft until Apply and restore persisted values on Cancel', async t => {
  const {action, get, update, theme, writes, values} = mountAppearance(t, {hasArtwork: false})
  assert.equal(theme.reviewButtons, 'unresolved')
  await update(get('data-appearance-review-buttons'), 'hidden')
  assert.equal(theme.reviewButtons, 'unresolved')
  assert.deepEqual(writes, [])
  await action('cancel')
  await action('apply')
  assert.equal(values.get('reviewButtons'), 'unresolved')

  for (const mode of ['always', 'hidden']) {
    await update(get('data-appearance-review-buttons'), mode)
    await action('apply')
    assert.equal(theme.reviewButtons, mode)
    assert.equal(values.get('reviewButtons'), mode)
  }

  const writesAfterApply = writes.length
  await action('defaults')
  assert.equal(theme.reviewButtons, 'hidden')
  assert.equal(writes.length, writesAfterApply)
  await action('cancel')
  await action('apply')
  assert.equal(theme.reviewButtons, 'hidden')
  await action('defaults')
  await action('apply')
  assert.equal(values.get('reviewButtons'), 'unresolved')
})

test('saved review button modes reload and invalid values use the default', () => {
  const document = {documentElement: {dataset: {}, style: {setProperty() {}}}}
  for (const [saved, expected] of [[null, 'unresolved'], ['invalid', 'unresolved'],
    ['always', 'always'], ['hidden', 'hidden'], ['unresolved', 'unresolved']]) {
    const writes = new Map()
    const storage = {
      getItem: key => key === 'reviewButtons' ? saved : null,
      setItem: (key, value) => writes.set(key, value),
    }
    const theme = restoreTheme(storage, document)
    assert.equal(theme.reviewButtons, expected)
    theme.updateAppearance('jade', 'large')
    assert.equal(theme.reviewButtons, expected)
    assert.equal(writes.has('reviewButtons'), false)
  }
})

test('the appearance editor renders localized review button choices', async () => {
  for (const locale of Object.keys(appearancePreviewMessages)) {
    const html = await appearancePanel({locale}).render()
    const messages = reviewButtonsMessages[locale]
    assert.ok(html.includes(`<span>${messages.label}</span>`), locale)
    for (const mode of themeModule.reviewButtonModes) {
      assert.match(html, new RegExp(`<option value="${mode}"[^>]*>${messages[mode]}</option>`), locale)
    }
  }
})

test('the dedicated appearance messages cover every supported locale and choice', () => {
  assert.deepEqual(Object.keys(appearancePreviewMessages), ['en', 'zh-CN', 'zh-TW', 'ja', 'kr'])
  for (const messages of Object.values(appearancePreviewMessages)) {
    assert.deepEqual(Object.keys(messages), Object.keys(appearancePreviewMessages.en))
    assert.equal(messages.presets.length, appearanceModes.length)
    assert.equal(messages.accents.length, accentModes.length)
    assert.ok(Object.values(messages).flat().every(value => value.trim()))
  }
})

test('direct grid changes update only the chosen preference and carry over to Appearance', () => {
  const values = new Map([['portraitSize','52'], ['workspace.historyLayout','grid'], ['textSize','large'], ['appearanceDensity','compact']])
  const writes = []
  const storage = {getItem: key => values.get(key) ?? null, setItem(key, value) { writes.push(key); values.set(key, value) }}
  const document = {documentElement: {dataset: {}, style: {setProperty() {}}}}
  const theme = restoreTheme(storage, document)
  theme.setPortraitSize(109)
  assert.equal(theme.portraitSize, 108)
  theme.setPortraitNames(false)
  assert.deepEqual(writes, ['portraitSize', 'showPortraitNames'])
  const restored = restoreTheme(storage, document)
  assert.deepEqual([restored.portraitSize, restored.showPortraitNames, restored.density, restored.textSize], [108, false, 'compact', 'large'])
  assert.equal(values.get('workspace.historyLayout'), 'grid')
  restored.setPortraitSize(200)
  assert.equal(restored.portraitSize, 160)
})
