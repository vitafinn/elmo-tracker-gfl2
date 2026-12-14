import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {compileScript, parse} from '@vue/compiler-sfc'
import * as Vue from 'vue'
import * as i18nApi from 'vue-i18n'
import ts from 'typescript'
import {workspaceMessages} from '../src/i18n/workspace.ts'

const read = path => readFileSync(new URL(path, import.meta.url), 'utf8')
function loadModule(source, imports = {}) {
  const {outputText} = ts.transpileModule(source, {
    compilerOptions: {target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS},
  })
  const exports = {}
  new Function('require', 'exports', outputText)(name => {
    assert.ok(Object.hasOwn(imports, name), `Unexpected import: ${name}`)
    return imports[name]
  }, exports)
  return exports
}

const messages = loadModule(read('../src/i18n/dataSettings.ts'))
const labels = messages.dataSettingsMessages.en
const {descriptor} = parse(read('../src/components/DataSettings.vue'))
const panelSource = compileScript(descriptor, {id: 'data-settings', inlineTemplate: true}).content
const fixture = {
  safetyRetention: 5,
  location: {path: 'C:/private/active.db', legacyPath: 'C:/private/legacy.db', legacyMode: 'separate'},
  accounts: [{localId: 7, uid: '97412345678', server: 'asia', nickname: 'Private nickname',
    pullCount: 12, firstPull: 1700000000, lastPull: 1700000000, checkedAt: 0, addedCount: 0}],
}
const review = {ticket: 'review-ticket', currentAccounts: 1, currentPulls: 12, accounts: 1, pulls: 12}
const settle = () => new Promise(resolve => setImmediate(resolve))

function mountPanel(t, bindings = {}, locale = 'en') {
  const calls = []
  const component = loadModule(panelSource, {
    vue: Vue,
    'vue-i18n': i18nApi,
    '../i18n/dataSettings': messages,
    '../../wailsjs/go/handler/App': {
      GetDataSettings: async () => { calls.push(['load']); return fixture },
      PrepareHistoryAccountRemoval: async id => { calls.push(['prepare removal', id]); return review },
      PrepareHistoryRestore: async () => { calls.push(['prepare restore']); return null },
      DiscardHistoryReview: async ticket => { calls.push(['discard', ticket]) },
      ConfirmHistoryReview: async ticket => { calls.push(['confirm', ticket]) },
      ...bindings,
    },
    '../../wailsjs/runtime/runtime': {WindowReloadApp: () => calls.push(['reload']), ClipboardSetText: async uid => { calls.push(['copied', uid]); return true }},
  }).default
  const nodes = []
  const root = {children: []}
  function remove(node) {
    if (!node.parent) return
    const siblings = node.parent.children
    siblings.splice(siblings.indexOf(node), 1)
    node.parent = null
  }
  const renderer = Vue.createRenderer({
    createElement: tag => {
      const node = {tag, props: {}, children: []}
      nodes.push(node)
      return node
    },
    createText: text => {
      const node = {text}
      nodes.push(node)
      return node
    },
    createComment: () => ({}),
    setText: (node, text) => { node.text = text },
    setElementText: (node, text) => {
      for (const child of node.children) child.parent = null
      node.children.length = 0
      node.text = text
    },
    patchProp: (node, prop, _before, value) => { node.props[prop] = value },
    insert: (node, parent, anchor) => {
      remove(node)
      parent.children.splice(anchor ? parent.children.indexOf(anchor) : parent.children.length, 0, node)
      node.parent = parent
    },
    remove,
    parentNode: node => node.parent,
    nextSibling: node => {
      const siblings = node.parent?.children
      return siblings?.[siblings.indexOf(node) + 1] ?? null
    },
  })
  const privacy = Vue.ref('normal')
  const workspace = Object.fromEntries(Object.entries(workspaceMessages).map(([key, workspace]) => [key, {workspace}]))
  const i18n = i18nApi.createI18n({legacy: false, locale, fallbackLocale: 'en', messages: workspace})
  const app = renderer.createApp(() => Vue.h(component, {privacy: privacy.value})).use(i18n)
  app.mount(root)
  const unmount = () => {
    if (root.children.length) app.unmount()
  }
  t.after(unmount)
  const mounted = node => node === root || !!node?.parent && mounted(node.parent)
  const descendants = node => (node.children ?? []).flatMap(child => [child, ...descendants(child)])
  return {
    calls, privacy, unmount,
    text: () => descendants(root).map(node => node.text).join(' '),
    facts: () => descendants(root).filter(node => node.tag === 'dd'),
    dom: () => JSON.stringify(nodes.filter(mounted).map(({tag, text, props}) => ({tag, text, props}))),
    button: label => nodes.find(node => node.tag === 'button' && node.text === label && mounted(node)),
  }
}

test('all Data Settings locales translate the same keys and interpolation parameters', () => {
  const {en, ...translations} = messages.dataSettingsMessages
  const params = text => [...text.matchAll(/\{(\w+)\}/g)].map(match => match[1]).sort()
  assert.deepEqual(Object.keys(translations).sort(), ['ja', 'kr', 'zh-CN', 'zh-TW'])
  for (const [locale, translation] of Object.entries(translations)) {
    assert.deepEqual(Object.keys(translation).sort(), Object.keys(en).sort(), locale)
    for (const [key, original] of Object.entries(en)) {
      assert.ok(translation[key].trim(), `${locale}.${key}`)
      if (key !== 'uid') assert.notEqual(translation[key], original, `${locale}.${key}`)
      assert.deepEqual(params(translation[key]), params(original), `${locale}.${key}`)
    }
  }
})

test('privacy explains masked folders in all locales without exposing paths or folder actions', async t => {
  for (const [locale, labels] of Object.entries(workspaceMessages)) {
    const panel = mountPanel(t, {}, locale)
    const copy = messages.dataSettingsMessages[locale]
    await settle()
    assert.match(panel.text(), /active\.db.*legacy\.db.*97412345678/)
    assert.ok(panel.button(copy.openDirectory))

    for (const mode of ['hideUid', 'anonymous']) {
      panel.privacy.value = mode
      await settle()
      const expected = copy.databasePrivate.replace('{mode}', labels[mode]).replace('{normal}', labels.normal)
      assert.equal(panel.facts()[0].text, expected, `${locale}/${mode}`)
      assert.doesNotMatch(panel.dom(), /active\.db|legacy\.db|97412345678/)
      assert.equal(panel.button(copy.openDirectory), undefined)
      assert.equal(panel.button(copy.copyUid), undefined)
      assert.ok(panel.facts().some(fact => fact.children.some(child => child.text === copy.hidden)))
      assert.equal(panel.text().includes('Private nickname'), mode === 'hideUid')
    }

    panel.privacy.value = 'normal'
    await settle()
    assert.match(panel.text(), /active\.db.*legacy\.db.*97412345678/)
    assert.ok(panel.button(copy.openDirectory))
    panel.unmount()
  }
})

test('account export is scoped and its restore has a dedicated confirmation', async t => {
  const exported = []
  const panel = mountPanel(t, {
    ExportHistoryAccountBackup: async id => { exported.push(id); return true },
    PrepareHistoryRestore: async () => ({...review, accountOnly: true}),
  })
  await settle()
  await panel.button(labels.copyUid).props.onClick()
  assert.deepEqual(panel.calls.at(-1), ['copied', '97412345678'])
  await panel.button(labels.exportAccount).props.onClick()
  assert.deepEqual(exported, [7])
  await panel.button(labels.restore).props.onClick()
  await settle()
  assert.ok(panel.text().includes(labels.accountRestoreWarning))
  assert.ok(panel.button(labels.confirmAccountRestore))
  assert.equal(panel.button(labels.confirmRestore), undefined)
})

test('removal confirms only an active review and reloads once after success', async t => {
  const panel = mountPanel(t)
  await settle()
  await panel.button(labels.restore).props.onClick()
  await settle()
  assert.equal(panel.button(labels.confirmRestore), undefined)
  await panel.button(labels.remove).props.onClick()
  await settle()
  assert.deepEqual(panel.calls, [['load'], ['prepare restore'], ['prepare removal', 7]])
  const confirm = panel.button(labels.confirmRemove).props.onClick
  await panel.button(labels.cancel).props.onClick()
  await confirm()
  assert.deepEqual(panel.calls.at(-1), ['discard', review.ticket])
  await settle()
  await panel.button(labels.remove).props.onClick()
  await settle()
  const confirmAgain = panel.button(labels.confirmRemove).props.onClick
  await Promise.all([confirmAgain(), confirmAgain()])
  assert.deepEqual(panel.calls.slice(3), [
    ['discard', review.ticket], ['prepare removal', 7], ['confirm', review.ticket], ['reload'],
  ])
})

test('a stale confirmation discards its ticket and refreshes the overview', async t => {
  const panel = mountPanel(t, {ConfirmHistoryReview: async () => { throw Error('dataReviewChanged') }})
  await settle()
  await panel.button(labels.remove).props.onClick()
  await settle()
  await panel.button(labels.confirmRemove).props.onClick()
  await settle()
  assert.deepEqual(panel.calls, [['load'], ['prepare removal', 7], ['discard', review.ticket], ['load']])
  assert.ok(panel.text().includes(labels.changed))
  assert.equal(panel.button(labels.confirmRemove), undefined)
})

test('closing Data Settings discards both visible and late reviews', async t => {
  const visible = mountPanel(t)
  await settle()
  await visible.button(labels.remove).props.onClick()
  visible.unmount()
  assert.deepEqual(visible.calls.at(-1), ['discard', review.ticket])

  let resolveRestore
  const late = mountPanel(t, {PrepareHistoryRestore: () => new Promise(resolve => { resolveRestore = resolve })})
  await settle()
  const preparing = late.button(labels.restore).props.onClick()
  late.unmount()
  resolveRestore(review)
  await preparing
  assert.deepEqual(late.calls, [['load'], ['discard', review.ticket]])
})
