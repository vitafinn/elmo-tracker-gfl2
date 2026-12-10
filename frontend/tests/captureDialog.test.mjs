import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import {parse} from '@vue/compiler-sfc'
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
    beforeClose: noop, start: noop, stop: noop, removed: noop, reconnect: noop,
    installCertificate: noop, backFromCertificate: noop,
    visible: true, active: false, starting: false, stopping: false, captureInProgress: false,
    error: '', invalidUid: false, certificate: null, checkingCertificate: false, installingCertificate: false,
    setupBusy: false, hasConnection: Boolean(flow.captured || state.users?.userId),
    connectionReady: Boolean(flow.captured), connecting: false,
    steps: ['guide.stepAccount', 'guide.stepHistory', 'guide.stepReview'],
    currentStep: flow.captured ? 2 : state.captureInProgress || state.certificate ? 1 : 0,
    mode: 'manual', uid: '', ...state, flow: {...defaults, ...flow}
  }, {
    'el-dialog': stub, 'el-button': stub, ImportLog: stub, CaptureSecurity: stub,
    ButtonSyncRecords: {props: {review: Boolean}, render: buttonRender, setup: () => ({flow})}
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
  const stopping = await dialog({...captureState, stopping: true, flow: {webshopReady: true, gameReady: true}})
  assert.match(stopping, /guide\.stopping/)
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

test('saved connection review failure offers a retry and reconnect, and setup offers a way back', async () => {
  const html = await dialog({connectionReady: true, users: {userId: 1}, flow: {reviewError: 'Mock review failed'}})
  assert.match(html, /guide\.savedConnection/)
  assert.match(html, /guide\.reviewRecovery/)
  assert.match(html, /importReview\.title/)
  assert.match(html, /guide\.reconnect/)
  assert.doesNotMatch(html, /guide\.identify/)
  assert.match(await dialog({connecting: true, users: {userId: 1}}), /guide\.useSavedConnection/)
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

test('review shows the account, acknowledgement, back action and explicit confirmation', async () => {
  const template = parse(read('../src/components/ImportConfirmation.vue')).descriptor.template.content
  const flow = {confirming: true, preview: account, acknowledged: false}
  const html = await renderComponent(componentRender(template), {
    flow, t: key => key, mismatch: true, beforeClose: noop, confirm: noop
  }, {'el-dialog': stub})
  assert.match(html, /server\.us/)
  assert.match(html, /12345/)
  assert.match(html, /importReview\.mismatch/)
  assert.match(html, /importReview\.check/)
  assert.match(html, /importReview\.back/)
  assert.match(html, /<button[^>]*disabled[^>]*>importReview\.confirm<\/button>/)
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

function makeStore(prepareImport) {
  const source = ts.transpileModule(read('../src/store/importStore.ts'), {
    compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020}
  }).outputText
  const imports = {pinia: {defineStore}, vue: Vue, '../../wailsjs/go/handler/App': {PrepareImport: prepareImport}}
  const exports = {}
  new Function('require', 'exports', 'localStorage', source)(key => imports[key], exports, {getItem: () => null})
  return exports.useImportStore(createPinia())
}

const account = {Ticket: 'mock-ticket', UID: '12345', Server: 'us', IdentitySource: 'manual'}

test('capture completion does not prepare a second ticket and both review buttons share the guard', async () => {
  assert.doesNotMatch(capture.scriptSetup.content, /PrepareImport|prepareReview/)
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
  assert.equal(flow.currentProgress.stage, 'syncStarted')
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
