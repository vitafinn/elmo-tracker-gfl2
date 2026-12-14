<script setup lang="ts">
import {computed, ref, watch, onBeforeUnmount} from 'vue'
import {StartCaptureOS, StartNewAccountCaptureOS, StopCaptureOS, PrepareCaptureCertificate, InstallCaptureCertificate, FocusCertificatePrompt} from '../../wailsjs/go/handler/App'
import type {util} from '../../wailsjs/go/models'
import {EventsOnce} from '../../wailsjs/runtime/runtime'
import {useImportStore} from '../store/importStore'
import {useCaptureSecurityStore} from '../store/captureSecurityStore'
import ButtonSyncRecords from './ButtonSyncRecords.vue'
import ImportConfirmation from './ImportConfirmation.vue'
import ImportSuccess from './ImportSuccess.vue'
import ImportLog from './ImportLog.vue'
import CaptureSecurity from './CaptureSecurity.vue'

defineProps<{privateView?: boolean}>()
const visible = defineModel({type: Boolean, required: true})
const flow = useImportStore()
const security = useCaptureSecurityStore()
const mode = ref('manual')
const uid = ref('')
const guide = ref<HTMLElement | null>(null)
const active = ref(false)
const starting = ref(false)
const stopping = ref(false)
const error = ref('')
const invalidUid = ref(false)
const certificate = ref<util.CaptureCertificate | null>(null)
const checkingCertificate = ref(false)
const installingCertificate = ref(false)
const captureInProgress = computed(() => active.value || starting.value || stopping.value || !!security.status?.Active)
const setupBusy = computed(() => checkingCertificate.value || installingCertificate.value)
const connectionReady = computed(() => flow.connectionReady && !flow.reconnecting)
const historyLockMessage = computed(() => {
  if (flow.error === 'IMPORT_HISTORY_BUSY') return 'savedConnection.historyBusy'
  if (flow.error === 'IMPORT_HISTORY_UNAVAILABLE') return 'savedConnection.historyUnavailable'
  return ''
})
const steps = ['guide.stepAccount', 'guide.stepHistory', 'guide.stepReview']
const currentStep = computed(() => {
  if (certificate.value || captureInProgress.value || setupBusy.value) return 1
  return connectionReady.value ? 2 : 0
})
const captureLocked = computed(() => captureInProgress.value || setupBusy.value || !!certificate.value || security.busy)
watch(captureLocked, locked => { flow.captureLocked = locked }, {flush: 'sync', immediate: true})

let unsubscribe: (() => void) | undefined
const receivedHistory = ref(false)
let captureCancelled = false
function cleanup() {
  unsubscribe?.()
  unsubscribe = undefined
  receivedHistory.value = false
}

watch([receivedHistory, starting, setupBusy, () => security.busy], ([ready, inStartup, inSetup, inSecurity]) => {
  if (ready && !inStartup && !inSetup && !inSecurity) void reviewCapture()
})

async function reconnect() {
  await stop()
  if (!error.value) flow.reconnect()
}

async function stop() {
  if (stopping.value) return
  captureCancelled = true
  cleanup()
  stopping.value = true
  try {
    await StopCaptureOS()
    error.value = ''
    active.value = false
    if (security.status) security.status.Active = false
    if (!flow.busy) flow.forgetConnection()
  } catch (err) {
    active.value = true
    error.value = String(err)
  } finally {
    stopping.value = false
    void security.refresh()
  }
}

async function reviewCapture() {
  if (captureCancelled || !receivedHistory.value) return
  cleanup()
  active.value = false
  if (security.status) security.status.Active = false
  flow.captureReady()
  await flow.prepareReview()
  if (flow.confirming) flow.addProgress({Stage: 'captureReady'})
  if (flow.reviewError === 'CAPTURE_PROXY_RECOVERY_FAILED') {
    active.value = true
    error.value = flow.reviewError
    flow.reviewError = ''
  }
  void security.refresh()
}

async function beginCapture() {
  captureCancelled = false
  starting.value = true
  certificate.value = null
  flow.captured = false
  flow.connectionReady = false
  flow.entries = []
  flow.addProgress({Stage: 'captureStarted'})
  cleanup()
  unsubscribe = EventsOnce('captureSuccess', () => {
    if (captureCancelled || !visible.value || !flow.visible || stopping.value || security.busy) return
    receivedHistory.value = true
  })
  try {
    const connect = flow.newAccount ? StartNewAccountCaptureOS : StartCaptureOS
    await connect(mode.value === 'manual' ? uid.value.trim() : mode.value)
    active.value = true
    if (captureCancelled || !visible.value || !flow.visible) {
      starting.value = false
      await stop()
    }
  } catch (err) {
    cleanup()
    error.value = String(err)
    if (error.value === 'CAPTURE_PROXY_RECOVERY_FAILED') await security.refresh()
  } finally {
    starting.value = false
    if (!receivedHistory.value) void security.refresh()
  }
}

async function start() {
  if (flow.reviewBlocked) return
  invalidUid.value = mode.value === 'manual' && !/^[1-9]\d*$/.test(uid.value.trim())
  if (invalidUid.value) return
  checkingCertificate.value = true
  error.value = ''
  try {
    const details = await PrepareCaptureCertificate()
    if (!visible.value || !flow.visible) return
    if (details.Trusted) await beginCapture()
    else certificate.value = details
  } catch (err) {
    error.value = String(err)
  } finally {
    checkingCertificate.value = false
    void security.refresh()
  }
}

async function installCertificate() {
  if (!certificate.value || installingCertificate.value || security.busy) return
  installingCertificate.value = true
  error.value = ''
  try {
    await InstallCaptureCertificate(certificate.value.Thumbprint)
  } catch (err) {
    error.value = String(err)
    return
  } finally {
    installingCertificate.value = false
    void security.refresh()
  }
  if (visible.value && flow.visible && certificate.value) await beginCapture()
}

function setCleanup(event: Event) {
  security.setRemoveAfterImport((event.target as HTMLInputElement).checked)
}

function backFromCertificate() {
  certificate.value = null
  error.value = ''
}

function removed() {
  active.value = false
  if (security.status) security.status.Active = false
  cleanup()
  flow.forgetConnection()
}

async function beforeClose(done: () => void) {
  if (security.busy || flow.busy || starting.value || stopping.value || setupBusy.value) return
  cleanup()
  if (captureInProgress.value || flow.confirming || flow.preparing) await stop()
  if (captureInProgress.value) return
  backFromCertificate()
  flow.dismissSuccess()
  flow.dismissReview()
  done()
}

watch(() => flow.visible, open => {
  if (open) void security.refresh()
  else {
    captureCancelled = true
    cleanup()
    certificate.value = null
    if ((captureInProgress.value || flow.preparing) && !starting.value && !stopping.value) void stop()
  }
}, {flush: 'sync'})
watch([visible, captureInProgress, currentStep, () => flow.confirming, () => flow.busy, () => flow.successVisible], () => {
  guide.value?.parentElement?.scrollTo({top: 0})
}, {flush: 'post'})
onBeforeUnmount(() => {
  captureCancelled = true
  cleanup()
  if (captureInProgress.value || flow.captured || flow.preparing) void stop()
  flow.dismissSuccess()
  flow.dismissReview()
  flow.captureLocked = false
})
</script>

<template>
  <el-dialog v-model="visible" class="import-dialog pull-history-dialog" modal-class="pull-history-overlay"
    width="680" align-center append-to-body :title="$t(flow.confirming && flow.canConfirm ? 'importReview.title' : 'guide.import')"
    :close-on-click-modal="false" :before-close="beforeClose">
    <div ref="guide" class="import-guide">
      <ol v-if="!flow.busy && !flow.preparing && !flow.confirming && !flow.successVisible && (!connectionReady || flow.captured)" class="import-steps" :aria-label="$t('guide.import')">
        <li v-for="(step, index) in steps" :key="step" :aria-current="currentStep === index ? 'step' : undefined">
          <span aria-hidden="true">{{ index + 1 }}</span> {{ $t(step) }}
        </li>
      </ol>
      <p v-if="!connectionReady && currentStep === 0 && !flow.busy && !flow.preparing">{{ $t('guide.intro') }}</p>
      <p v-if="flow.cancelled" role="status">{{ $t('savedConnection.cancelled') }}</p>
      <section v-if="error || flow.error || flow.reviewError" class="guide-error" role="alert">
        <strong>{{ $t(historyLockMessage || (error === 'CAPTURE_PROXY_IN_USE' ? 'savedConnection.proxyInUse' : error === 'CAPTURE_PROXY_RECOVERY_FAILED' ? 'savedConnection.proxyRecovery' : flow.reviewError === 'IMPORT_REVIEW_CHANGED' ? 'importReview.reviewChanged' : flow.reviewError ? 'guide.reviewFailed' : error ? captureInProgress ? 'guide.stopFailed' : 'guide.connectionFailed' : 'guide.failed')) }}</strong>
        <p v-if="!historyLockMessage">{{ $t(flow.reviewError ? 'guide.reviewRecovery' : error ? captureInProgress ? 'guide.stopRecovery' : 'guide.connectionRecovery' : 'guide.recovery') }}</p>
        <details v-if="!privateView"><summary>{{ $t('guide.technical') }}</summary><p class="break-all">{{ error || flow.reviewError || flow.error }}</p></details>
      </section>
      <section v-if="flow.busy" class="guide-step" role="status">
        <h3>{{ flow.result ? $t('syncSuccess.title') : $t('importReview.importing') }}</h3>
        <p v-if="flow.result && !privateView">{{ flow.result }}</p>
        <p v-if="flow.result && security.busy">{{ $t('captureSecurity.removing') }}</p>
        <el-button v-if="!flow.result" :disabled="flow.cancelling" @click="flow.cancelImport()">{{ $t('guide.cancel') }}</el-button>
      </section>
      <ImportSuccess v-else-if="flow.successVisible" :private-view="privateView"/>
      <ImportConfirmation v-else-if="flow.confirming" :reconnect-disabled="security.busy" @reconnect="reconnect" />
      <section v-else-if="flow.preparing" class="guide-step" role="status">
        <h3>{{ $t(flow.captured ? 'guide.connected' : 'importReview.preparing') }}</h3>
        <p v-if="flow.captured">{{ $t('importReview.preparing') }}</p>
      </section>
      <section v-else-if="certificate" class="guide-step certificate-review" aria-live="polite">
        <h3>{{ $t('certificate.title') }}</h3>
        <p>{{ $t('certificate.purpose') }}</p>
        <p class="certificate-permission">{{ $t('certificate.permission') }}</p>
        <div class="certificate-identity"><span>{{ $t('certificate.expectedName') }}</span><strong>{{ certificate.Name }}</strong></div>
        <label class="cleanup-choice"><input type="checkbox" :checked="security.removeAfterImport" :disabled="installingCertificate" @change="setCleanup"><span>{{ $t('captureSecurity.autoRemove') }}</span></label>
        <template v-if="installingCertificate">
          <p role="status"><strong>{{ $t('certificate.waiting') }}</strong></p><p>{{ $t('certificate.hidden') }}</p>
          <button class="action-button" @click="FocusCertificatePrompt()">{{ $t('certificate.showPrompt') }}</button>
        </template>
        <div v-else class="certificate-actions">
          <el-button type="primary" @click="installCertificate">{{ $t('certificate.install') }}</el-button>
          <button class="action-button" @click="backFromCertificate">{{ $t('guide.backToAccount') }}</button>
        </div>
        <details class="certificate-more">
          <summary>{{ $t('certificate.detailsTitle') }}</summary>
          <div class="certificate-detail-group">
            <h4>{{ $t('certificate.warningTitle') }}</h4>
            <p>{{ $t('certificate.warning') }}</p>
          </div>
          <div class="certificate-detail-group">
            <h4>{{ $t('certificate.thumbprint') }}</h4>
            <code class="certificate-thumbprint">{{ certificate.Thumbprint }}</code>
            <p>{{ $t('certificate.compare') }}</p>
          </div>
          <div class="certificate-detail-group">
            <h4>{{ $t('certificate.filesTitle') }}</h4>
            <p>{{ $t('certificate.files') }}</p>
            <code v-if="!privateView && certificate.Directory" class="certificate-path">{{ certificate.Directory }}</code>
            <p v-if="certificate.Legacy">{{ $t('certificate.legacy') }}</p>
          </div>
          <div class="certificate-detail-group">
            <h4>{{ $t('certificate.removalTitle') }}</h4>
            <p>{{ $t('certificate.removal') }}</p>
          </div>
        </details>
      </section>
      <section v-else-if="captureInProgress" class="guide-step">
        <h3 aria-live="polite">{{ $t(stopping ? 'guide.stopping' : starting ? 'importReview.stages.captureStarted' : mode === 'webshop' && !flow.webshopReady ? 'guide.webshopStep' : 'guide.openHistory') }}</h3>
        <template v-if="active && mode === 'webshop' && !flow.webshopReady">
          <p>{{ $t('guide.webshopHelp') }}</p>
        </template>
        <template v-else-if="active">
          <div aria-live="polite">
            <p v-if="mode === 'webshop'">{{ $t('guide.webshopCaptured') }}</p>
            <p>{{ $t(flow.gameReady ? 'guide.historyCaptured' : 'guide.gameStep') }}</p>
          </div>
          <p v-if="!flow.gameReady && !stopping">{{ $t('guide.waiting') }}</p>
        </template>
        <el-button :disabled="starting || security.busy" :loading="stopping" @click="stop()">{{ $t('guide.cancel') }}</el-button>
      </section>
      <section v-else-if="connectionReady || (flow.reviewError && !flow.reconnecting)" class="guide-step">
        <h3 v-if="connectionReady">{{ $t('guide.connected') }}</h3>
        <p v-if="connectionReady && !flow.reviewError">{{ $t('guide.ready') }}</p>
        <div class="guide-actions">
          <ButtonSyncRecords />
          <button class="action-button" :disabled="flow.confirming || security.busy" @click="reconnect">{{ $t('guide.reconnect') }}</button>
        </div>
      </section>
      <section v-else class="guide-step">
        <h3>{{ $t(flow.newAccount && flow.selectedAccountId ? 'importReview.addAccount' : 'guide.identify') }}</h3>
        <p v-if="flow.newAccount && flow.selectedAccountId">{{ $t('importReview.newAccountHelp') }}</p>
        <p v-if="flow.setupReason" role="status">{{ $t(flow.setupReason === 'rejected' ? 'guide.connectionRejected' : 'guide.connectionUnavailable') }}</p>
        <label class="guide-field">{{ $t('guide.method') }}
          <select v-model="mode" :disabled="setupBusy" @change="invalidUid = false">
            <option value="manual">{{ $t('guide.manual') }}</option>
            <option value="webshop">{{ $t('guide.webshop') }}</option>
          </select>
        </label>
        <template v-if="mode === 'manual'">
          <label class="guide-field">{{ $t('guide.uid') }}<input v-model="uid" inputmode="numeric" :disabled="setupBusy" :aria-invalid="invalidUid" aria-describedby="capture-uid-help" :placeholder="$t('guide.uidPlaceholder')" @input="invalidUid = false"></label>
          <p id="capture-uid-help">{{ $t('guide.uidHelp') }}</p>
          <p v-if="invalidUid" role="alert" class="text-red-300">{{ $t('guide.uidInvalid') }}</p>
        </template>
        <p v-else>{{ $t('guide.webshopHelp') }}</p>
        <div class="guide-actions">
          <el-button type="primary" :loading="checkingCertificate" :disabled="flow.reviewBlocked" @click="start">{{ $t('guide.connect') }}</el-button>
        </div>
        <details><summary>{{ $t('guide.connectionDetails') }}</summary><p class="mt-2">{{ $t('savedConnection.temporary') }}</p><p>{{ $t('guide.sameMethod') }}</p></details>
      </section>
      <ImportLog :show-current="flow.busy && !flow.result && flow.hasImportProgress" />
      <CaptureSecurity :private-view="privateView" v-if="!certificate && !flow.confirming && !flow.successVisible" :locked="flow.busy || flow.preparing || flow.confirming || setupBusy || starting || stopping" @removed="removed" />
    </div>
  </el-dialog>
</template>

<style scoped>
.import-steps {display:flex;flex-wrap:wrap;gap:6px 12px;margin:0;padding:0}
.import-steps li {display:flex;align-items:center;gap:6px;padding:4px 8px;border-radius:6px}
.import-steps li[aria-current="step"] {color:var(--ui-text);background:var(--ui-selected);font-weight:650}
.import-steps span {font-variant-numeric:tabular-nums}
.guide-actions,.certificate-actions {display:flex;gap:12px;flex-wrap:wrap}
.certificate-identity {display:grid;gap:8px;padding:16px;margin:14px 0;background:var(--ui-input);border:1px solid var(--ui-border);border-radius:8px;max-width:100%}
.certificate-identity span {color:var(--ui-muted)}
.certificate-thumbprint {display:block;margin:4px 0;padding:8px 12px;border:1px solid var(--ui-border);border-radius:6px;background:var(--ui-input);font-family:monospace;font-size:calc(16px * var(--text-scale));overflow-wrap:anywhere;user-select:text;color:var(--ui-text)}
.certificate-permission {color:var(--ui-muted)}
.cleanup-choice {display:flex;align-items:flex-start;gap:10px;cursor:pointer;line-height:1.5}
.cleanup-choice input {margin-top:5px;width:18px;height:18px;accent-color:var(--ui-action);flex:none}
.certificate-more {width:100%;border-top:1px solid var(--ui-border);padding-top:12px;color:var(--ui-muted)}
.certificate-more summary {color:var(--ui-action);cursor:pointer}
.certificate-detail-group {margin-top:12px}
.certificate-detail-group h4 {margin:0 0 4px;color:var(--ui-text);font-weight:650}
.certificate-detail-group p + code,.certificate-detail-group code + p {display:block;margin-top:4px}
</style>
