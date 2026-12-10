import {ref, watch, type Ref} from 'vue'

// Match spelling, not UI language. Names come from the installed game tables.
const normalize = (text: string) => text.normalize('NFKC').toLowerCase()
  .replace(/[\s\p{P}\p{M}]+/gu, '')

export function matchesRecord(query: string, name: string, aliases?: string[] | null): boolean {
  const needle = normalize(query)
  return !needle || [name, ...(aliases || [])].some(value => normalize(value).includes(needle))
}

type RecordedPullScope = {userId: number; poolType: number; locale: string}
type FetchRecordedPulls = typeof import('../../wailsjs/go/handler/App').GetRecordedPulls

export function useRecordedPulls(scope: Readonly<Ref<RecordedPullScope | undefined>>, fetchPage: FetchRecordedPulls) {
  const query = ref('')
  const page = ref(1)
  const result = ref<Awaited<ReturnType<FetchRecordedPulls>>>()
  const state = ref<'idle' | 'loading' | 'ready' | 'error'>('idle')
  const retryCount = ref(0)
  const retry = () => { retryCount.value++ }

  // Reset paging as soon as the text or scope changes, even while an RPC is in flight.
  const searchQuery = () => query.value.trim()
  watch([scope, searchQuery], () => { page.value = 1 }, {flush: 'sync'})
  watch([scope, searchQuery, page, retryCount], ([current, search, requestedPage], previous, onCleanup) => {
    result.value = undefined
    if (!current) {
      state.value = 'idle'
      return
    }
    state.value = 'loading'
    let active = true
    const load = async () => {
      try {
        const next = await fetchPage(current.userId, current.poolType, search, requestedPage)
        if (active) {
          result.value = next
          state.value = 'ready'
        }
      } catch {
        if (active) state.value = 'error'
      }
    }
    const debounce = current === previous?.[0] && search !== previous?.[1]
    const timer = setTimeout(load, debounce ? 250 : 0)
    onCleanup(() => {
      active = false
      clearTimeout(timer)
    })
  }, {immediate: true, flush: 'sync'})

  return {query, page, result, state, retry}
}
