import {defineStore} from 'pinia'
import {computed, ref, watch} from 'vue'
import {PrepareImport} from '../../wailsjs/go/handler/App'
import type {handler} from '../../wailsjs/go/models'

export const useImportStore = defineStore('import', () => {
  const visible = ref(false)
  const busy = ref(false)
  const captureLocked = ref(false)
  const captured = ref(false)
  const webshopReady = ref(false)
  const gameReady = ref(false)
  const error = ref('')
  const reviewError = ref('')
  const refreshError = ref('')
  const result = ref('')
  const lastSync = ref('')
  const lastResult = ref('')
  const successVisible = ref(false)
  const preview = ref<handler.ImportPreview | null>(null)
  const confirming = ref(false)
  const preparing = ref(false)
  const acknowledged = ref(false)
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

  async function prepareReview() {
    if (reviewBlocked.value) return
    preparing.value = true
    const request = ++reviewRevision
    visible.value = true
    error.value = ''
    reviewError.value = ''
    acknowledged.value = false
    try {
      const account = await PrepareImport('os')
      if (request !== reviewRevision) return
      preview.value = account
      confirming.value = true
    } catch (err) {
      if (request !== reviewRevision) return
      reviewError.value = String(err)
      visible.value = true
    } finally {
      // Keep the lock until the backend call settles, even after dismissal.
      preparing.value = false
    }
  }

  const verbose = ref(localStorage.getItem('verboseImport') === 'true')
  const entries = ref<{stage: string, pool: number, page: number, count: number, time: string}[]>([])
  const currentProgress = computed(() => entries.value[entries.value.length - 1])

  function addProgress(event: {Stage: string, PoolType?: number, Page?: number, Count?: number}) {
    if (event.Stage === 'captureStarted') {
      webshopReady.value = false
      gameReady.value = false
    }
    if (event.Stage === 'webshopCaptured') webshopReady.value = true
    if (event.Stage === 'gameCaptured') gameReady.value = true
    entries.value.push({
      stage: event.Stage, pool: event.PoolType || 0, page: event.Page || 0,
      count: event.Count || 0, time: new Date().toLocaleTimeString()
    })
    if (entries.value.length > 300) entries.value.shift()
  }

  function beginImport() {
    if (!confirming.value || !preview.value || !acknowledged.value || busy.value || captureLocked.value) return
    const account = preview.value
    busy.value = true
    dismissReview()
    error.value = ''
    refreshError.value = ''
    result.value = ''
    entries.value = []
    addProgress({Stage: 'syncStarted'})
    visible.value = true
    return account
  }

  function setVerbose(value: boolean) {
    verbose.value = value
    localStorage.setItem('verboseImport', String(value))
  }

  return {
    visible, busy, captureLocked, captured, webshopReady, gameReady, error, reviewError, refreshError,
    result, lastSync, lastResult, successVisible, preview, confirming, preparing, acknowledged,
    reviewBlocked, prepareReview, dismissReview, beginImport,
    verbose, entries, currentProgress, addProgress, setVerbose
  }
})
