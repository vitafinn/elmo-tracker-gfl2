import {readFileSync} from 'node:fs'
import test from 'node:test'
import assert from 'node:assert/strict'
import {compileScript, compileStyle, parse} from '@vue/compiler-sfc'
import {renderToString} from '@vue/server-renderer'
import * as Vue from 'vue'
import ts from 'typescript'
import {filteredHistoryMessages} from '../src/i18n/filteredHistory.ts'
import {bannerTargetsMessages} from '../src/i18n/bannerTargets.ts'
import {pullReviewMessages} from '../src/i18n/pullReview.ts'
import {bannerPeriodsMessages} from '../src/i18n/bannerPeriods.ts'
import {historyLayoutMessages} from '../src/i18n/historyLayout.ts'
import en from '../src/i18n/en.ts'
import * as poolSummaries from '../src/utils/poolSummaries.ts'
import {poolSummaryMessages} from '../src/i18n/poolSummaries.ts'
import * as luck from '../src/utils/luck.ts'
import * as reviewUtils from '../src/utils/pullReview.ts'
import * as targetUtils from '../src/utils/bannerTargets.ts'
import {createRewardIconLookup} from '../src/utils/rewardIcons.ts'

function load(source, modules, assetGlob) {
  const code = ts.transpileModule(source, {
    compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022},
  }).outputText
  const exports = {}
  new Function('require', 'exports', 'assetGlob', code)(key => modules[key] ?? {default: () => null}, exports, assetGlob)
  return exports
}
const itemHistory = load(readFileSync(new URL('../src/utils/itemHistory.ts', import.meta.url), 'utf8'), {})
const fakeAssets = {
  '../assets/rewards/doll/1000.webp': './assets/doll.webp',
  '../assets/rewards/weapon/1001.webp': './assets/weapon.webp',
  '../assets/rewards/doll/1002.webp': './assets/conflict-doll.webp',
  '../assets/rewards/weapon/1002.webp': './assets/conflict-weapon.webp',
  '../assets/rewards/doll/1003.webp': './assets/mismatched.webp',
  '../assets/rewards/doll/312.webp': './assets/roster.webp',
  '../assets/rewards/weapon/1008.webp': './assets/paged-only.webp',
}

function compileModule(name, modules, assetGlob) {
  const filename = `${name}.vue`
  const source = readFileSync(new URL(`../src/components/${filename}`, import.meta.url), 'utf8')
  const {descriptor, errors} = parse(source, {filename})
  assert.deepEqual(errors, [])
  const compiled = compileScript(descriptor, {id: name, inlineTemplate: true})
  return load(compiled.content.replace('import.meta.glob', 'assetGlob'), modules, assetGlob)
}

function compile(name, modules) {
  return compileModule(name, modules).default
}

function rewardIconModule(vue = Vue, assets = fakeAssets) {
  return compileModule('RewardIcon', {vue, '../utils/rewardIcons': {createRewardIconLookup}}, (pattern, options) => {
    assert.equal(pattern, '../assets/rewards/{doll,weapon}/*.webp')
    assert.deepEqual(options, {eager: true, query: '?url&no-inline', import: 'default'})
    return assets
  })
}

function rewardIcon(vue, assets) {
  return rewardIconModule(vue, assets).default
}

function overviewFixture(detailed, known, poolType = 1, reviewed = false, options = {}) {
  const {ref} = Vue
  const fixture = ['Tololo', 'Qiongjiu', 'Samosek', 'Qiongjiu', 'Qiongjiu', 'Mosin-Nagant', 'Mosin-Nagant', 'Peritya', 'Sabrina']
  const bannerName = poolType === 1 ? 'Standard Procurement' : poolType === 7 ? 'Custom Procurement - Weapons' : 'Reunion Procurement - Weapons'
  const records = fixture.map((name, index) => ({
    id: String(index + 1), poolType, bannerId: 1001, bannerName,
    itemId: 1000 + index, name, rank: options.ranks?.[index] ?? 5, timestamp: 1757244000 - index * 2180000,
    outcome: index >= 5 ? 'beforeSelector' : known && !index ? 'loss' : 'unknown', ...options.pullFields?.[index],
  }))
  if (reviewed) {
    Object.assign(records[0], {targetId: 312, targetName: 'Synthetic selected target'})
    Object.assign(records[1], {targetId: 0})
    Object.assign(records[2], {targetId: 313, targetName: ''})
    Object.assign(records[3], {targetId: -1})
    Object.assign(records[5], {targetId: 312, targetName: 'Ineligible target'})
  }
  const recordList = records.slice(0, poolType === 1 ? records.length : 8).map((row, index) => ({ID: row.id, PoolType: poolType, BannerID: 1001, Name: row.name,
    ItemID: row.itemId, Timestamp: row.timestamp, Count: 62, ...options.recordFields?.[index]}))
  const result = ref({records, banners: [], total: records.length, page: 1, pageSize: 50})
  const poolInfo = {totalCount: 558, storedCount: 0, pity: {cap: 80}, rank5Count: 9, rank5Avg: 62,
    rank4Count: 70, rank3Count: 479, rank5Rate: 9/558, rank4Rate: 70/558, rank3Rate: 479/558,
    rank5Spent: 62, targetWins: reviewed && poolType === 1 ? 2 : 0,
    targetAttempts: reviewed && poolType === 1 ? 3 : 0, recordList, latestPull: records[0].timestamp,
    bannerPeriods: poolType === 1 ? [] : [{id: 1001, name: bannerName, status: 'active', endTime: 0, totalCount: 558, rank5Count: 9, rank5Avg: 62, rank5Spent: 62}]}
  Object.assign(poolInfo, options.info)
  const t = (key, params = {}) => {
    if (key === `gacha.type.${poolType}`) return bannerName
    const [group, label] = key.split('.')
    const message = ['standard','starter'].includes(group) ? poolSummaryMessages.en[group][label]
      : group === 'bannerTargets' ? bannerTargetsMessages.en.bannerTargets[label]
      : group === 'bannerPeriods' ? bannerPeriodsMessages[options.locale ?? 'en'].bannerPeriods[label]
      : group === 'pullReview' ? pullReviewMessages[options.locale ?? 'en'].pullReview[label]
      : group === 'historyLayout' ? historyLayoutMessages[options.locale ?? 'en'].historyLayout[label]
      : ['guide', 'luck', 'pullControl', 'uncertainty'].includes(group) ? en[group][label] : undefined
    return message ? message.replace(/\{(\w+)\}/g, (_, name) => params[name]) : key
  }
  const modules = {
    vue: options.vue ?? Vue,
    '../utils/luck': luck,
    '../utils/poolSummaries': poolSummaries,
    '../i18n/poolSummaries': {poolSummaryMessages},
    '../utils/pullReview': reviewUtils,
    '../utils/bannerTargets': targetUtils,
    '../../wailsjs/go/handler/App': {
      GetBannerTargets: () => {
        const results = records.map(row => ({recordId: row.id, itemId: row.itemId,
          eligible: row.outcome !== 'beforeSelector', outcome: row.outcome}))
        const response = Promise.resolve(reviewed ? [{bannerId: 1001, name: bannerName, status: 'active',
          endTime: 0, options: options.roster ?? [{id: 312, name: 'Synthetic roster target', copies: 2, kind: 'doll'}], results}] : [])
        if (!options.vue) Vue.onServerPrefetch(() => response)
        return response
      },
    },
    '../../wailsjs/runtime/runtime': {ClipboardSetText: options.copy},
    'vue-i18n': {useI18n: () => ({t, locale: ref(options.locale ?? 'en')})},
    '../store/themeStore': {defaultPortraitSize: 96, useThemeStore: () => {
      options.migrateTheme?.()
      return options.themeStore ?? {density: 'comfortable', portraitSize: 96, showPortraitNames: true, ...options.theme}
    }},
    '../i18n/historyLayout': {historyLayoutMessages},
    '../i18n/bannerPeriods': {bannerPeriodsMessages},
    '../store/userStore': {useUserStore: () => ({userId: 1, userList: [{id: 1, server: 'us'}]})},
    '../store/poolStore.ts': {usePoolStore: () => ({poolInfo, poolType: options.crossPool ? undefined : poolType})},
    '../i18n/bannerTargets': {bannerTargetsMessages},
    '../i18n/filteredHistory': {filteredHistoryMessages},
    '../utils/itemHistory': {...itemHistory, outcomeKey: k => `outcome.${k}`},
    '../utils/workspacePreferences': {
      readPreference: key => key === 'workspace.showMoreData' ? detailed : options.preferences?.get(key) ?? null,
      writePreference: (key, value) => options.preferences?.set(key, value),
    },
    '../utils/filteredHistory': {historyDateBounds: () => ({startInclusive: 0, endExclusive: 0})},
    '../utils/recordSearch': {matchesRecord: () => true, useRecordedPulls: () => ({query: ref(''), state: ref('ready'), page: ref(1), result})},
    '../utils/bannerDeadlines': {useBannerDeadlines: () => ({hasEnded: () => false}), commonBannerDeadline: () => 0, validBannerDate: value => Number.isSafeInteger(value) && value > 0},
  }
  modules['./PullDistribution.vue'] = {default: {
    props: ['poolType', 'records'],
    setup: props => () => Vue.h('div', {'data-distribution': props.poolType, 'data-sequences': props.records.length}),
  }}
  modules['./RewardIcon.vue'] = rewardIconModule(modules.vue, options.assets)
  modules['./GridPortraitControl.vue'] = {default: () => Vue.h('button', {'data-portrait-control': ''})}
  for (const name of ['PullTiming', 'PoolHeadline', 'RecordSearch', 'PoolStatistic', 'SelectorStats', 'BannerTargets', 'StandardStats', 'StarterSummary']) {
    modules[`./${name}.vue`] = {default: compile(name, modules)}
  }
  if (options.dialog) modules['./CharacterDetails.vue'] = {default: options.dialog}
  return {component: compile('PoolMain', modules), t}
}

function configure(app, t) {
  app.component('el-tooltip', (_, {slots}) => slots.default())
  Object.assign(app.config.globalProperties, {$t: t, $te: () => true})
  return app
}

function renderOverview(...args) {
  const {component, t} = overviewFixture(...args)
  return renderToString(configure(Vue.createSSRApp(component), t))
}

const timelineTable = html => html.match(/<table role="table">.*?<\/table>/s)[0]
const tableRows = table => [...table.matchAll(/<tr[^>]*>.*?<\/tr>/gs)].slice(1).map(match => match[0])

function mountOverview(test, detailed, options = {}) {
  const dialog = {}
  const copied = []
  const vue = {...Vue, vModelCheckbox: {}, vModelRadio: {}, vModelText: {}, vModelSelect: {}, vShow: {}}
  const {component, t} = overviewFixture(detailed, false, 7, false, {
    ...options, vue, copy: async name => { copied.push(name); return true },
    dialog: {props: ['record', 'review'], setup(props, {emit}) {
      dialog.props = props
      dialog.close = async () => { emit('close'); await Vue.nextTick(); emit('closed') }
      return () => null
    }},
  })
  return {...mountSynthetic(test, component, t), copied, dialog}
}

function mountSynthetic(test, component, t = key => key) {
  const focused = []
  const document = {getSelection: () => null}
  const descendants = node => node.children.flatMap(child => [child, ...descendants(child)])
  const node = (tag, text = '') => ({
    tag, text, props: {}, children: [], ownerDocument: document, isConnected: true,
    focus() { focused.push(this) }, click() { click(this, 0) },
    closest() { return this.tag === 'button' ? this : this.parent?.closest() },
    contains(child) { return descendants(this).includes(child) },
    querySelector() { return descendants(this).find(child => 'data-pull-trigger' in child.props) },
  })
  function click(target, detail = 1) {
    let stopped = false
    for (let currentTarget = target; currentTarget && !stopped; currentTarget = currentTarget.parent) {
      currentTarget.props.onClick?.({target, currentTarget, detail, stopPropagation() { stopped = true }})
    }
  }
  function remove(child) {
    if (child.parent) child.parent.children.splice(child.parent.children.indexOf(child), 1)
    child.parent = null
  }
  const renderer = Vue.createRenderer({
    createElement: node, createText: text => node('#text', text), createComment: text => node('#comment', text),
    setText: (child, text) => { child.text = text }, setElementText: (child, text) => { child.text = text },
    patchProp: (child, key, _old, value) => { child.props[key] = value },
    insert(child, parent, anchor) {
      remove(child)
      parent.children.splice(anchor ? parent.children.indexOf(anchor) : parent.children.length, 0, child)
      child.parent = parent
    },
    remove, parentNode: child => child.parent,
    nextSibling: child => child.parent?.children[child.parent.children.indexOf(child) + 1],
  })
  const root = node('root')
  const app = configure(renderer.createApp(component), t)
  app.mount(root)
  test.after(() => app.unmount())
  return {click, document, focused, descendants, root}
}

test('failed artwork leaves no node and retries when ID or known type changes', async t => {
  const Icon = rewardIcon()
  const itemId = Vue.ref(1000), itemType = Vue.ref()
  const {root, descendants} = mountSynthetic(t, {setup: () => () => Vue.h(Icon, {itemId: itemId.value, itemType: itemType.value})})
  const image = () => descendants(root).find(node => node.tag === 'img')
  const first = image()
  first.props.onError({currentTarget: first})
  await Vue.nextTick()
  assert.equal(image(), undefined)
  itemType.value = 10
  await Vue.nextTick()
  assert.equal(image().props.src, './assets/doll.webp')
  const recovered = image()
  itemId.value = 1001
  itemType.value = 20
  await Vue.nextTick()
  recovered.props.onError({currentTarget: recovered})
  await Vue.nextTick()
  assert.equal(image().props.src, './assets/weapon.webp')
  itemId.value = 1002
  await Vue.nextTick()
  assert.equal(image(), undefined)
  const empty = await renderToString(Vue.createSSRApp(rewardIcon(Vue, {}), {itemId: 1000}))
  assert.doesNotMatch(empty, /<img\b/)
})

test('compact thumbnail rules scope to the image within the density setting', () => {
  const filename = 'RewardIcon.vue'
  const source = readFileSync(new URL(`../src/components/${filename}`, import.meta.url), 'utf8')
  const {descriptor} = parse(source, {filename})
  const {code, errors} = compileStyle({source: descriptor.styles[0].content, scoped: true, id: 'data-v-test', filename})
  assert.deepEqual(errors, [])
  assert.match(code, /:where\(\[data-density='compact'\]\) \.reward-icon\[data-v-test\] \{ inline-size:2rem; block-size:2rem/)
  assert.match(code, /:where\(\[data-density='compact'\]\) \.reward-icon--weapon\[data-v-test\] \{ inline-size:2.625rem/)
})

test('selected reward appears once in the named details and review dialog headers', async () => {
  const record = {ID: '1', Name: 'Synthetic reward', ItemID: 1000, ItemType: 10, PoolType: 7, Timestamp: 0}
  const dialog = {
    props: ['modelValue', 'title'],
    setup(props, {slots}) {
      return () => props.modelValue && Vue.h('div', {role: 'dialog', 'aria-label': props.title,
        'aria-labelledby': props.title ? undefined : 'title-id'}, [
        Vue.h('header', slots.header({titleId: 'title-id', titleClass: 'el-dialog__title'})),
        ...slots.default(),
      ])
    },
  }
  const Details = compile('CharacterDetails', {
    vue: Vue,
    'vue-i18n': {useI18n: () => ({t: key => key, te: () => true, locale: Vue.ref('en')})},
    '../store/userStore': {useUserStore: () => ({userId: 0})},
    '../store/poolStore': {usePoolStore: () => ({})},
    '../utils/bannerTargets': targetUtils,
    '../utils/pullReview': reviewUtils,
    '../utils/itemHistory': itemHistory,
    './RewardIcon.vue': {default: rewardIcon()},
  })
  for (const review of [false, true]) {
    const app = Vue.createSSRApp(Details, {record, review})
    app.config.globalProperties.$i18n = {locale: 'en'}
    app.component('el-dialog', dialog)
    const html = await renderToString(app)
    assert.match(html, /role="dialog" aria-labelledby="title-id".*?<header>.*?<img[^>]*src="\.\/assets\/doll\.webp".*?<span id="title-id"[^>]*role="heading"[^>]*>Synthetic reward<\/span>.*?<\/header>/s)
    assert.equal((html.match(/<img\b/g) ?? []).length, 1)
  }
})

test('list and history cards share native details while Review and Copy stay isolated', async t => {
  for (const [layout, detailed] of [['list', null], ['cards', 'true']]) {
    const preferences = new Map([['workspace.historyLayout', layout]])
    const {click, copied, document, focused, dialog, descendants, root} = mountOverview(t, detailed, {preferences})
    const rows = descendants(root).filter(node => node.tag === 'tr').slice(1)
    assert.equal(descendants(root).filter(node => node.props.type === 'search').length, 1)
    const container = rows[0]
    const [image, ...duplicates] = descendants(container).filter(node => node.tag === 'img')
    assert.equal(image.props.src, './assets/doll.webp')
    assert.equal(duplicates.length, 0)
    assert.equal(image.closest('button'), undefined)
    const details = container.querySelector()
    assert.equal(details.tag, 'button')
    const review = descendants(container).find(node => node.tag === 'button' && node.text === 'Review')
    const background = container.children.find(node => node.props.class === 'pull-date')
    document.getSelection = () => ({rangeCount: 1, isCollapsed: false, getRangeAt: () => ({intersectsNode: () => true})})
    click(background)
    click(details)
    assert.equal(dialog.props.record, null)
    click(details, 0)
    await Vue.nextTick()
    assert.equal(dialog.props.record.ID, '1')
    assert.equal(dialog.props.review, false)
    await dialog.close()
    assert.equal(focused.at(-1), details)
    document.getSelection = () => null
    click(background)
    await Vue.nextTick()
    assert.equal(dialog.props.record.ID, '1')
    assert.equal(dialog.props.review, false)
    assert.equal(focused.at(-1), details)
    await dialog.close()
    click(review, 0)
    await Vue.nextTick()
    assert.equal(dialog.props.review, true)
    await dialog.close()
    assert.equal(focused.at(-1), review)
    click(rows.at(-1))
    await Vue.nextTick()
    assert.equal(dialog.props.record, null)
    const copy = descendants(rows[0]).find(node => node.props.class === 'copy-name')
    if (detailed) {
      click(copy.children[0])
      await Vue.nextTick()
      assert.deepEqual(copied, ['Tololo'])
      assert.equal(dialog.props.record, null)
    } else assert.equal(copy, undefined)
  }
})

test('reward lookup matches exact positive numeric IDs and rejects conflicts and incompatible types', () => {
  const lookup = createRewardIconLookup({...fakeAssets,
    '../assets/rewards/doll/01004.webp': './leading-zero.webp',
    '../assets/rewards/doll/9007199254740991.webp': './max.webp',
    '../assets/rewards/doll/9007199254740992.webp': './unsafe.webp',
  })
  assert.deepEqual(lookup(1000, 10), {kind: 'doll', url: './assets/doll.webp'})
  assert.deepEqual(lookup(1001, 20), {kind: 'weapon', url: './assets/weapon.webp'})
  assert.equal(lookup(Number.MAX_SAFE_INTEGER)?.url, './max.webp')
  for (const id of [undefined, null, 0, -1000, 1000.5, NaN, Infinity, 2 ** 53, '1000', '1000.webp', './assets/doll.webp', 1002, 1004]) {
    assert.equal(lookup(id), undefined)
  }
  for (const type of [10, 20, 30, 0, undefined]) assert.equal(lookup(1002, type), undefined)
  assert.equal(lookup(1000, 20), undefined)
  assert.equal(lookup(1001, 30), undefined)
  assert.equal(createRewardIconLookup({})(1000), undefined)
})

test('timeline and cross-pool cards render obtained art, context and actions in Summary and Detailed', async () => {
  for (const detailed of [null, 'true']) {
    const html = await renderOverview(detailed, false, 1, true, {
      recordFields: [{ItemType: 10}, {ItemType: 20}, {}, {ItemType: 20}],
      roster: [{id: 312, name: 'Owned target', kind: 'doll', copies: 2}, {id: 1000, name: 'Mismatch', kind: 'weapon', copies: 0}],
    })
    const table = timelineTable(html)
    const rows = tableRows(table)
    // Both alt and alt="" serialize the empty alternative for a decorative thumbnail.
    assert.match(rows[0], /<img[^>]*src="\.\/assets\/doll\.webp"[^>]*\salt(?:="")? aria-hidden="true" loading="lazy"[^>]*draggable="false"/)
    assert.match(rows[0], /class="reward-text".*?data-pull-trigger[^>]*aria-label="View details for Tololo,[^"]+".*?timeline-target/s)
    assert.match(rows[1], /src="\.\/assets\/weapon\.webp"/)
    // IDs 1002–1007 conflict, have a mismatched type, or lack a file. ID 1008 is valid even without a known type.
    assert.doesNotMatch(rows.slice(2, 8).join(''), /<img\b/)
    assert.match(rows[8], /src="\.\/assets\/paged-only\.webp".*?Sabrina/s)
    assert.doesNotMatch(table, /\/roster\.webp/)
    assert.equal((rows[0].match(/<img\b/g) ?? []).length, 1)
    assert.equal((table.match(/<th /g) ?? []).length, 5)
    assert.equal(rows[0].includes('class="copy-name"'), !!detailed)
    assert.match(rows[0], /class="pull-date".*class="outcome-column".*class="card-context"/s)
    const resultCell = rows[0].match(/<td role="cell" class="outcome-column">.*?<\/td>/s)[0]
    assert.match(resultCell, /class="timeline-outcome".*class="result-label.*<button[^>]+>Review<\/button>/s)
    assert.doesNotMatch(rows[0], /pull-review/)
    assert.equal(rows[0].includes('card-identifiers'), !!detailed)
    assert.equal(rows[0].includes('Standard Procurement'), !!detailed)
    const roster = html.match(/<details class="roster">.*?<\/details>/s)[0]
    assert.match(roster, /<img[^>]*src="\.\/assets\/roster\.webp"[^>]*>.*?Owned target.*?×2/s)
    assert.equal((roster.match(/<img\b/g) ?? []).length, 1)

    const crossPoolRows = tableRows(timelineTable(await renderOverview(detailed, false, 7, false, {
      crossPool: true, pullFields: [{}, {poolType: 9, outfitCategory: 'outfit'}],
    })))
    assert.match(crossPoolRows[0], /src="\.\/assets\/doll\.webp".*?data-pull-trigger/s)
    assert.doesNotMatch(crossPoolRows[1], /<img\b/)
    assert.match(crossPoolRows[1], /class="pull-category">outfit.categories.outfit.*class="pull-date".*class="card-banner".*Custom Procurement - Weapons.* · gacha.unknownType/s)
    assert.match(crossPoolRows.at(-1), /src="\.\/assets\/paged-only\.webp".*?Sabrina/s)
  }
})

test('All pulls retains artwork for rows without a matching detail record in both modes', async t => {
  for (const detailed of [null, 'true']) {
    const {click, descendants, root} = mountOverview(t, detailed, {pullFields: Array(8).fill({}).concat({rank: 4})})
    const button = descendants(root).find(node => node.tag === 'button' && node.text.trim() === 'recordedPulls.all')
    click(button)
    await Vue.nextTick()
    assert.equal(button.props['aria-pressed'], true)
    const row = descendants(root).filter(node => node.tag === 'tr').at(-1)
    const children = descendants(row)
    assert.ok(children.some(node => node.tag === 'img' && node.props.src === './assets/paged-only.webp'))
    assert.ok(children.some(node => node.tag === 'strong' && node.text === 'Sabrina'))
    assert.equal(children.some(node => 'data-pull-trigger' in node.props), false)
  }
})

test('the layout radios persist selection while preserving the rows, search and open filters', async t => {
  const preferences = new Map()
  const themeStore = Vue.reactive({density: 'comfortable', portraitSize: 125, showPortraitNames: true})
  const {click, descendants, root} = mountOverview(t, 'true', {preferences, themeStore})
  const elements = () => descendants(root)
  const layout = () => elements().find(n => n.props.class?.startsWith('recorded-table history-'))
  const rows = () => elements().filter(n => n.tag === 'tr' && n.parent?.tag === 'tbody')
  const radios = elements().filter(n => n.props.name === 'workspace-history-layout')
  assert.deepEqual(radios.map(n => [n.props.type, n.props.value, n.props.checked]), [
    ['radio', 'list', false], ['radio', 'cards', true], ['radio', 'grid', false],
  ])
  const original = rows()
  assert.equal(original.length, 9)
  const search = elements().find(n => n.props.type === 'search')
  const filters = elements().find(n => n.props['aria-controls'] === 'history-filters')
  click(filters)
  for (const value of ['grid', 'list', 'cards']) {
    const radio = radios.find(n => n.props.value === value)
    radio.props.onChange()
    await Vue.nextTick()
    assert.equal(radios.filter(n => n.props.checked).length, 1)
    assert.equal(radio.props.checked, true)
    assert.equal(layout().props.class, `recorded-table history-${value}`)
    assert.equal(preferences.get('workspace.historyLayout'), value)
    assert.equal(rows().length, original.length)
    for (const [index, row] of rows().entries()) assert.equal(row, original[index])
    assert.equal(search, elements().find(n => n.props.type === 'search'))
    assert.equal(filters.props['aria-expanded'], true)
    if (value === 'grid') {
      assert.equal(layout().props.style['--history-portrait-size'], '125px')
      assert.ok(elements().some(n => 'data-portrait-control' in n.props))
      themeStore.density = 'compact'
      await Vue.nextTick()
      assert.equal(layout().props.class, 'recorded-table history-grid')
      assert.equal(layout().props.style['--history-portrait-size'], '125px')
      assert.equal(preferences.get('workspace.historyLayout'), 'grid')
    }
  }
  const restored = await renderOverview('true', false, 1, true, {preferences})
  assert.match(restored, /recorded-table history-cards/)
  assert.match(restored, /data-distribution="1" data-sequences="9"/)
  assert.equal(tableRows(timelineTable(restored)).length, 9)
})

test('the localized layout control defaults to Cards and reads the preference after theme migration', async () => {
  for (const locale of ['en','ja','kr','zh-CN','zh-TW']) {
    const pack = historyLayoutMessages[locale].historyLayout
    const html = await renderOverview(null, false, 1, true, {locale})
    const group = html.match(/<fieldset class="history-layout">.*?<\/fieldset>/s)[0]
    for (const key of ['label', 'list', 'cards', 'grid']) assert.ok(group.includes(pack[key]))
    assert.match(group, /name="workspace-history-layout" value="cards" checked/)
    assert.match(html, /recorded-table history-cards/)
  }
  const preferences = new Map([['workspace.historyLayout', 'unexpected']])
  assert.match(await renderOverview(null, false, 1, true, {preferences}), /recorded-table history-cards/)
  const migrateTheme = () => preferences.set('workspace.historyLayout', 'grid')
  assert.match(await renderOverview(null, false, 1, true, {preferences, migrateTheme}), /recorded-table history-grid/)
  for (const pool of [8,9,10]) {
    const html = await renderOverview(null, false, pool, false, {preferences})
    assert.match(html, /recorded-table history-list/)
    assert.doesNotMatch(html, /class="history-layout"|history-grid|data-distribution=/)
  }
  assert.match(await renderOverview(null, false, 9, false, {preferences, crossPool: true}), /recorded-table history-grid/)
})

test('history keeps all layouts and Grid fallback labels with an empty artwork bundle', async t => {
  const preferences = new Map([['workspace.historyLayout', 'grid']])
  const theme = {portraitSize: 52, showPortraitNames: false}
  const {descendants, root} = mountOverview(t, 'true', {preferences, theme, assets: {}})
  const elements = () => descendants(root)
  const layout = () => elements().find(n => n.props.class?.startsWith('recorded-table history-'))
  const radios = elements().filter(n => n.props.name === 'workspace-history-layout')
  assert.deepEqual(radios.map(n => n.props.value), ['list', 'cards', 'grid'])
  assert.equal(layout().props.class, 'recorded-table history-grid')
  for (const value of ['list', 'cards', 'grid']) {
    radios.find(n => n.props.value === value).props.onChange()
    await Vue.nextTick()
    assert.equal(layout().props.class, 'recorded-table history-' + value)
    assert.equal(preferences.get('workspace.historyLayout'), value)
    assert.ok(!elements().some(n => 'data-portrait-control' in n.props || n.tag === 'img'))
  }
  assert.equal(layout().props.style['--history-portrait-size'], '96px')
  const html = await renderOverview('true', false, 7, false, {preferences, theme, assets: {}})
  const [row] = tableRows(timelineTable(html))
  assert.match(row, /history-portrait-fallback">Tololo/)
  assert.match(row, /pull-date.*grid-id/s)
})

test('Grid shows timing-colored sequences and separate outcomes, preserving fallback names and each pool cap', async () => {
  const preferences = new Map([['workspace.historyLayout', 'grid']])
  const theme = {density: 'comfortable', portraitSize: 52, showPortraitNames: false}
  const recordFields = [{Count: 18, AcquisitionCount: 80}, {Count: 33, SequenceEstimated: true}, {Count: 71}, {Count: 0}, {Count: 1.5}]
  const options = {theme, preferences, recordFields}
  const html = await renderOverview(null, true, 7, false, options)
  assert.match(html, /recorded-table history-grid/)
  assert.match(html, /--history-portrait-size:52px/)
  const rows = tableRows(timelineTable(html))
  assert.equal(rows.length, 9)
  assert.match(rows[0], /class="timing-tile-count timing-early">18<\/span>/)
  assert.match(rows[0], /result-loss.*?>Missed<\/span>/s)
  assert.match(rows[1], /class="timing-tile-count timing-unknown">≈33<\/span>/)
  assert.doesNotMatch(rows.join(''), /history-portrait-name/)
  for (const row of rows.slice(2, 5)) assert.doesNotMatch(row, /timing-tile-count/)
  assert.match(rows[2], /history-portrait-fallback">Samosek/)
  assert.doesNotMatch(rows[2], /<img/)
  assert.doesNotMatch(rows[8], /data-pull-trigger|timing-tile-count/)
  assert.match(rows[8], /tabindex="0"/)
  const detailed = await renderOverview('true', true, 1, true, {...options, theme: {density: 'compact'}})
  const standard = tableRows(timelineTable(detailed))
  assert.match(standard[0], /history-portrait-name[^>]*>Tololo/)
  assert.match(standard[2], /class="timing-tile-count timing-veryLate">71<\/span>/)
  assert.match(standard[0], /copy-name/)
  assert.match(standard[0], /pull-date/)
  for (const pool of [5,-5]) {
    const starter = await renderOverview(null, false, pool, false, options)
    assert.match(starter, /starter-summary/)
    assert.match(timelineTable(starter), /timing-tile-count timing-unknown">18/)
    assert.doesNotMatch(starter, /timing-early|timing-late|Review<\/button>|data-distribution/)
  }
  for (const args of [[1, {...options, crossPool: true}]]) {
    const other = await renderOverview(null, false, args[0], false, args[1])
    assert.doesNotMatch(timelineTable(other), /timing-tile-count/)
  }
})

test('Grid tiles keep review, copy, name and focus actions separate after art fails with names off', async t => {
  const preferences = new Map([['workspace.historyLayout', 'grid']])
  const theme = {density: 'compact', portraitSize: 40, showPortraitNames: false}
  const {click, dialog, copied, focused, root, descendants} = mountOverview(t, 'true', {preferences, theme})
  const row = descendants(root).find(el => el.tag === 'tr' && el.parent.tag === 'tbody')
  const children = descendants(row)
  const button = children.find(el => el.props.class === 'history-portrait')
  assert.equal(button.tag, 'button')
  assert.match(button.props['aria-label'], /Tololo/)
  click(children.find(el => el.tag === 'img'))
  await Vue.nextTick()
  assert.equal(dialog.props.record.ID, '1')
  assert.equal(dialog.props.review, false)
  await dialog.close()
  assert.equal(focused.at(-1), button)
  const review = children.find(el => el.tag === 'button' && el.text === 'Review')
  click(review, 0)
  await Vue.nextTick()
  assert.equal(dialog.props.review, true)
  await dialog.close()
  assert.equal(focused.at(-1), review)
  click(children.find(el => el.props.class === 'copy-name'))
  await Vue.nextTick()
  assert.deepEqual(copied, ['Tololo'])
  assert.equal(dialog.props.record, null)
  const art = children.find(el => el.tag === 'img')
  art.props.onError({currentTarget: art})
  await Vue.nextTick()
  assert.equal(descendants(button).some(el => el.tag === 'img'), false)
  assert.ok(descendants(button).some(el => el.props.class === 'history-portrait-fallback' && el.text === 'Tololo'))
  for (const pack of Object.values(historyLayoutMessages)) {
    assert.deepEqual(Object.keys(pack.historyLayout.outcomes).sort(), Object.keys(historyLayoutMessages.en.historyLayout.outcomes).sort())
    assert.ok(Object.values(pack.historyLayout.outcomes).every(text => text.trim()))
  }
})

test('repeated Custom names use the period opening or the exact ID in all three layouts', async () => {
  const period = {id:1001, name:'Repeated', status:'expired', startTime:1757150000}
  for (const layout of ['cards','grid','list']) {
    const preferences = new Map([['workspace.historyLayout',layout]])
    const first = async startTime => {
      const info = {bannerPeriods:[period, {...period,id:1002,startTime}]}
      const html = await renderOverview('true', false, -6, false, {preferences,info, pullFields:[{bannerName:'Repeated'}]})
      return tableRows(timelineTable(html))[0]
    }
    assert.match(await first(1700000000), /poolHeadline.openedOn/)
    assert.match(await first(period.startTime), /selector.banner/)
    assert.doesNotMatch(await first(period.startTime), /recordedPulls.banner.*selector.banner/)
  }
})

test('Cards associate each featured or off-banner result with its named banner once', async () => {
  for (const [locale, {historyLayout}] of Object.entries(historyLayoutMessages)) {
    const pullFields = [
      {outcome: 'featured', name: 'Asteria', bannerName: 'Asteria'},
      {outcome: 'offBanner', name: 'Mosin-Nagant', bannerName: 'Asteria'},
    ]
    const rows = tableRows(timelineTable(await renderOverview('true', false, 3, false, {locale, pullFields})))
    for (const row of rows.slice(0, 2)) {
      const result = row.match(/<td role="cell" class="outcome-column">.*?<\/td>/s)[0]
      assert.ok(result.includes(historyLayout.namedBanner.replace('{name}', 'Asteria')))
      assert.doesNotMatch(row, /class="card-banner"/)
      assert.match(row, /class="card-context-line card-identifiers"/)
      assert.doesNotMatch(row.split('</td>')[0], /recordedPulls\.itemId/)
    }
    assert.doesNotMatch(rows[2], /class="result-banner"/)
  }
})

test('timing bars show exact sequence counts against the supported banner cap', async () => {
  for (const detailed of [null, 'true']) {
    for (const [poolType, hard] of [[1,80], [3,80], [6,80], [-6,80], [4,70], [7,70], [-7,70], [5,0], [-5,0]]) {
      const recordFields = [{Count: 27, AcquisitionCount: 125, ItemType: 20}, {Count: hard},
        {Count: 27, SequenceEstimated: true}, {Count: 81}, {Count: 0}, {Count: poolType === 1 ? undefined : -1}, {Count: 2.5}]
      const rows = tableRows(timelineTable(await renderOverview(detailed, false, poolType, false, {recordFields})))
      if (hard) {
        assert.match(rows[0], new RegExp(`27/${hard} pulls`))
        assert.ok(rows[0].includes(`--pull-cap:${hard};`))
        assert.ok(rows[0].includes(`class="timing-fill" style="width:${100 * 27 / hard}%;"`))
        assert.match(rows[1], /class="timing-fill" style="width:100%;"/)
        assert.match(rows[0], /class="timing-count timing-early".*class="timing-track" aria-hidden="true".*class="timing-badge timing-early"/s)
      } else {
        assert.match(rows[0], /27 pulls/)
        assert.doesNotMatch(rows[0], /timing-track/)
      }
      assert.doesNotMatch(rows[0], /125 pulls/)
      for (const row of rows.slice(2, 7)) assert.doesNotMatch(row, /timing-track/)
      assert.match(rows[2], /timing-count timing-unknown.*≈27 pulls.*timing-badge timing-unknown/s)
      if (hard) assert.match(rows[3], /81 pulls.*timing-badge timing-unknown/s)
      else assert.doesNotMatch(rows[0], /timing-badge|timing-track/)
      for (const row of rows.slice(4, 6)) assert.match(row, /<td role="cell" class="pull-timing empty-pull-field"><span>—<\/span><\/td>/)
    }
  }
})

test('Compact List shares a reliable timing cap and keeps the full ratio accessible', async () => {
  const preferences = new Map([['workspace.historyLayout', 'list']])
  const theme = {density: 'compact'}
  const recordFields = [{Count: 27}, {Count: 33, SequenceEstimated: true}]
  for (const [poolType, cap] of [[3, 80], [7, 70], [5, undefined]]) {
    const html = await renderOverview(null, true, poolType, false, {preferences, theme, recordFields})
    assert.match(html, /recorded-table history-list/)
    const table = timelineTable(html)
    const [exact, estimated] = tableRows(table)
    assert.match(exact, /timing-count--inline/)
    assert.match(estimated, /≈33 pulls.*timing-badge timing-unknown/s)
    assert.doesNotMatch(estimated, /timing-track|33\//)
    if (cap) {
      assert.match(table, new RegExp(`<small class="detail-note">${cap}-pull cap</small>`))
      assert.match(exact, new RegExp(`aria-hidden="true">27</span><span class="sr-only">27/${cap} pulls</span>`))
      assert.ok(exact.includes(`width:${100 * 27 / cap}%`))
    } else {
      assert.doesNotMatch(table, /pull cap/)
      assert.doesNotMatch(exact, /timing-track/)
    }
  }
})

test('both timeline views show recorded Standard targets and contextual Review in the Outcome column', async () => {
  const messages = pullReviewMessages.en.pullReview
  for (const detailed of [null, 'true']) {
    const preferences = new Map([['workspace.historyLayout', 'list']])
    const html = await renderOverview(detailed, false, 1, true, {preferences})
    const table = timelineTable(html)
    const rows = tableRows(table)
    const target = name => messages.target.replace('{target}', name)
    assert.match(rows[0], /Tololo.*timeline-target detail-note/s)
    assert.ok(rows[0].includes(target('Synthetic selected target')))
    const outcome = rows[0].match(/<td role="cell" class="outcome-column">.*?<\/td>/s)[0]
    const date = new Intl.DateTimeFormat('en', {dateStyle: 'medium', timeStyle: 'medium'}).format(1757244000 * 1000)
    assert.ok(outcome.includes('aria-label="' + messages.open.replace('{name}', 'Tololo').replace('{date}', date) + '">' + messages.action + '</button>'))
    assert.ok(rows[1].includes(messages.unselected))
    assert.ok(rows[2].includes(target('recordedPulls.itemId')))
    assert.doesNotMatch(rows.slice(3).join(''), /timeline-target|Ineligible target/)
    const ineligibleOutcome = rows[5].match(/<td role="cell" class="outcome-column">(.*?)<\/td>/s)[1]
    assert.match(ineligibleOutcome, /result-beforeSelector/)
    assert.doesNotMatch(ineligibleOutcome, /<button\b/)
    assert.match(rows[5], /<button[^>]*data-pull-trigger[^>]*aria-label="View details for Mosin-Nagant,[^"]*62 pulls"[^>]*><span>Mosin-Nagant<\/span><span class="pull-chevron" aria-hidden="true"/)
    assert.match(table, /<th scope="col" role="columnheader" class="outcome-column">historyFilters.outcome<\/th>/)
  }
})

test('a matched detail record never grants Review to a lower-rarity result', async () => {
  for (const detailed of [null, 'true']) {
    for (const poolType of [1, 7]) {
      const row = tableRows(timelineTable(await renderOverview(detailed, false, poolType, true, {ranks: [4]})))[0]
      assert.match(row, /data-pull-trigger/)
      assert.doesNotMatch(row, />Review<\/button>/)
    }
  }
})

test('Standard displays backend 50/50 wins and attempts below the totals with the roster closed', async () => {
  for (const detailed of [null, 'true']) {
    const html = await renderOverview(detailed, false, 1, true)
    assert.match(html, /class="standard-stats".*?66.7%.*?2 wins \/ 3 attempts/s)
    const roster = html.match(/<details class="roster"><summary>.*?<\/details>/s)[0]
    assert.match(roster, /Synthetic roster target/)
    assert.ok(html.indexOf('2 wins / 3 attempts') < html.indexOf(roster))
    assert.equal(html.includes('By selected target'), Boolean(detailed))
    assert.ok(!roster.includes('2 wins / 3 attempts'))
  }
  assert.doesNotMatch(await renderOverview(null, false), /0%<\/strong>.*?0 wins \/ 0 attempts/)
})

test('review preference only changes the shortcut and keeps details and result labels', async () => {
  for (const layout of ['list','cards','grid']) {
    for (const [mode, count] of [['always',5],['unresolved',4],['hidden',0]]) {
      const html = await renderOverview(null, true, 1, true, {preferences:new Map([['workspace.historyLayout',layout]]),theme:{reviewButtons:mode}})
      const table = timelineTable(html)
      assert.equal((table.match(/>Review<\/button>/g) ?? []).length, count)
      assert.equal((table.match(/data-pull-trigger/g) ?? []).length, 9)
      assert.match(table, /result-loss/)
    }
  }
})

test('Custom and Reunion timeline review stays available with and without a roster', async () => {
  for (const detailed of [null, 'true']) {
    for (const poolType of [6,7,-6,-7]) {
      for (const roster of [false,true]) {
        const html = await renderOverview(detailed, false, poolType, roster, {theme:{reviewButtons:'always'}})
        const table = timelineTable(html)
        const reviewCells = [...table.matchAll(/<td role="cell" class="outcome-column">(.*?)<\/td>/gs)]
        assert.equal(reviewCells.length, 9)
        for (const [, cell] of reviewCells) {
          assert.equal((cell.match(/<button\b/g) ?? []).length, 1)
        }
        assert.equal((table.match(/data-pull-trigger/g) ?? []).length, 8)
        const missing = tableRows(table).at(-1)
        assert.match(missing, /<strong>Sabrina<\/strong>/)
        assert.doesNotMatch(missing, /data-pull-trigger|pull-row/)
      }
    }
  }
})

test('overview separates finished sequences from spending and keeps unknown featured outcomes unclassified', async () => {
  const info = {totalCount: 80, storedCount: 20, rank5Count: 1, rank5Avg: 80, rank5Spent: 80,
    rank5UpAvg: 80, missingCount: 0, missingRate: 0, targetWins: 1, targetAttempts: 1, unknownOutcomes: 0,
    recordList: [{ID: '1', PoolType: 3, BannerID: 12, ItemID: 1025, Count: 60, Name: 'Asteria', BannerName: 'Asteria', TargetKnown: true}]}
  const render = async overrides => {
    const html = await renderOverview('true', false, 3, false, {info: {...info, rank4Count: 10, rank3Count: 69, ...overrides}})
    return html.replaceAll('<!--v-if-->', '')
  }
  const known = await render({})
  assert.match(known, /selector.average<\/div><div class="stat-value">60<\/div>/)
  assert.match(known, /selector.spent <strong>80<\/strong>/)
  assert.match(known, /historyFilters.chanceMiss<\/div><div class="stat-value">0%<\/div>/)
  const latest = known.match(/<div class="last-five-star">(.*?)<\/div>/s)[1]
  assert.doesNotMatch(latest, /recordedPulls.banner|Asteria · Asteria/)
  const missing = await render({unknownOutcomes: 1, targetAttempts: 0, targetWins: 0, recordList: [{...info.recordList[0], TargetKnown: false}]})
  assert.match(missing, /historyFilters.unknownFeatured/)
  assert.match(missing, /historyFilters.chanceMiss<\/div><div class="stat-value">—<\/div>/)
  assert.match(missing, /historyFilters.featuredSpent<\/div><div class="stat-value">—<\/div>/)
  const partial = await render({rank5Count: 4, totalCount: 240, unknownOutcomes: 1, missingCount: 1,
    targetWins: 1, targetAttempts: 2, rank5UpAvg: 0, missingRate: 0.5, recordList: [{...info.recordList[0], TargetKnown: false}]})
  assert.match(partial, /historyFilters.featuredSpent<\/div><div class="stat-value">80–120<\/div>/)
  assert.match(partial, /historyFilters.chanceMiss<\/div><div class="stat-value">50%<\/div>/)
  assert.match(partial, /featured-coverage.*spendingRange.*chanceSample.*affectedBanners/s)
  const lossOnly = await render({missingCount: 1, targetWins: 0, targetAttempts: 1})
  assert.match(lossOnly, /historyFilters.chanceMiss<\/div><div class="stat-value">100%<\/div>/)
  assert.match(lossOnly, /historyFilters.noFeatured/)
  const empty = await render({rank5Count: 0, targetAttempts: 0, targetWins: 0, rank5Spent: 0, rank5UpAvg: 0, recordList: [], storedCount: 80})
  assert.match(empty, /selector.average<\/div><div class="stat-value">—<\/div>/)
  assert.match(empty, /historyFilters.chanceMiss<\/div><div class="stat-value">—<\/div>/)
  assert.doesNotMatch(empty, /NaN|Infinity/)
  const standard = await renderOverview('true', false, 1, false, {info})
  assert.match(standard, /selector.average<\/span><strong>60<\/strong>/)
  assert.match(standard, /selector.spent <strong>80<\/strong>/)
})

test('Detailed Grid uses a single timing display per valid tile and leaves estimated counts neutral', async () => {
  const preferences = new Map([['workspace.historyLayout', 'grid']])
  const html = await renderOverview('true', true, 7, false, {preferences, recordFields:[{Count: 40}, {Count: 61, SequenceEstimated:true}]})
  const rows = tableRows(timelineTable(html))
  assert.equal((rows[0].match(/timing-tile-count/g) ?? []).length, 1)
  assert.match(rows[1], /timing-tile-count timing-unknown">≈61/)
  for (const row of rows.slice(0, 2)) {
    assert.doesNotMatch(row, /timing-track|timing-fill|timing-badge/)
    assert.match(row, /history-portrait-name.*copy-name.*recordedPulls.banner.*grid-time.*grid-id/s)
    assert.equal((row.match(/recordedPulls.itemId/g) ?? []).length, 1)
  }
})

test('copy history adds only the linked loss supplied by the backend, once', async () => {
  const Ledger = compile('CopyAcquisition', {
    vue: Vue, 'vue-i18n': {useI18n: () => ({t: (key, params) => key === 'guide.pulls' ? params.count + ' pulls' : key, locale: Vue.ref('en')})},
    '../utils/itemHistory': itemHistory,
  })
  const render = (basis, total = 77, loss = {ID: '11', Count: 32, Name: 'First reward'}) => renderToString(Vue.createSSRApp(Ledger,
    {pull: {PoolType: 6, Name: 'Last reward', Count: 45, AcquisitionCount: total, PreviousLoss: loss, CostBasis: basis}}))
  for (const basis of ['linked', 'recordedLoss', 'carried', 'unknownRarity']) {
    const html = await render(basis)
    assert.match(html, /32 pulls.*First reward.*\+.*45 pulls.*Last reward.*=.*77 pulls/s)
    assert.equal((html.match(/data-loss-id=/g) ?? []).length, 1)
    assert.equal(html.includes('≈77 pulls'), !['linked', 'recordedLoss'].includes(basis))
  }
  assert.match(await render('bannerUnknown'), /acquisition.basis.bannerUnknown/)
  for (const html of [await render('direct', 45), await render('unknown',45), await render('bannerUnknown'), await render('incomplete',45), await render('linked',55)]) {
    assert.doesNotMatch(html, /copy-ledger-loss|First reward|copy-ledger-operator/)
    assert.equal((html.match(/45 pulls/g) ?? []).length, 1)
  }
})

test('the Compact Standard list groups pity and totals and removes repeated fields', async () => {
  const preferences = new Map([['workspace.historyLayout', 'list']])
  const html = await renderOverview(null, false, 1, false, {preferences, theme: {density: 'compact'}})
  const table = timelineTable(html)
  assert.equal(html.match(/Standard Procurement/g).length, 1)
  assert.match(html, /<meter[^>]*max="80"/)
  assert.match(html, /summary-totals.*558.*9.*62/s)
  assert.equal(table.match(/<th /g).length, 3)
  assert.equal(table.match(/class="reward-details"/g).length, 9)
  assert.equal(table.match(/<tr role="row" tabindex="-1" class="pull-row">/g).length, 9)
  assert.equal(table.match(/data-pull-trigger/g).length, 9)
  assert.match(html, /class="recorded-table history-list" tabindex="0" role="region"/)
  const radios = [...html.matchAll(/<input[^>]*name="workspace-data-view"[^>]*>/g)].map(match => match[0])
  assert.equal(radios.length, 2)
  assert.match(radios[0], /\bchecked\b/)
  assert.doesNotMatch(radios[1], /\bchecked\b/)
  assert.doesNotMatch(table, /historyFilters.outcome|recordedPulls.itemId|recordedPulls.viewDetails|Standard Procurement/)
  assert.match(html, /aria-expanded="false" aria-controls="history-filters"/)
  assert.match(html, /id="history-filters"[^>]*display:none/)
  assert.match(html, /type="search"/)
})

test('the detailed view recovers extra stats, IDs and dated outcomes without losing a single result', async () => {
  const html = await renderOverview('true', false)
  const table = timelineTable(html)
  assert.match(html, /summary-extra.*70.*479/s)
  assert.match(html, /name="workspace-data-view"[^>]*value="true"[^>]*checked/)
  assert.equal((table.match(/data-pull-trigger/g) ?? []).length, 9)
  assert.equal(table.match(/<th /g).length, 5)
  assert.equal((table.match(/class="card-identifiers"|class="card-context-line card-identifiers"/g) ?? []).length, 9)
  assert.doesNotMatch(table, /recordedPulls.details|recordedPulls.viewDetails/)
  for (const row of tableRows(table)) assert.equal((row.match(/<td[ >]/g) ?? []).length, 5)
  assert.equal((table.match(/class="copy-name"/g) ?? []).length, 9)
  assert.equal(table.match(/recordedPulls.itemId/g).length, 9)
  assert.equal(table.match(/historyFilters.beforeSelector/g).length, 4)
  assert.equal(table.match(/outcome.unknown/g).length, 5)
  const compact = await renderOverview('false', true)
  assert.match(compact, /result-loss/)
  assert.doesNotMatch(compact, /result-unknown/)
})

test('Custom and Reunion show secondary stats directly in Detailed and reserve Calculation details for copy', async () => {
  for (const poolType of [6, 7, -6, -7]) {
    const summary = await renderOverview(null, false, poolType, false, {theme:{reviewButtons:'always'}})
    const detailed = await renderOverview('true', false, poolType, false, {theme:{reviewButtons:'always'}})
    assert.doesNotMatch(summary, /selector-secondary/)
    const table = timelineTable(summary)
    assert.equal((table.match(/<tr role="row" tabindex="-1" class="pull-row">/g) ?? []).length, 8)
    assert.equal((table.match(/data-pull-trigger/g) ?? []).length, 8)
    assert.match(detailed, /selector-secondary.*?rank4Data.*?selector.expired.*?<details class="help-panel">/s)
    for (const html of [summary, detailed]) {
      const calculation = html.match(/<details class="help-panel">.*?<\/details>/s)[0]
      assert.match(calculation, /dashboard.details.*selector.explanation.*selector.historyNote/s)
      assert.doesNotMatch(calculation, /stat-card/)
    }
    for (const html of [summary, detailed]) {
      assert.equal((html.match(/type="search"/g) ?? []).length, 1)
      assert.equal((html.match(/data-pull-trigger/g) ?? []).length, 8)
      assert.equal((html.match(/>Review<\/button>/g) ?? []).length, 9)
      assert.match(html, /class="banner-scope-all"[^>]*aria-pressed="true"/)
      assert.match(html, /banner-scope-picker[^>]*aria-expanded="false"/)
      assert.doesNotMatch(html, /selector-record-grid|banner-pulls|record-detail-trigger|historyFilters.anyBanner/)
    }
    assert.doesNotMatch(detailed, /character.view|details-button/)
  }
})

test('banner selection keeps exact IDs, unknown dates and complete totals distinct from matching records', async () => {
  const base = {name: 'Repeated name', status: 'expired', startTime: 1757118400, endTime: 1757244000,
    totalCount: 156, rank5Count: 3, tailCount: 18, lastTimestamp: 1757224000, pityEstimated: false}
  const info = {bannerPeriods: [{...base, id: 301}, {...base, id: 302},
    {...base, id: 303, status: 'unknown', startTime: 0, endTime: 0, pityEstimated: true,
      unknownRankCount: 1, unknownOutcomes: 2, totalCount: 0, rank5Count: 0}]}
  for (const [lang, {bannerPeriods: copy}] of Object.entries(bannerPeriodsMessages)) {
    assert.deepEqual(Object.keys(copy), Object.keys(bannerPeriodsMessages.en.bannerPeriods))
    assert.doesNotMatch(copy.chanceRolls, /50\/50|75\/25/)
    const t = (key, params = {}) => {
      if (key === 'selector.banner') return 'Banner #' + params.id
      return (copy[key.split('.')[1]] ?? key).replace(/\{(\w+)\}/g, (_, name) => params[name])
    }
    const Picker = compile('SelectorStats', {
      vue: Vue, 'vue-i18n': {useI18n: () => ({t, locale: Vue.ref(lang)})},
      '../i18n/bannerPeriods': {bannerPeriodsMessages},
      '../utils/bannerDeadlines': {validBannerDate: value => value > 0},
    })
    const render = bannerId => renderToString(Vue.createSSRApp(Picker, {bannerId, info, detailed: true}))
    const all = await render(undefined)
    assert.ok(all.includes(copy.all) && all.includes(copy.choose))
    assert.doesNotMatch(all, /banner-scope-totals|role="list"/)
    const selected = await render(302)
    assert.match(selected, /banner-scope-picker[^>]*aria-pressed="true".*?Banner #302.*?banner-scope-totals.*?156/s)
    assert.doesNotMatch(selected, /Banner #301|NaN|Infinity/)
    const unknown = await render(303)
    assert.ok(unknown.includes(copy.datesUnknown) && unknown.includes(copy.estimated))
    assert.match(unknown, /Banner #303/)
    assert.doesNotMatch(unknown, /NaN|Infinity|1970/)
  }
})
