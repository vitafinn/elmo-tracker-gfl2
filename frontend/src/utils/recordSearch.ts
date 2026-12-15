import {ref, shallowRef, watch, type Ref} from 'vue'

// Match spelling, not UI language. Names come from the installed game tables.
const normalize = (text: string) => text.normalize('NFKC').toLowerCase()
  .replace(/[\s\p{P}\p{M}]+/gu, '')

export function matchesRecord(query: string, name: string, aliases?: string[] | null): boolean {
  const needle = normalize(query)
  return !needle || [name, ...(aliases || [])].some(value => normalize(value).includes(needle))
}

type RecordedPullScope = {userId: number; poolType: number; locale: string}
type Pull = {id: string; poolType?: number; bannerId?: number; itemId?: number}
type PullPage = {page: number; pageSize: number; total: number; records: Pull[]}
const pullKey = (pull: Pull) => `${pull.poolType}:${pull.bannerId}:${pull.id}:${pull.itemId}`

function joinPages<T extends PullPage>(current: T, next: T, requested: number): T | undefined {
  if (next.page !== requested || next.pageSize !== current.pageSize || next.total !== current.total) return
  const offset = (requested - 1) * next.pageSize
  if ((current.records?.length ?? 0) !== (requested - current.page) * next.pageSize ||
      next.records?.length !== Math.min(next.pageSize, next.total - offset)) return
  const existing = new Set(current.records.map(pullKey))
  if (next.records.some(pull => existing.has(pullKey(pull)))) return
  return {...next, page: current.page, records: [...current.records, ...next.records]}
}

async function extendWindow<T extends PullPage>(joined: T, fetch: (page: number) => Promise<T>, last: number, active: () => boolean) {
  const end = Math.min(last, Math.ceil(joined.total / joined.pageSize))
  for (let page = joined.page + 1; page <= end; page++) {
    const next = await fetch(page)
    if (!active()) return
    const merged = joinPages(joined, next, page)
    if (!merged) throw new Error('History changed while loading pages')
    joined = merged
  }
  return joined
}

export function useRecordedPulls<T extends PullPage, S extends RecordedPullScope>(
  scope: Readonly<Ref<S | undefined>>,
  fetchPage: (userId: number, poolType: number, query: string, page: number, scope: S, size: number) => Promise<T>,
  pageSize: Readonly<Ref<number>>,
) {
  const query = ref('')
  const page = ref(1)
  const result = shallowRef<T>()
  const state = ref<'idle' | 'loading' | 'ready' | 'error'>('idle')
  const retryCount = ref(0)
  const retry = () => { retryCount.value++ }
  const appendFailed = ref(false)
  let appendRequest: object | undefined
  let visibleWindow: T | undefined
  let syncingPage = false
  const searchQuery = () => query.value.trim()

  function show(next: T) {
    if (page.value !== next.page) {
      // The server already returned the last valid page when the total shrank.
      syncingPage = true
      page.value = next.page
      syncingPage = false
    }
    visibleWindow = next
    result.value = next
    state.value = 'ready'
  }

  function nextPage(current: T | undefined) {
    if (!current?.records?.length) return
    const end = (current.page - 1) * current.pageSize + current.records.length
    if (end < current.total && end % current.pageSize === 0) return end / current.pageSize + 1
  }

  async function append() {
    const previous = visibleWindow
    const current = scope.value
    const requested = nextPage(previous)
    if (!previous || !current || !requested || (state.value !== 'ready' && !appendFailed.value)) return
    const search = searchQuery()
    const size = pageSize.value
    const request = {}
    const active = () => appendRequest === request
    const fetch = (page: number) => fetchPage(current.userId, current.poolType, search, page, current, size)
    appendRequest = request
    appendFailed.value = false
    state.value = 'loading'
    try {
      const next = await fetch(requested)
      if (!active()) return
      let joined = joinPages(previous, next, requested)
      if (!joined) {
        // Shifted offsets can hide records as well as repeat them. Re-read the
        // visible window from its numbered page before extending it.
        const first = await fetch(previous.page)
        if (!active()) return
        joined = await extendWindow(first, fetch, requested, active)
      }
      if (!joined || !active()) return
      show(joined)
      const index = (requested - joined.page) * joined.pageSize
      return {result: joined, index: index >= 0 && index < (joined.records?.length ?? 0) ? index : undefined}
    } catch {
      if (active()) {
        appendFailed.value = true
        state.value = 'error'
      }
    } finally {
      if (active()) appendRequest = undefined
    }
  }

  // Reset paging as soon as the text or scope changes, even while an RPC is in flight.
  watch([scope, searchQuery], () => { page.value = 1 }, {flush: 'sync'})
  watch([scope, searchQuery, page, pageSize, retryCount], ([current, search, requestedPage, size], previous, onCleanup) => {
    let active = true
    let timer: ReturnType<typeof setTimeout> | undefined
    onCleanup(() => {
      active = false
      appendRequest = undefined
      clearTimeout(timer)
    })
    if (syncingPage) return
    appendFailed.value = false
    const sameScope = current === previous?.[0] && search === previous?.[1]
    if (!sameScope || requestedPage !== previous?.[2] || size !== previous?.[3]) visibleWindow = undefined
    // Keep the scroll container on reloads and page turns, but clear it on scope changes.
    if (!current || !sameScope) result.value = undefined
    if (!current) {
      state.value = 'idle'
      return
    }
    state.value = 'loading'
    const length = visibleWindow?.records?.length ?? 0
    const last = requestedPage + Math.max(0, Math.ceil(length / size) - 1)
    const fetch = (page: number) => fetchPage(current.userId, current.poolType, search, page, current, size)
    const load = async () => {
      try {
        const first = await fetch(requestedPage)
        if (!active) return
        const next = last > first.page ? await extendWindow(first, fetch, last, () => active) : first
        if (active && next) show(next)
      } catch {
        if (active) state.value = 'error'
      }
    }
    const debounce = current === previous?.[0] && search !== previous?.[1]
    timer = setTimeout(load, debounce ? 250 : 0)
  }, {immediate: true, flush: 'sync'})

  return {query, page, result, state, retry, append, appendFailed, nextPage}
}
