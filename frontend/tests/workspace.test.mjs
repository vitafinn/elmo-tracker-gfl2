import {appearancePreviewMessages} from '../src/i18n/appearancePreview.ts'
import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {compileScript, parse} from '@vue/compiler-sfc'
import {renderToString} from '@vue/server-renderer'
import * as Vue from 'vue'
import ts from 'typescript'

const read = path => readFileSync(new URL(path, import.meta.url), 'utf8')
const transpile = source => ts.transpileModule(source, {
  compilerOptions: {target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext}
}).outputText

function preferences(storage) {
  const source = transpile(read('../src/utils/workspacePreferences.ts')).replace(/^export /gm, '')
  return new Function('localStorage', `${source}; return {readPoolPreference, savePoolPreference,
    readWindowPreference, saveWindowPreference, isSettingsShortcut, isHistorySearchShortcut, readPrivacyPreference, savePrivacyPreference, privacyModes};`)(storage)
}

function memoryStorage() {
  const values = new Map()
  return {getItem: key => values.get(key) ?? null, setItem: (key, value) => values.set(key, value)}
}

test('last pool is isolated per account and zero and negative pool IDs round-trip', () => {
  const storage = memoryStorage()
  const {readPoolPreference, savePoolPreference} = preferences(storage)
  savePoolPreference(1, -6)
  savePoolPreference(2, 0)
  savePoolPreference(undefined, 7)
  storage.setItem('workspace.pool.3', '9oops')
  assert.equal(readPoolPreference(1), -6)
  assert.equal(readPoolPreference(2), 0)
  assert.equal(readPoolPreference(3), undefined)
  assert.equal(readPoolPreference(undefined), undefined)
  assert.equal(storage.getItem('workspace.pool.undefined'), null)
})

test('window settings remember the normal size and reject malformed saved values', () => {
  const storage = memoryStorage()
  const {readWindowPreference, saveWindowPreference} = preferences(storage)
  const saved = {w: 960, h: 600, maximized: true}
  saveWindowPreference(saved)
  assert.deepEqual(readWindowPreference(), saved)
  for (const invalid of ['{', 'null', '{"w":959,"h":600,"maximized":false}', '{"w":960,"h":600}']) {
    storage.setItem('workspace.window', invalid)
    assert.equal(readWindowPreference(), undefined)
  }
  const unavailable = () => { throw Error('storage disabled') }
  const disabled = preferences({getItem: unavailable, setItem: unavailable})
  assert.doesNotThrow(() => disabled.saveWindowPreference(saved))
  assert.equal(disabled.readWindowPreference(), undefined)
})

test('privacy upgrades legacy settings and tolerates unavailable storage', () => {
  const storage = memoryStorage()
  const prefs = preferences(storage)
  assert.equal(prefs.readPrivacyPreference(), 'normal')
  storage.setItem('workspace.privacy', 'true')
  assert.equal(prefs.readPrivacyPreference(), 'anonymous')
  storage.setItem('workspace.privacy', 'false')
  assert.equal(prefs.readPrivacyPreference(), 'normal')
  for (const mode of prefs.privacyModes) {
    prefs.savePrivacyPreference(mode)
    assert.equal(prefs.readPrivacyPreference(), mode)
  }
  const unavailable = () => { throw Error('storage disabled') }
  const disabled = preferences({getItem: unavailable, setItem: unavailable})
  assert.doesNotThrow(() => disabled.savePrivacyPreference('hideUid'))
  assert.equal(disabled.readPrivacyPreference(), 'normal')
})

test('workspace shortcuts honor modifier keys and composition', () => {
  const {isSettingsShortcut, isHistorySearchShortcut} = preferences(memoryStorage())
  assert.equal(isSettingsShortcut({key: ',', ctrlKey: true}), true)
  assert.equal(isSettingsShortcut({key: ',', metaKey: true}), true)
  assert.equal(isHistorySearchShortcut({key: 'F', ctrlKey: true}), true)
  for (const extra of [{repeat: true}, {isComposing: true}, {defaultPrevented: true}, {altKey: true}, {shiftKey: true}]) {
    assert.equal(isSettingsShortcut({key: ',', ctrlKey: true, ...extra}), false)
    assert.equal(isHistorySearchShortcut({key: 'f', ctrlKey: true, ...extra}), false)
  }
  assert.equal(isSettingsShortcut({key: ',', ctrlKey: false, metaKey: false}), false)
  assert.equal(isHistorySearchShortcut({key: ',', ctrlKey: true}), false)
})

const {descriptor} = parse(read('../src/components/SelectorUser.vue'))
const compiled = transpile(compileScript(descriptor, {id: 'account-selector', inlineTemplate: true}).content)
const loadSelector = new Function('Vue', 'SavedConnection', 'useImportStore', 'useUserStore', 'HasSavedConnection', compiled
  .replace(/^import (\{[^}]+\}) from ['"]vue['"];?$/gm, (_, names) => `const ${names.replace(/ as /g, ': ')} = Vue`)
  .replace(/^import .*$/gm, '')
  .replace('export default', 'return'))

async function renderSelector(privacy, userId = 2, checkConnection) {
  const userList = [
    {id: 1, server: 'asia', uid: '9007199254740993', nickname: ''},
    {id: 2, server: 'asia', uid: '9007199254740995', nickname: 'Sample account'},
  ]
  const hasSavedConnection = checkConnection ?? (() => assert.fail('file checked before dropdown opened'))
  const selector = loadSelector(Vue, () => null, () => ({}), () => ({userList, userId}), hasSavedConnection)
  const app = Vue.createSSRApp(selector, {privacy})
  app.component('el-dropdown', {
    setup(_, {slots, attrs}) {
      if (checkConnection) Vue.onServerPrefetch(() => attrs.onVisibleChange(true))
      return () => Vue.h('div', [slots.default?.(), slots.dropdown?.()])
    },
  })
  for (const name of ['el-dropdown-menu', 'el-dropdown-item']) {
    app.component(name, {setup: (_, {slots}) => () => Vue.h('div', slots.default?.())})
  }
  app.config.globalProperties.$t = (key, values) => key === 'workspace.privateAccount' ? `Account ${values.number}` : key
  return (await renderToString(app)).replace(/<!--.*?-->/g, '')
}

test('account selector shows the nickname and exact UIDs in Normal', async () => {
  const standard = await renderSelector('normal')
  assert.match(standard, /class="account-label">server\.asia · <bdi>9007199254740995 · Sample account<\/bdi>/)
  assert.match(standard, /server\.asia · <bdi>9007199254740993<\/bdi>/)
  assert.match(standard, /server\.asia · <bdi>9007199254740995 · Sample account<\/bdi>/)
  assert.doesNotMatch(standard, /savedConnection\.forget/)
  const unnamed = await renderSelector('normal', 1)
  assert.match(unnamed, /class="account-label">server\.asia · <bdi>9007199254740993<\/bdi>/)
})

test('privacy hides UIDs and nicknames in the header and menu', async () => {
  const hiddenUid = await renderSelector('hideUid')
  assert.doesNotMatch(hiddenUid, /9007199254740993|9007199254740995/)
  assert.match(hiddenUid, /Sample account/)
  assert.match(hiddenUid, /Account 1/)
  const masked = await renderSelector('anonymous')
  assert.doesNotMatch(masked, /9007199254740993|9007199254740995|Sample account/)
  assert.match(masked, /Account 1/)
  assert.equal(masked.match(/Account 2/g)?.length, 2)
})

test('opening the account menu offers legacy cleanup only when the file exists', async () => {
  for (const exists of [true, false, undefined]) {
    let checks = 0
    const markup = await renderSelector('normal', 2, async () => {
      checks++
      if (exists === undefined) throw Error('file check failed')
      return exists
    })
    assert.equal(checks, 1)
    assert.equal(markup.includes('savedConnection.forget'), exists === true)
  }
})

test('Settings forwards the privacy value to the Data section', async () => {
  const {descriptor} = parse(read('../src/components/AppSettings.vue'))
  const compiled = transpile(compileScript(descriptor, {id: 'app-settings', inlineTemplate: true}).content)
  const loadSettings = new Function('Vue', 'DataSettings', 'ButtonColorPalette', 'ButtonVersion', 'SelectorLanguage', 'CaptureSecurity', 'useImportStore', 'privacyModes', 'useI18n', 'appearancePreviewMessages', compiled
    .replace(/^import (\{[^}]+\}) from ['"]vue['"];?$/gm, (_, names) => `const ${names.replace(/ as /g, ': ')} = Vue`)
    .replace(/^import .*$/gm, '')
    .replace('export default', 'return'))
  const dataPanel = {props: ['privacy'], setup: props => () => Vue.h('p', `Data privacy ${props.privacy}`)}
  const empty = () => null
  for (const privacy of ['normal', 'hideUid', 'anonymous']) {
    const settings = loadSettings(Vue, dataPanel, empty, empty, empty, empty, () => ({}), ['normal', 'hideUid', 'anonymous'], () => ({locale: Vue.ref('en')}), appearancePreviewMessages)
    const app = Vue.createSSRApp(settings, {modelValue: true, privacy, version: 'dev', update: '', releases: ''})
    app.component('el-dialog', {setup: (_, {slots}) => () => Vue.h('div', slots.default?.())})
    app.config.globalProperties.$t = key => key
    const markup = await renderToString(app)
    assert.match(markup, /settings-data/)
    assert.ok(markup.includes('Appearance'))
    assert.ok(markup.includes('Data privacy ' + privacy))
  }
})
