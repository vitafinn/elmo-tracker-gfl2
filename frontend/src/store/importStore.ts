import {defineStore} from 'pinia'
import {computed, ref, watch} from 'vue'
import {PrepareImport, PrepareNewAccountImport} from '../../wailsjs/go/handler/App'
import type {handler} from '../../wailsjs/go/models'

export const useImportStore = defineStore('import', () => {
  const visible = ref(false)
  const busy = ref(false)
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
  const lastSync = ref('')
  const lastResult = ref('')
  const lastImportEmpty = ref(false)
  const successVisible = ref(false)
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
    if (!open) dismissReview()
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
    if (visible.value || preparing.value) return
    const addingAccount = intent === 'add-account'
    selectedAccountId.value = accountId
    newAccount.value = addingAccount || !hasSavedHistory
    visible.value = true
    if (!addingAccount && setupReason.value === 'rejected') return
    reconnecting.value = false
    successVisible.value = false
    entries.value = []
    if (addingAccount || (!hasSavedHistory && !captured.value)) {
      requireConnection('')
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

  const verbose = ref(localStorage.getItem('verboseImport') !== 'false')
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
    dismissReview()
    error.value = ''
    refreshError.value = ''
    result.value = ''
    hasImportProgress.value = false
    visible.value = true
    return account
  }

  function failImport(err: unknown) {
    if (err === 'IMPORT_CREDENTIALS_REJECTED') requireConnection('rejected')
    else if (err === 'IMPORT_REVIEW_CHANGED') {
      dismissReview()
      reviewError.value = err
    }
    else error.value = String(err)
    addProgress({Stage: 'failed'})
    busy.value = false
  }

  function setVerbose(value: boolean) {
    verbose.value = value
    localStorage.setItem('verboseImport', String(value))
  }

  return {
    visible, busy, captureLocked, captured, webshopReady, gameReady, error, reviewError, refreshError,
    result, lastSync, lastResult, lastImportEmpty, successVisible, preview, confirming, preparing, acknowledged,
    connectionReady, reconnecting, newAccount, selectedAccountId, setupReason, openUpdate, reconnect, captureReady, forgetConnection,
    selectExistingAccount, canConfirm, reviewBlocked, prepareReview, dismissReview, beginImport, failImport,
    verbose, entries, currentProgress, hasImportProgress, addProgress, setVerbose
  }
})
