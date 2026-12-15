import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import test from 'node:test'
import {compileScript, parse} from '@vue/compiler-sfc'
import {renderToString} from '@vue/server-renderer'
import * as Pinia from 'pinia'
import ts from 'typescript'
import * as Vue from 'vue'
import {createI18n} from 'vue-i18n'
import en from '../src/i18n/en.ts'
import ja from '../src/i18n/ja.ts'
import kr from '../src/i18n/kr.ts'
import zhCN from '../src/i18n/zh-CN-extra.ts'
import zhTW from '../src/i18n/zh-TW-extra.ts'

const read = path => readFileSync(new URL(`../src/${path}`, import.meta.url), 'utf8')

function load(source, modules = {}, storage) {
  const code = ts.transpileModule(source, {
    compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022}
  }).outputText
  const exports = {}
  const document = {documentElement: {dataset: {}, style: {setProperty() {}}}}
  new Function('exports', 'require', 'localStorage', 'document', code)(exports, id => {
    if (id in modules) return modules[id]
    throw Error(`Unexpected module ${id}`)
  }, storage, document)
  return exports
}

const pool = (poolType, unused = false) => ({poolType, unused})
const standardMenu = [pool(1), pool(2, true), pool(3), pool(4, true)]

function tracker({menus = {11: standardMenu, 22: standardMenu}, saved = new Map(), userId = 11} = {}) {
  const storage = {getItem: key => saved.get(key) ?? null, setItem: (key, value) => saved.set(key, value)}
  const users = Vue.reactive({userId})
  const pinia = Pinia.createPinia()
  const preferences = load(read('utils/workspacePreferences.ts'), {}, storage)
  const {useThemeStore} = load(read('store/themeStore.ts'), {
    pinia: Pinia, vue: Vue, '../utils/workspacePreferences.ts': preferences,
  }, storage)
  const theme = useThemeStore(pinia)
  const calls = []
  const {usePoolStore} = load(read('store/poolStore.ts'), {
    pinia: Pinia, vue: Vue,
    './userStore': {useUserStore: () => users}, './themeStore': {useThemeStore: () => theme},
    '../utils/workspacePreferences': preferences,
    '../utils/notify': {NotifyError: (_, error) => assert.fail(String(error))},
    '../../wailsjs/go/handler/App': {
      GetPoolNavigation: async id => { calls.push(['menu', id]); return menus[id] },
      GetPoolInfo: async (id, type) => { calls.push(['details', id, type]); return {} },
    },
  })
  return {pools: usePoolStore(pinia), theme, calls, saved, users}
}

const file = 'AppMain.vue'
const {descriptor} = parse(read(`components/${file}`), {filename: file})
const appMain = compileScript(descriptor, {id: 'pool-visibility-test', inlineTemplate: true}).content

function sidebar(app, locale = 'en') {
  const {pools, theme, users} = app
  const {default: component} = load(appMain, {
    vue: Vue,
    './PoolMain.vue': {default: {render: () => null}},
    './PoolRadio.vue': {default: {props: ['poolType'], render() { return Vue.h('button', this.poolType) }}},
    '../store/poolStore': {usePoolStore: () => pools}, '../store/themeStore': {useThemeStore: () => theme},
    '../store/userStore': {useUserStore: () => users}, '../utils/workspacePreferences': {},
  })
  return renderToString(Vue.createSSRApp(component).use(createI18n({legacy: false, locale,
    messages: {en, ja, kr, 'zh-CN': zhCN, 'zh-TW': zhTW}})))
}

test('sidebar renders one keyboard-operable disclosure with localized counts and labels', async () => {
  const app = tracker()
  await app.pools.updatePoolInfo()
  const labels = {
    en: ['Show 2 hidden pools', 'Hide unused pools'], ja: ['非表示の調達枠を2件表示', '未使用の調達枠を隠す'],
    kr: ['숨긴 발주 2개 표시', '사용하지 않는 발주 숨기기'],
    'zh-CN': ['显示 2 个隐藏卡池', '隐藏未使用的卡池'], 'zh-TW': ['顯示 2 個隱藏卡池', '隱藏未使用的卡池'],
  }
  for (const [locale, [show, hide]] of Object.entries(labels)) {
    app.theme.updateHideUnusedPools(true)
    const collapsed = await sidebar(app, locale)
    assert.match(collapsed, /<button type="button" class="text-link" aria-expanded="false" aria-controls="pool-nav-list">/)
    assert.match(collapsed, /<svg[^>]+aria-hidden="true" focusable="false"/)
    assert.ok(collapsed.includes(show))
    app.theme.updateHideUnusedPools(false)
    const expanded = await sidebar(app, locale)
    assert.match(expanded, /aria-expanded="true"/)
    assert.ok(expanded.includes(hide))
  }
  assert.equal(app.pools.unusedPoolCount, 2)
  assert.equal(app.pools.hiddenPoolCount, 0)
  assert.deepEqual(app.calls, [['menu', 11], ['details', 11, 1]])
  assert.equal(tracker({saved: app.saved}).theme.hideUnusedPools, false)

  const one = tracker({menus: {11: [pool(1), pool(2, true)]}})
  await one.pools.updatePoolInfo()
  assert.match(await sidebar(one), /Show 1 hidden pool</)
  const none = tracker({menus: {11: [pool(1)]}})
  await none.pools.updatePoolInfo()
  for (const hide of [true, false]) {
    none.theme.updateHideUnusedPools(hide)
    assert.doesNotMatch(await sidebar(none), /pool-navigation-filter/)
  }
})

test('hiding or starting hidden restores the latest visible pool for the current account', async () => {
  const saved = new Map([['workspace.pool.11', '3']])
  const {pools, theme, users, calls} = tracker({saved})
  await pools.updatePoolInfo()
  assert.deepEqual(calls, [['menu', 11], ['details', 11, 3]])
  theme.updateHideUnusedPools(false)
  pools.selectPool(2)
  pools.selectPool(4)
  const restarted = tracker({saved})
  restarted.theme.updateHideUnusedPools(true)
  await restarted.pools.updatePoolInfo()
  assert.deepEqual(restarted.calls, [['menu', 11], ['details', 11, 3]])
  theme.updateHideUnusedPools(true)
  assert.equal(pools.poolType, 3)
  assert.equal(saved.get('workspace.pool.11'), '3')
  assert.deepEqual(calls.slice(-3), [['details', 11, 2], ['details', 11, 4], ['details', 11, 3]])
  users.userId = 22
  await pools.updatePoolInfo()
  assert.equal(pools.poolType, 1)
  users.userId = 11
  await pools.updatePoolInfo()
  assert.equal(pools.poolType, 3)
  assert.equal(saved.get('workspace.pool.22'), '1')
})

test('all-hidden navigation keeps a recovery count and can restore a saved selection', async () => {
  const app = tracker({menus: {11: [pool(1, true), pool(2, true)]}, saved: new Map([['workspace.pool.11', '2']])})
  const {pools, theme, saved, calls} = app
  await pools.updatePoolInfo()
  assert.equal(pools.poolType, undefined)
  assert.equal(pools.hiddenPoolCount, 2)
  assert.doesNotMatch(await sidebar(app), /pool-navigation/)
  assert.deepEqual(calls, [['menu', 11]])
  theme.updateHideUnusedPools(false)
  assert.equal(pools.poolType, 2)
  assert.equal(saved.get('workspace.pool.11'), '2')
  assert.equal(pools.hiddenPoolCount, 0)
  assert.match(await sidebar(app), /Hide unused pools/)
  theme.updateHideUnusedPools(true)
  assert.equal(pools.hiddenPoolCount, 2)
  assert.equal(saved.get('workspace.pool.11'), '')
})
