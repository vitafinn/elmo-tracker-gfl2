import {defineStore} from 'pinia'
import {computed, ref, watch} from 'vue'
import {DismissImportReceipt, GetImportPullPage, PrepareImport, PrepareNewAccountImport, StopCaptureOS} from '../../wailsjs/go/handler/App'
import type {handler} from '../../wailsjs/go/models'
import {useUserStore} from './userStore'

function releaseReceipt(ticket: string) {
  if (ticket) void DismissImportReceipt(ticket).catch(() => undefined)
}

export const useImportStore = defineStore('import', () => {
  const users = useUserStore()
  const visible = ref(false)
  const busy = ref(false)
  const cancelling = ref(false)
  const cancelled = ref(false)
  const captureLocked = ref(false)
  const captured = ref(false)
  const connectionReady = ref(false)
  const reconnecting = ref(false)
  const newAccount = ref(false)
  const selectedAccountId = ref(0)
  const setupReason = ref<'missing' | 'rejected' | ''>('')
  const webshopReady = ref(false)
  const gameReady = ref(false)
  const error = ref('')
  const reviewError = ref('')
  const refreshError = ref('')
  const result = ref('')
  const successVisible = ref(false)
  const importSuccess = ref<handler.ImportSuccessResult | null>(null)
  const newPullsExpanded = ref(false)
  const newPullPage = ref<(Pick<handler.ImportPullPage, 'Rows' | 'HasMore'> & {index: number}) | null>(null)
  const newPullsLoading = ref(false)
  const failedPage = ref<number | null>(null)
  let pageRevision = 0

  function clearNewPulls() {
    pageRevision++
    newPullPage.value = null
    newPullsLoading.value = false
    failedPage.value = null
  }

  function dismissSuccess() {
    const ticket = importSuccess.value?.Receipt
    importSuccess.value = null
    successVisible.value = false
    newPullsExpanded.value = false
    clearNewPulls()
    result.value = ''
    refreshError.value = ''
    if (ticket) releaseReceipt(ticket)
  }

  function showSuccess(success: handler.ImportSuccessResult, accountId: number | undefined) {
    if (!visible.value || users.userId !== accountId) {
      releaseReceipt(success.Receipt)
      dismissSuccess()
      return
    }
    importSuccess.value = success
    successVisible.value = true
  }

  async function loadNewPulls(page: number) {
    const ticket = importSuccess.value?.Receipt
    if (!ticket || !newPullsExpanded.value || newPullsLoading.value) return
    const request = ++pageRevision
    failedPage.value = null
    newPullsLoading.value = true
    try {
      const data = await GetImportPullPage(ticket, page)
      if (request === pageRevision) newPullPage.value = {...data, index: page}
    } catch {
      if (request === pageRevision) failedPage.value = page
    } finally {
      if (request === pageRevision) newPullsLoading.value = false
    }
  }

  function toggleNewPulls() {
    newPullsExpanded.value = !newPullsExpanded.value
    if (newPullsExpanded.value) void loadNewPulls(0)
    else clearNewPulls()
  }

  watch(() => users.userId, () => {
    if (successVisible.value) dismissSuccess()
  }, {flush: 'sync'})
  const preview = ref<handler.ImportPreview | null>(null)
  const confirming = ref(false)
  const preparing = ref(false)
  const acknowledged = ref(false)
  const canConfirm = computed(() => Boolean(preview.value?.Connected && preview.value.Ticket
    && ['update', 'newAccount'].includes(preview.value.Status)))
  const reviewBlocked = computed(() => busy.value || preparing.value || confirming.value || captureLocked.value)
  let reviewRevision = 0

  function dismissReview() {
    reviewRevision++
    confirming.value = false
    acknowledged.value = false
    preview.value = null
  }

  watch(visible, open => {
    if (!open) {
      dismissReview()
      dismissSuccess()
    }
  }, {flush: 'sync'})

  function reconnect() {
    dismissReview()
    reviewError.value = ''
    error.value = ''
    reconnecting.value = true
  }

  function requireConnection(reason: 'missing' | 'rejected' | '') {
    reconnect()
    connectionReady.value = false
    captured.value = false
    setupReason.value = reason
  }

  function forgetConnection() {
    requireConnection('')
    webshopReady.value = false
    gameReady.value = false
    entries.value = []
  }

  function captureReady() {
    captured.value = true
    connectionReady.value = true
    reconnecting.value = false
    setupReason.value = ''
  }

  async function selectExistingAccount(id: number) {
    if (!visible.value || busy.value || captureLocked.value) return
    dismissReview()
    selectedAccountId.value = id
    newAccount.value = false
    await prepareReview()
  }

  async function openUpdate(hasSavedHistory: boolean, accountId = 0, intent: 'update' | 'add-account' = 'update') {
    if (visible.value || reviewBlocked.value) return
    const addingAccount = intent === 'add-account'
    selectedAccountId.value = accountId
    newAccount.value = addingAccount || !hasSavedHistory
    visible.value = true
    cancelled.value = false
    reconnecting.value = false
    entries.value = []
    if (addingAccount || !captured.value) {
      requireConnection(addingAccount ? '' : setupReason.value)
      return
    }
    await prepareReview(hasSavedHistory)
  }

  async function prepareReview(hasSavedHistory = true) {
    if (reviewBlocked.value) return
    preparing.value = true
    reconnecting.value = false
    const request = ++reviewRevision
    visible.value = true
    error.value = ''
    reviewError.value = ''
    acknowledged.value = false
    try {
      const account = await (newAccount.value
        ? PrepareNewAccountImport(selectedAccountId.value)
        : PrepareImport('os', selectedAccountId.value))
      if (request !== reviewRevision) return
      connectionReady.value = true
      reconnecting.value = false
      setupReason.value = ''
      preview.value = account
      confirming.value = true
    } catch (err) {
      if (request !== reviewRevision) return
      if (err === 'IMPORT_CONNECTION_UNAVAILABLE') {
        requireConnection(hasSavedHistory || connectionReady.value ? 'missing' : '')
      } else {
        reviewError.value = String(err)
      }
    } finally {
      // Keep the lock until the backend call settles, even after dismissal.
      preparing.value = false
    }
  }

  const verbose = ref(false)
  const entries = ref<{stage: string, pool: number, page: number, count: number, time: string}[]>([])
  const currentProgress = computed(() => entries.value[entries.value.length - 1])
  const hasImportProgress = ref(false)

  function addProgress(event: {Stage: string, PoolType?: number, Page?: number, Count?: number}) {
    if (event.Stage === 'captureStarted') {
      webshopReady.value = false
      gameReady.value = false
    }
    if (event.Stage === 'webshopCaptured') webshopReady.value = true
    if (event.Stage === 'gameCaptured') gameReady.value = true
    if (busy.value && event.Stage === 'syncStarted') hasImportProgress.value = true
    entries.value.push({
      stage: event.Stage, pool: event.PoolType || 0, page: event.Page || 0,
      count: event.Count || 0, time: new Date().toLocaleTimeString()
    })
    if (entries.value.length > 300) entries.value.shift()
  }

  function beginImport() {
    if (!confirming.value || !canConfirm.value || !preview.value?.Connected || !acknowledged.value || busy.value || captureLocked.value) return
    const account = preview.value
    busy.value = true
    cancelled.value = false
    cancelling.value = false
    dismissReview()
    error.value = ''
    dismissSuccess()
    hasImportProgress.value = false
    visible.value = true
    return account
  }

  let cancelRequest: Promise<void> | undefined
  async function cancelImport() {
    if (!busy.value || result.value || cancelling.value) return
    cancelling.value = true
    cancelRequest = StopCaptureOS()
    try {
      await cancelRequest
    } catch (err) {
      error.value = String(err)
      cancelling.value = false
    } finally {
      cancelRequest = undefined
    }
  }

  async function failImport(err: unknown) {
    const wasCancelling = cancelling.value
    await cancelRequest?.catch(() => undefined)
    cancelling.value = false
    requireConnection(err === 'IMPORT_CREDENTIALS_REJECTED' ? 'rejected' : '')
    if (err === 'IMPORT_CANCELLED' || (wasCancelling && err === 'IMPORT_REVIEW_CHANGED')) {
      cancelled.value = true
    } else {
      if (err === 'IMPORT_REVIEW_CHANGED') reviewError.value = err
      else if (err !== 'IMPORT_CREDENTIALS_REJECTED') error.value = String(err)
      addProgress({Stage: 'failed'})
    }
    busy.value = false
  }

  async function finishImport() {
    await cancelRequest?.catch(() => undefined)
    cancelling.value = false
    newAccount.value = false
    error.value = ''
    captureReady()
  }

  function setVerbose(value: boolean) {
    verbose.value = value
  }

  return {
    visible, busy, cancelling, cancelled, cancelImport, finishImport, captureLocked, captured, webshopReady, gameReady, error, reviewError, refreshError,
    result, successVisible, importSuccess, showSuccess, dismissSuccess,
    newPullsExpanded, newPullPage, newPullsLoading, failedPage, toggleNewPulls, loadNewPulls,
    preview, confirming, preparing, acknowledged,
    connectionReady, reconnecting, newAccount, selectedAccountId, setupReason, openUpdate, reconnect, captureReady, forgetConnection,
    selectExistingAccount, canConfirm, reviewBlocked, prepareReview, dismissReview, beginImport, failImport,
    verbose, entries, currentProgress, hasImportProgress, addProgress, setVerbose
  }
})
