import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {compileScript, parse} from '@vue/compiler-sfc'
import * as Vue from 'vue'
import ts from 'typescript'
import {pullReviewMessages} from '../src/i18n/pullReview.ts'
import * as reviewUtils from '../src/utils/pullReview.ts'
import * as targetUtils from '../src/utils/bannerTargets.ts'

const {UNKNOWN_TARGET, UNSELECTED_TARGET, DELETE_TARGET_CHANGE} = targetUtils
const [first, second, gap, fourth, fifth] = ['9007199254740992', '9007199254740993', '9007199254740994', '9007199254740995', '9007199254740996']
const pulls = [first, second, gap, fourth, fifth].map((recordId, index) => ({
  recordId, itemId: 12, name: 'Synthetic reward', timestamp: 1800000000 + (index > 1 ? index : 0),
  eligible: recordId !== gap, outcome: recordId === gap ? 'beforeSelector' : 'unknown',
  targetId: UNKNOWN_TARGET, reviewed: recordId === second,
}))
const ids = results => results.map(pull => pull.recordId)
const settled = () => new Promise(resolve => setImmediate(resolve))

const filename = 'PullTargetReview.vue'
const source = readFileSync(new URL(`../src/components/${filename}`, import.meta.url), 'utf8')
const {descriptor} = parse(source, {filename})
const {outputText} = ts.transpileModule(compileScript(descriptor, {id: 'pull-review-test'}).content, {
  compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020},
})

const messages = pullReviewMessages.en.pullReview
const translate = (key, values = {}) => {
  const message = key.startsWith('pullReview.') ? messages[key.split('.')[1]] : key
  return message.replace(/\{(\w+)\}/g, (_, name) => values[name])
}

function editor(t, {submit, refresh, anchor = pulls[1], results = pulls} = {}) {
  const calls = [], busy = []
  const props = Vue.reactive({userId: 10, poolType: 1, disabled: false, loadFailed: false,
    entry: {banner: {bannerId: 3, options: [{id: 12, name: 'Synthetic target'}], results}, pull: anchor},
    refresh: async (...args) => refresh ? refresh(props, ...args) : true,
  })
  const modules = {
    vue: Vue,
    'vue-i18n': {useI18n: () => ({t: (key, values) => key === 'recordedPulls.itemId' ? key + ' ' + values.id : translate(key, values), locale: Vue.ref('en')})},
    '../../wailsjs/go/handler/App': {ReviewPullTargets: async (...args) => {
      calls.push(args)
      return submit ? submit(...args) : args[3].map(recordId => ({recordId, targetId: args[4], itemId: 12, outcome: 'unknown'}))
    }},
    '../utils/bannerTargets': targetUtils,
    '../utils/pullReview': reviewUtils,
    '../utils/itemHistory': {oddsFor: () => '50/50', outcomeKey: outcome => outcome},
  }
  const exports = {}
  new Function('require', 'exports', outputText)(key => modules[key], exports)
  const owner = Vue.effectScope()
  const state = owner.run(() => exports.default.setup(props, {emit: (event, value) => busy.push([event, value]), expose() {}}))
  t.after(() => owner.stop())
  return {calls, state, props, busy, modules}
}

test('Standard first-match confirmation uses the exact preview, never a batch or a guaranteed pull', async t => {
  const anchor = pulls[1]
  const {state, calls, modules} = editor(t, {anchor, submit: (_u,_type,_banner,ids,targetId) => ids.map(recordId => ({
    ...anchor, recordId, targetId, canConfirmNoGuarantee: targetId === anchor.itemId,
  }))})
  const confirmations = []
  modules['../../wailsjs/go/handler/App'].SetStandardNoGuarantee = async (...args) => confirmations.push(args)
  await settled()
  assert.equal(state.confirmationAction.value, undefined)
  state.target.value = anchor.itemId
  await settled()
  assert.equal(state.confirmationAction.value, 'confirmNoGuarantee')
  state.setBatch(true)
  await settled()
  assert.equal(state.confirmationAction.value, undefined)
  state.setBatch(false)
  await settled()
  await state.save(false, 'confirmNoGuarantee')
  assert.deepEqual(confirmations, [[10, 3, second, anchor.timestamp, 12, true]])
  assert.equal(calls.some(args => args.at(-1) === true), false)
  const saved = {...anchor, targetId: 12, outcome:'win', noGuaranteeConfirmed:true}
  assert.equal(reviewUtils.standardNoGuaranteeAction(1,false,saved,12),'clearNoGuarantee')
  assert.equal(reviewUtils.standardNoGuaranteeAction(6,false,saved,12),undefined)
  assert.equal(reviewUtils.standardNoGuaranteeAction(1,false,{...saved,noGuaranteeConfirmed:false,canConfirmNoGuarantee:true,outcome:'guaranteed'},12),undefined)
  assert.equal(reviewUtils.standardNoGuaranteeAction(1,false,saved,13),undefined)
})

test('batch stays in the consecutive eligible run containing the opened pull', async t => {
  const {state, calls} = editor(t)
  await settled()
  assert.deepEqual(ids(state.selected.value), [second])
  assert.deepEqual(calls, [[10, 1, 3, [second], UNKNOWN_TARGET, false]])
  for (const [index, order] of [[0, 1], [1, 2]]) {
    assert.ok(state.pullLabel(pulls[index]).endsWith(messages.ordered.replace(/^.*\{pull\}/, '').replace('{order}', order)))
  }
  state.setBatch(true)
  assert.deepEqual(ids(state.startOptions.value), [first])
  assert.deepEqual(ids(state.endOptions.value), [second])
  assert.deepEqual(ids(state.selected.value), [first, second])
  assert.equal(state.overwritten.value, 1)
  const range = (anchor, start, end) => ids(reviewUtils.reviewRange(pulls, anchor, true, start, end))
  assert.deepEqual(range(first, first, second), [first, second])
  assert.deepEqual(range(second, first, fifth), [])
  assert.deepEqual(range(second, fourth, fifth), [])
  assert.deepEqual(range(second, first, first), [])
  assert.deepEqual(range(gap, first, second), [])
  assert.deepEqual(range(fourth, fourth, '04'), [])
  assert.deepEqual(range(fourth, fourth, fifth), [fourth, fifth])
  const run = [pulls[0], pulls[1], pulls[3]]
  assert.deepEqual(ids(reviewUtils.reviewRange(run, second, true, first, fourth)), [first, second, fourth])
  assert.deepEqual(ids(reviewUtils.reviewRange(run, second, true, second, fourth)), [second, fourth])
  assert.deepEqual(reviewUtils.reviewRange(run, second, true, second, second), [])
  assert.deepEqual(reviewUtils.reviewBounds([pulls[1], pulls[2]], second).starts, [])
})

test('batch controls mount only while open and an immediate collapse invalidates the batch preview', async t => {
  const {modules, props, calls} = editor(t)
  await settled()
  calls.length = 0
  const node = (tag, text = '') => ({tag, text, props: {}, children: [], focus() {}})
  const remove = child => {
    const siblings = child.parent?.children
    if (siblings) siblings.splice(siblings.indexOf(child), 1)
    child.parent = null
  }
  const renderer = Vue.createRenderer({
    createElement: node, createText: text => node('#text', text), createComment: text => node('#comment', text),
    setText: (element, text) => { element.text = text },
    setElementText: (element, text) => { element.text = text },
    patchProp: (element, key, _old, value) => { element.props[key] = value; if (key === 'open') element.open = value },
    insert: (child, parent, anchor) => {
      remove(child)
      child.parent = parent
      parent.children.splice(anchor ? parent.children.indexOf(anchor) : parent.children.length, 0, child)
    },
    remove, parentNode: child => child.parent,
    nextSibling: child => child.parent?.children[child.parent.children.indexOf(child) + 1],
  })
  const compiled = compileScript(descriptor, {id: 'pull-review-render', inlineTemplate: true})
  const {outputText: js} = ts.transpileModule(compiled.content, {
    compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020},
  })
  const exports = {}
  new Function('require', 'exports', js)(key => key === 'vue' ? {...Vue, vModelSelect: {}} : modules[key], exports)
  const root = node('root')
  const app = renderer.createApp(exports.default, props)
  app.mount(root)
  t.after(() => app.unmount())
  await settled()
  const find = (tag, parent = root) => parent.children.flatMap(child => [ ...(child.tag === tag ? [child] : []), ...find(tag, child)])
  const disclosure = find('details')[0]
  assert.equal(disclosure.open, false)
  assert.equal(find('select').length, 1)
  assert.deepEqual(find('legend').map(element => element.text), [messages.question])
  assert.equal(find('summary', disclosure)[0].text, messages.batch)
  disclosure.open = true
  disclosure.props.onToggle({currentTarget: disclosure})
  await settled()
  assert.equal(find('select').length, 3)
  assert.equal(calls.length, 1)
  find('form')[0].props.onSubmit({preventDefault() {}})
  await settled()
  assert.deepEqual(calls.at(-1), [10, 1, 3, [first, second], UNKNOWN_TARGET, false])
  assert.equal(find('li').length, 2)
  disclosure.open = false
  find('button').find(button => button.text === messages.save).props.onClick()
  await settled()
  assert.equal(find('select').length, 1)
  assert.deepEqual(calls.at(-1), [10, 1, 3, [second], UNKNOWN_TARGET, false])
  assert.equal(calls.some(call => call[5]), false)
})

test('only a matching preview can be saved, and reset applies only to the opened pull', async t => {
  const {state, calls} = editor(t)
  await settled()
  assert.equal(state.targetLabel(UNKNOWN_TARGET), messages.unknown)
  assert.equal(state.targetLabel(UNSELECTED_TARGET), messages.unselected)
  assert.equal(state.targetLabel(12), 'Synthetic target')
  assert.equal(state.targetLabel(99), 'recordedPulls.itemId 99')
  state.setBatch(true)
  state.target.value = 99
  await state.calculate()
  await state.save()
  assert.equal(calls.length, 1)
  state.target.value = UNSELECTED_TARGET
  await state.calculate()
  assert.deepEqual(calls.at(-1), [10, 1, 3, [first, second], UNSELECTED_TARGET, false])
  state.target.value = 12
  await state.save()
  assert.equal(calls.length, 2)
  await state.calculate()
  await state.save()
  assert.deepEqual(calls.slice(-2), [false, true].map(save => [10, 1, 3, [first, second], 12, save]))
  state.editAgain()
  state.setBatch(true)
  state.target.value = DELETE_TARGET_CHANGE
  assert.equal(state.batch.value, false)
  await settled()
  await state.save()
  assert.deepEqual(calls.slice(-2), [false, true].map(save => [10, 1, 3, [second], DELETE_TARGET_CHANGE, save]))
})

test('save failure permits a new preview and refresh failure retries only the refresh', async t => {
  let failSave = true, refreshCount = 0
  const {state, props, busy, calls} = editor(t, {
    submit: async (_account, _pool, _banner, recordIds, targetId, save) => {
      if (save && failSave) throw Error('synthetic save failure')
      return recordIds.map(recordId => ({recordId, targetId}))
    },
    refresh: async props => {
      props.disabled = true
      await Vue.nextTick()
      props.loadFailed = ++refreshCount === 1
      if (props.loadFailed) return false
      props.entry = {...props.entry, pull: {...props.entry.pull, targetId: 12}}
      props.disabled = false
      return true
    },
  })
  await settled()
  state.target.value = 12
  await settled()
  await state.save()
  assert.equal(state.feedback.value, 'saveFailed')
  assert.equal(state.preview.value, undefined)
  assert.deepEqual(busy.slice(-2), [['busy', true], ['busy', false]])
  failSave = false
  await state.calculate()
  await state.save()
  assert.equal(state.feedback.value, 'refreshFailed')
  assert.equal(state.saving.value, false)
  assert.equal(props.disabled, true)
  const count = calls.length
  await state.save(true)
  assert.equal(calls.length, count)
  assert.equal(state.feedback.value, 'saved')
  assert.equal(state.target.value, 12)
  assert.deepEqual(busy.slice(-2), [['busy', true], ['busy', false]])
})

test('stale previews and responses for the wrong record cannot save across an account change', async t => {
  const pending = []
  const {state, props, calls, busy} = editor(t, {
    submit: (...args) => new Promise(resolve => pending.push({args, resolve})),
    refresh: () => assert.fail('stale save must not refresh another account'),
  })
  props.userId = 20
  await settled()
  pending[0].resolve([{recordId: second}])
  await settled()
  assert.equal(state.preview.value, undefined)
  pending[1].resolve([{recordId: first}])
  await settled()
  assert.equal(state.feedback.value, 'previewFailed')
  await state.save()
  assert.equal(calls.length, 2)
  const retry = state.calculate()
  pending[2].resolve([{recordId: second}])
  await retry
  const save = state.save()
  props.userId = 30
  pending[3].resolve([{recordId: second}])
  await save
  assert.deepEqual(calls[3], [20, 1, 3, [second], UNKNOWN_TARGET, true])
  assert.equal(state.feedback.value, '')
  assert.deepEqual(busy, [['busy', true], ['busy', false]])
})
