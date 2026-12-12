import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import {compileScript, parse} from '@vue/compiler-sfc'
import {compile} from '@vue/compiler-dom'
import * as Vue from 'vue'
import {renderToString} from '@vue/server-renderer'
import {createPinia, defineStore} from 'pinia'
import ts from 'typescript'

const read = path => fs.readFileSync(new URL(path, import.meta.url), 'utf8')
const capture = parse(read('../src/components/CaptureDialog.vue')).descriptor
const componentRender = template => new Function('Vue', compile(template, {mode: 'function', prefixIdentifiers: true}).code)(Vue)

async function renderComponent(render, setup, components = {}) {
  const app = Vue.createSSRApp({render, setup: () => setup})
  app.config.globalProperties.$t = key => key
  for (const [name, component] of Object.entries(components)) app.component(name, component)
  const html = await renderToString(app)
  // Native template contents are inert in WebView2, even if SSR includes them.
  return html.replace(/<template\b[^>]*>[\s\S]*?<\/template>/g, '')
}

const dialogRender = componentRender(capture.template.content)
const buttonRender = componentRender(parse(read('../src/components/ButtonSyncRecords.vue')).descriptor.template.content)
const stub = {render() { return Vue.h('div', this.$slots.default?.()) }}
const noop = () => {}

async function dialog({flow = {}, ...state} = {}) {
  const defaults = {captured: false, busy: false, preparing: false, confirming: false, error: '', result: ''}
  return renderComponent(dialogRender, {
    security: {busy: false, removeAfterImport: true}, users: {}, setCleanup: noop,
    beforeClose: noop, start: noop, stop: noop, removed: noop, reconnect: noop, connectionForgotten: noop,
    forgetting: false, captureLocked: false,
    installCertificate: noop, backFromCertificate: noop,
    visible: true, active: false, starting: false, stopping: false, receivedHistory: false, captureInProgress: false,
    error: '', invalidUid: false, certificate: null, checkingCertificate: false, installingCertificate: false,
    setupBusy: false, connectionReady: Boolean(flow.captured),
    steps: ['guide.stepAccount', 'guide.stepHistory', 'guide.stepReview'],
    currentStep: flow.captured ? 2 : state.captureInProgress || state.certificate ? 1 : 0,
    mode: 'manual', uid: '', ...state, flow: {...defaults, ...flow}
  }, {
    'el-dialog': stub, 'el-button': stub, ImportLog: stub, CaptureSecurity: stub, SavedConnection: stub,
    ButtonSyncRecords: {render: buttonRender, setup: () => ({flow})},
    ImportConfirmation: {render: () => Vue.h('section', 'account-review')}, ImportSuccess: stub
  })
}

test('new import offers a step overview, supported UID methods and the current action', async () => {
  const html = await dialog()
  assert.ok(html.indexOf('guide.intro') < html.indexOf('guide.identify'))
  assert.match(html, /aria-current="step"[^>]*>.*guide\.stepAccount/)
  assert.match(html, /guide\.stepHistory.*guide\.stepReview/)
  assert.match(html, /<input[^>]*inputmode="numeric"[^>]*aria-describedby="capture-uid-help"/)
  assert.match(html, /guide\.uidHelp/)
  assert.match(html, /value="manual"/)
  assert.match(html, /value="webshop"/)
  assert.match(html, /guide\.connect/)
  assert.doesNotMatch(html, /value="(?:cn|hash)"/)
})

test('active capture shows Access Record instructions and an explicit stop action', async () => {
  const html = await dialog({active: true, captureInProgress: true})
  assert.match(html, /guide\.openHistory/)
  assert.match(html, /guide\.gameStep/)
  assert.match(html, /guide\.cancel/)
  assert.doesNotMatch(html, /guide\.identify|importReview\.title/)
})

test('webshop capture waits for the UID, then directs the user to Access Record', async () => {
  const captureState = {active: true, captureInProgress: true, mode: 'webshop'}
  const initial = await dialog(captureState)
  assert.match(initial, /guide\.webshopStep/)
  assert.doesNotMatch(initial, /guide\.gameStep/)
  const identified = await dialog({...captureState, flow: {webshopReady: true}})
  assert.match(identified, /guide\.webshopCaptured/)
  assert.match(identified, /guide\.gameStep/)
  const stopping = await dialog({
    ...captureState, stopping: true, receivedHistory: true, flow: {webshopReady: true, gameReady: true}
  })
  assert.match(stopping, /guide\.finishingConnection/)
  assert.match(stopping, /guide\.historyCaptured/)
  assert.doesNotMatch(stopping, /importReview\.title/)
})

test('completed capture offers review and reconnect', async () => {
  const html = await dialog({flow: {captured: true}})
  assert.match(html, /guide\.connected/)
  assert.match(html, /guide\.ready/)
  assert.match(html, /importReview\.title/)
  assert.match(html, /guide\.reconnect/)
  assert.doesNotMatch(html, /importReview\.confirm/)
})

test('saved connection review failure offers a retry and reconnect', async () => {
  const html = await dialog({connectionReady: true, flow: {reviewError: 'Mock review failed'}})
  assert.match(html, /guide\.savedConnection/)
  assert.match(html, /guide\.reviewRecovery/)
  assert.match(html, /importReview\.title/)
  assert.match(html, /guide\.reconnect/)
  assert.doesNotMatch(html, /guide\.identify/)
})

test('reconnect setup has one connect action even with a saved connection and selected account', async () => {
  const html = await dialog({flow: {reconnecting: true, connectionReady: true, selectedAccountId: 1}})
  assert.match(html, /guide\.identify/)
  assert.match(html, /<div class="guide-actions"><div[^>]*>guide\.connect<\/div><\/div>/)
  assert.doesNotMatch(html, /guide\.useSavedConnection|importReview\.addAccount/)
})

test('certificate review shows the expected identity and allows back before Windows consent', async () => {
  const cert = {Name: 'Elmo Tracker Local Capture CA', Thumbprint: '12345678 ABCDEF00', Trusted: false}
  const review = await dialog({certificate: cert})
  assert.match(review, /Elmo Tracker Local Capture CA/)
  assert.match(review, /12345678 ABCDEF00/)
  assert.match(review, /certificate\.compare/)
  const main = review.replace(/<details[\s\S]*?<\/details>/g, '')
  assert.match(main, /certificate\.permission/)
  assert.match(main, /certificate\.install/)
  assert.match(main, /guide\.backToAccount/)
  assert.match(main, /<input[^>]*checked/)
  assert.doesNotMatch(main, /12345678 ABCDEF00|certificate\.files/)
  assert.doesNotMatch(review, /guide\.identify/)
  const pending = await dialog({certificate: cert, installingCertificate: true})
  assert.match(pending, /certificate\.showPrompt/)
  assert.match(pending, /certificate\.hidden/)
  assert.doesNotMatch(pending, /certificate\.install<|guide\.backToAccount/)
})

test('Windows cleanup keeps the completed import visible while setup actions stay hidden', async () => {
  const html = await dialog({
    security: {busy: true}, flow: {captured: true, busy: true, result: 'Imported 12 records'}
  })
  assert.match(html, /syncSuccess\.title/)
  assert.match(html, /Imported 12 records/)
  assert.match(html, /captureSecurity\.removing/)
  assert.doesNotMatch(html, /sync\.loading|guide\.identify|guide\.reconnect/)
})

test('previous sync result stays above connection instructions', async () => {
  const html = await dialog({flow: {lastResult: 'Imported 12 records', lastSync: 'Today', captured: true}})
  assert.match(html, /syncSuccess\.previous/)
  assert.ok(html.indexOf('Imported 12 records') < html.indexOf('guide.connected'))
})

const reviewTemplate = parse(read('../src/components/ImportConfirmation.vue')).descriptor.template.content

function accountReview(preview, canConfirm) {
  return renderComponent(componentRender(reviewTemplate), {
    flow: {preview, canConfirm, acknowledged: false}, connected: preview.Connected,
    t: key => key, blocker: 'mismatch', switchId: Number(preview.Connected.LocalID), switching: false,
    reconnectDisabled: false, emit: noop, confirm: noop, switchAccount: noop
  })
}

test('a matched review shows the account and requires explicit confirmation', async () => {
  const html = await accountReview(account, true)
  assert.match(html, /server\.us/)
  assert.match(html, /12345/)
  assert.match(html, /importReview\.check/)
  assert.match(html, /guide\.reconnect/)
  assert.doesNotMatch(html, /importReview\.mismatchTitle/)
  assert.match(html, /<button[^>]*disabled[^>]*>importReview\.confirm<\/button>/)
})

test('a mismatched connection shows both accounts and cannot start an import', async () => {
  const mismatch = {...account, Ticket: '', Status: 'mismatch', ConnectionSource: 'sidecar', Connected: {LocalID: '2', UID: '54321', Server: 'us'}}
  const calls = []
  const flow = makeStore(async (source, id) => {
    calls.push([source, id]); return id === 1 ? mismatch : {...account, Selected: mismatch.Connected, Connected: mismatch.Connected}
  })
  await flow.openUpdate(true, 1)
  assert.equal(flow.canConfirm, false)
  flow.acknowledged = true
  assert.equal(flow.beginImport(), undefined)
  const html = await accountReview(flow.preview, false)
  assert.match(html, /role="alert"[^>]*>.*importReview\.mismatchTitle/)
  assert.match(html, /importReview\.viewing.*12345.*savedConnection\.title.*54321/)
  assert.match(html, /savedConnection\.switchTo/)
  assert.match(html, /savedConnection\.connectTo/)
  assert.doesNotMatch(html, /importReview\.confirm|importReview\.check/)
  const unknownAccount = await accountReview({...mismatch, Connected: {...mismatch.Connected, LocalID: ''}}, false)
  assert.doesNotMatch(unknownAccount, /savedConnection\.switchTo/)
  await flow.selectExistingAccount(2)
  assert.deepEqual(calls, [['os', 1], ['os', 2]])
  assert.equal(flow.canConfirm, true)
  assert.equal(flow.acknowledged, false)
  assert.equal(flow.beginImport(), undefined)
})

test('adding another account skips saved connection review and requires a fresh capture', async () => {
  const newPreview = {...account, Status: 'newAccount', Connected: {LocalID: '', UID: '54321', Server: 'us'}}
  let savedCalls = 0
  let freshCalls = 0
  const flow = makeStore(async () => { savedCalls++; return account }, new Map(), async id => {
    assert.equal(id, 1)
    freshCalls++
    return newPreview
  })
  flow.captureReady()
  await flow.openUpdate(true, 1, 'add-account')
  assert.equal(flow.newAccount, true)
  assert.equal(flow.captured, false)
  assert.equal(flow.connectionReady, false)
  assert.equal(flow.preview, null)
  assert.equal(freshCalls, 0)
  assert.equal(savedCalls, 0)
  assert.match(await dialog({flow}), /importReview\.addAccount.*guide\.connect/)
  flow.captureReady()
  await flow.prepareReview()
  assert.equal(savedCalls, 0)
  assert.equal(freshCalls, 1)
  assert.equal(flow.canConfirm, true)
  assert.equal(flow.beginImport(), undefined)
})

test('latest progress remains visible with the console off', async () => {
  const template = parse(read('../src/components/ImportLog.vue')).descriptor.template.content.replace(' as HTMLInputElement', '')
  const currentProgress = {stage: 'pageFetched', pool: 1, page: 2, count: 10, time: '09:00'}
  const flow = {currentProgress, entries: [currentProgress], verbose: false}
  const html = await renderComponent(componentRender(template), {
    showCurrent: true, flow, describe: entry => `importReview.stages.${entry.stage}`
  })
  assert.match(html, /role="status"[^>]*>\s*importReview\.stages\.pageFetched/)
  assert.match(html, /importReview\.verbose/)
  assert.doesNotMatch(html, /<ol|09:00/)
})

function makeStore(prepareImport, storage = new Map(), prepareNew = id => prepareImport('new', id)) {
  const source = ts.transpileModule(read('../src/store/importStore.ts'), {
    compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020}
  }).outputText
  const imports = {pinia: {defineStore}, vue: Vue, '../../wailsjs/go/handler/App': {PrepareImport: prepareImport, PrepareNewAccountImport: prepareNew}}
  const exports = {}
  new Function('require', 'exports', 'localStorage', source)(key => imports[key], exports, {
    getItem: key => storage.get(key) ?? null,
    setItem: (key, value) => storage.set(key, value)
  })
  return exports.useImportStore(createPinia())
}

const identity = {LocalID: '1', UID: '12345', Server: 'us'}
const account = {Ticket: 'mock-ticket', Selected: identity, Connected: identity, Status: 'update', IdentitySource: 'manual'}

function runSetup(descriptor, imports, props = {}) {
  const source = ts.transpileModule(compileScript(descriptor, {id: descriptor.filename}).content, {
    compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020}
  }).outputText
  const exports = {}
  new Function('require', 'exports', source)(key => key === 'vue' ? Vue : imports[key] ?? {}, exports)
  let setup
  const renderer = Vue.createRenderer({
    createComment: () => ({}), insert: noop, remove: noop, parentNode: noop, nextSibling: noop
  })
  const component = exports.default
  const app = renderer.createApp({
    ...component,
    setup(props, context) {
      setup = component.setup(props, context)
      return () => Vue.h(Vue.Comment)
    }
  }, props)
  app.mount({})
  return {setup, unmount: () => app.unmount()}
}

async function startCapture(t, backend = {}) {
  let previews = 0
  let listener
  const flow = makeStore(async () => {
    previews++
    assert.equal(flow.captureLocked, false)
    return {...account, Status: 'newAccount', Selected: null, Connected: {...account.Connected, LocalID: ''}}
  })
  await flow.openUpdate(false)
  const security = Vue.reactive({busy: false, status: {Active: false}, refresh: async () => {}})
  const {setup, unmount} = runSetup(capture, {
    '../../wailsjs/go/handler/App': {
      PrepareCaptureCertificate: async () => ({Trusted: true}), StartCaptureOS: async () => {},
      StartNewAccountCaptureOS: backend.StartCaptureOS ?? (async () => {}), StopCaptureOS: async () => {}, ...backend
    },
    '../../wailsjs/runtime/runtime': {EventsOnce: (_, callback) => {
      listener = callback
      return () => { listener = undefined }
    }},
    '../store/importStore': {useImportStore: () => flow},
    '../store/captureSecurityStore': {useCaptureSecurityStore: () => security}
  }, {modelValue: true, 'onUpdate:modelValue': value => { flow.visible = value }})
  t.after(unmount)
  setup.uid.value = '12345'
  const started = setup.start()
  await Vue.nextTick()
  return {flow, setup, security, started, previews: () => previews, receive: () => listener?.()}
}

const settle = () => new Promise(resolve => setImmediate(resolve))

test('footer loads immediately and ignores stale account and refresh responses', async t => {
  const footer = parse(read('../src/components/AppFooter.vue')).descriptor
  const users = Vue.reactive({initialized: true, userId: 1, userList: [{id: 1}, {id: 2}], historyCheckRevision: 0})
  const pending = []
  const {setup, unmount} = runSetup(footer, {
    '../../wailsjs/go/handler/App': {GetHistoryCheck: id => new Promise((resolve, reject) => pending.push({id, resolve, reject}))},
    'vue-i18n': {useI18n: () => ({locale: Vue.ref('en'), t: (key, args) => args?.result ?? key})},
    '../store/importStore': {useImportStore: () => ({})},
    '../store/userStore': {useUserStore: () => users}
  })
  t.after(unmount)
  assert.deepEqual(pending.map(request => request.id), [1])
  users.userId = 2
  pending[1].resolve({checkedAt: 1000, addedCount: 2})
  await settle()
  assert.equal(setup.check.value.addedCount, 2)
  pending[0].resolve({checkedAt: 1000, addedCount: 4})
  await settle()
  assert.equal(setup.check.value.addedCount, 2)

  users.historyCheckRevision++
  assert.equal(setup.check.value.addedCount, 2)
  users.historyCheckRevision++
  pending[3].resolve({checkedAt: 2000, addedCount: 0})
  pending[2].reject(new Error('stale request failed'))
  await settle()
  assert.equal(setup.checkLabel.value, 'historyStatus.noNewPulls')
  users.userId = 1
  assert.equal(setup.check.value, null)
  pending[4].resolve(null)
  await settle()
  assert.equal(setup.checkLabel.value, '')
  assert.deepEqual(pending.map(request => request.id), [1, 2, 2, 2, 1])
})

test('early capture success waits for startup, stop and setup locks before opening one review', async t => {
  let finishStart, finishStop
  const capture = await startCapture(t, {
    StartCaptureOS: () => new Promise(resolve => { finishStart = resolve }),
    StopCaptureOS: () => new Promise(resolve => { finishStop = resolve })
  })
  const {flow, setup, security} = capture
  flow.addProgress({Stage: 'gameCaptured'})
  capture.receive()
  assert.equal(finishStop, undefined)
  assert.equal(capture.previews(), 0)
  finishStart()
  await settle()
  assert.equal(setup.stopping.value, true)
  assert.equal(capture.previews(), 0)
  security.busy = true
  finishStop()
  await capture.started
  await settle()
  assert.equal(setup.setupBusy.value, false)
  assert.equal(capture.previews(), 0)
  security.busy = false
  await settle()
  assert.equal(capture.previews(), 1)
  assert.equal(flow.confirming, true)
  assert.equal(flow.acknowledged, false)
  assert.deepEqual(flow.entries.map(entry => entry.stage), ['captureStarted', 'gameCaptured', 'captureReady'])

  let imports = 0
  let historyRefreshes = 0
  const confirmation = parse(read('../src/components/ImportConfirmation.vue')).descriptor
  const review = runSetup(confirmation, {
    '../../wailsjs/go/handler/App': {ConfirmImport: async (ticket, uid) => {
      assert.deepEqual([ticket, uid], [account.Ticket, account.Connected.UID])
      imports++
      assert.equal(flow.hasImportProgress, false)
      assert.equal(flow.currentProgress.stage, 'captureReady')
      flow.addProgress({Stage: 'syncStarted'})
      assert.equal(flow.hasImportProgress, true)
      flow.addProgress({Stage: 'syncDone'})
      return {DiffList: []}
    }},
    'vue-i18n': {useI18n: () => ({t: key => key})},
    '../store/importStore': {useImportStore: () => flow},
    '../store/captureSecurityStore': {useCaptureSecurityStore: () => security},
    '../store/userStore': {useUserStore: () => ({userList: [], updateUserList: noop, historyCheckCommitted: () => { historyRefreshes++ }})},
    '../store/poolStore': {usePoolStore: () => ({updatePoolInfo: noop})}
  }, {reconnectDisabled: false})
  t.after(review.unmount)
  await review.setup.confirm()
  assert.equal(imports, 0)
  flow.acknowledged = true
  await settle()
  assert.equal(imports, 0)
  await review.setup.confirm()
  assert.equal(imports, 1)
  assert.equal(historyRefreshes, 1)
  assert.equal(flow.successVisible, true)
  assert.equal(flow.lastImportEmpty, true)
  assert.equal(flow.lastResult, 'guide.noNewRecords')
  const success = parse(read('../src/components/ImportSuccess.vue')).descriptor
  const html = await renderComponent(componentRender(success.template.content), {flow, security, view: noop, settings: noop})
  assert.match(html, /syncSuccess\.upToDate/)
  assert.match(html, /syncSuccess\.view/)
  assert.deepEqual(flow.entries.map(entry => entry.stage), ['captureStarted', 'gameCaptured', 'captureReady', 'syncStarted', 'syncDone'])
})

for (const action of ['cancel', 'close', 'hide']) {
  test(`${action} during capture prevents automatic review`, async t => {
    let finishStop
    const capture = await startCapture(t, {StopCaptureOS: () => new Promise(resolve => { finishStop = resolve })})
    await capture.started
    if (action === 'hide') capture.receive()
    const stop = action === 'cancel' ? capture.setup.stop() : action === 'close'
      ? capture.setup.beforeClose(() => { capture.flow.visible = false })
      : (capture.flow.visible = false)
    capture.receive()
    finishStop()
    await stop
    await settle()
    assert.equal(capture.flow.captured, false)
    assert.equal(capture.previews(), 0)
  })
}

test('capture stop failure retains manual recovery and skips automatic preview after retry', async t => {
  let attempts = 0
  const capture = await startCapture(t, {StopCaptureOS: async () => {
    if (++attempts === 1) throw new Error('Stop failed')
  }})
  await capture.started
  capture.receive()
  await settle()
  assert.match(capture.setup.error.value, /Stop failed/)
  assert.equal(capture.flow.captureLocked, true)
  assert.equal(capture.previews(), 0)
  await capture.setup.stop()
  await settle()
  assert.equal(capture.flow.captured, true)
  assert.equal(capture.previews(), 0)
  await capture.flow.prepareReview()
  assert.equal(capture.previews(), 1)
})

test('startup failure after an early capture event still skips automatic preview', async t => {
  let rejectStart
  const capture = await startCapture(t, {StartCaptureOS: () => new Promise((_, reject) => { rejectStart = reject })})
  capture.receive()
  rejectStart(new Error('Start failed'))
  await capture.started
  await settle()
  assert.match(capture.setup.error.value, /Start failed/)
  assert.equal(capture.flow.captured, false)
  assert.equal(capture.previews(), 0)
})

test('manual and automatic review use the single preview guard', async () => {
  let calls = 0
  let resolve
  const flow = makeStore(source => {
    assert.equal(source, 'os')
    calls++
    return new Promise(done => { resolve = done })
  })
  flow.captureLocked = true
  await flow.prepareReview()
  assert.equal(calls, 0)
  flow.captureLocked = false
  flow.captured = true
  const request = flow.prepareReview()
  await flow.prepareReview()
  assert.equal(calls, 1)
  assert.equal(flow.beginImport(), undefined)
  resolve(account)
  await request
  await flow.prepareReview()
  assert.equal(calls, 1)
  assert.equal(flow.confirming, true)
  assert.equal(flow.beginImport(), undefined)
  flow.acknowledged = true
  assert.deepEqual(flow.beginImport(), account)
  assert.equal(flow.preview, null)
  assert.equal(flow.confirming, false)
  assert.equal(flow.currentProgress, undefined)
  assert.equal(flow.beginImport(), undefined)
})

for (const attempt of ['resolve', 'reject']) {
  test(`closing the guide ignores a stale review ${attempt} and keeps the single request lock`, async () => {
    let settle
    let calls = 0
    const flow = makeStore(() => {
      calls++
      if (calls > 1) return Promise.resolve(account)
      return new Promise((resolve, reject) => { settle = attempt === 'resolve' ? resolve : reject })
    })
    const request = flow.prepareReview()
    flow.visible = false
    assert.equal(flow.preparing, true)
    await flow.prepareReview()
    assert.equal(calls, 1)
    settle(account)
    await request
    assert.equal(flow.visible, false)
    assert.equal(flow.confirming, false)
    assert.equal(flow.preview, null)
    assert.equal(flow.reviewError, '')
    await flow.prepareReview()
    assert.equal(flow.confirming, true)
    assert.equal(calls, 2)
  })
}

test('review retry clears failure and going back clears the ticket and acknowledgement', async () => {
  let calls = 0
  const flow = makeStore(async () => {
    if (++calls === 1) throw new Error('Test connection failed')
    return account
  })
  await flow.prepareReview()
  assert.match(flow.reviewError, /Test connection failed/)
  await flow.prepareReview()
  flow.acknowledged = true
  flow.dismissReview()
  assert.equal(flow.beginImport(), undefined)
  assert.equal(flow.reviewError, '')
  assert.equal(flow.preview, null)
  assert.equal(flow.acknowledged, false)
  assert.equal(flow.visible, true)
})

test('first run clears stale errors and opens setup without asking for a connection', async () => {
  const flow = makeStore(() => assert.fail('first run must skip PrepareImport'))
  flow.reviewError = 'stale review error'
  flow.error = 'stale import error'
  await flow.openUpdate(false)
  assert.equal(flow.confirming, false)
  assert.equal(flow.error, '')
  assert.equal(flow.reviewError, '')
  const html = await dialog({flow})
  assert.match(html, /guide\.identify/)
  assert.doesNotMatch(html, /guide\.connectionUnavailable|guide\.reviewFailed|guide\.failed/)
})

test('existing history without a usable connection goes to setup with a reason', async () => {
  const flow = makeStore(async () => { throw 'IMPORT_CONNECTION_UNAVAILABLE' })
  await flow.openUpdate(true)
  assert.equal(flow.connectionReady, false)
  assert.equal(flow.confirming, false)
  const html = await dialog({flow})
  assert.match(html, /guide\.identify/)
  assert.match(html, /guide\.connectionUnavailable/)
  assert.doesNotMatch(html, /guide\.reviewFailed|guide\.useSavedConnection/)
})

test('reusable connection opens review directly and explicit reconnect discards its ticket', async () => {
  let calls = 0
  const flow = makeStore(async () => { calls++; return account })
  await flow.openUpdate(true)
  assert.deepEqual(flow.preview, account)
  assert.equal(flow.beginImport(), undefined)
  assert.match(await dialog({flow, connectionReady: true}), /account-review/)
  flow.reconnect()
  assert.equal(calls, 1)
  assert.equal(flow.preview, null)
  assert.equal(flow.beginImport(), undefined)
  assert.match(await dialog({flow}), /guide\.identify.*>guide\.connect</)
  flow.visible = false
  await flow.openUpdate(true)
  assert.equal(calls, 2)
  assert.deepEqual(flow.preview, account)
  assert.equal(flow.beginImport(), undefined)
})

test('only the exact Wails credential rejection opens reconnection setup', async () => {
  let calls = 0
  const flow = makeStore(async () => { calls++; return account })
  await flow.openUpdate(true)
  flow.acknowledged = true
  assert.ok(flow.beginImport())
  flow.failImport('history request rejected (code 401)')
  assert.match(flow.error, /code 401/)
  assert.equal(flow.connectionReady, true)
  await flow.prepareReview()
  flow.acknowledged = true
  assert.ok(flow.beginImport())
  flow.failImport('IMPORT_CREDENTIALS_REJECTED')
  assert.equal(flow.error, '')
  assert.equal(flow.connectionReady, false)
  assert.equal(flow.busy, false)
  assert.match(await dialog({flow}), /guide\.identify.*guide\.connectionRejected/)
  flow.visible = false
  await flow.openUpdate(true)
  assert.equal(calls, 2)
  flow.captureReady()
  await flow.prepareReview()
  assert.equal(flow.confirming, true)
  assert.equal(flow.setupReason, '')
})

test('a fresh capture is available for review without saved account history', async () => {
  const flow = makeStore(async () => account)
  flow.captureReady()
  await flow.openUpdate(false)
  assert.equal(flow.confirming, true)
  assert.deepEqual(flow.preview, account)
})

test('detailed log defaults on, preserves explicit choices across reload and is visible in clean setup', async () => {
  const storage = new Map()
  const reload = () => makeStore(noop, storage)
  const flow = reload()
  assert.equal(flow.verbose, true)
  flow.setVerbose(false)
  assert.equal(reload().verbose, false)
  flow.setVerbose(true)
  assert.equal(reload().verbose, true)
  const template = parse(read('../src/components/ImportLog.vue')).descriptor.template.content.replace(' as HTMLInputElement', '')
  const html = await renderComponent(componentRender(template), {showCurrent: false, flow})
  assert.match(html, /<input[^>]*checked/)
  assert.match(html, /importReview\.verbose/)
  assert.doesNotMatch(html, /<ol/)
})

test('header is the sole update entry point and the dialog owns the scroll boundary', () => {
  const header = parse(read('../src/components/AppHeader.vue')).descriptor.template.content
  assert.equal((header.match(/openUpdate\(/g) || []).length, 1)
  assert.match(header, /primary-action[^>]*openUpdate/)
  for (const file of ['AppFooter', 'PoolMain']) {
    const template = parse(read('../src/components/' + file + '.vue')).descriptor.template.content
    assert.doesNotMatch(template, /openUpdate|flow\.visible|ButtonSyncRecords/)
  }
  assert.match(capture.template.content, /modal-class="pull-history-overlay"\s+width="680" align-center append-to-body/)
  const css = read('../src/appearance.css')
  assert.match(css, /pull-history-overlay \.el-overlay-dialog \{overflow:hidden/)
  assert.match(css, /\.el-dialog\.import-dialog \{display:flex;flex-direction:column;max-height:calc\(100dvh/)
  assert.match(css, /\.import-dialog > \.el-dialog__body \{[^}]*overflow-y:auto/)
  for (const file of ['CharacterDetails', 'ButtonColorPalette', 'HelpDialog']) {
    const template = parse(read('../src/components/' + file + '.vue')).descriptor.template.content
    assert.match(template, /modal-class="app-dialog-overlay" align-center append-to-body/)
  }
})
