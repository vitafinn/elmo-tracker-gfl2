<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {GetHistoryCheck} from '../../wailsjs/go/handler/App'
import {useImportStore} from '../store/importStore'
import {useUserStore} from '../store/userStore'

const flow = useImportStore()
const users = useUserStore()
const {locale, t} = useI18n()
const selectedUserID = computed(() => users.initialized && users.userList.some(user => user.id === users.userId)
  ? users.userId
  : undefined)
const check = ref<{checkedAt: number, addedCount: number} | null>(null)
const activeFlow = computed(() => flow.visible && flow.selectedAccountId === (selectedUserID.value ?? 0))

watch([selectedUserID, () => users.historyCheckRevision], async ([userID], previous, onCleanup) => {
  if (userID !== previous?.[0]) check.value = null
  if (!userID) return
  let current = true
  onCleanup(() => { current = false })
  try {
    const result = await GetHistoryCheck(userID)
    if (current) check.value = result ?? null
  } catch {
    if (current) check.value = null
  }
}, {immediate: true, flush: 'sync'})

const checkLabel = computed(() => {
  if (!check.value) return ''
  const {checkedAt, addedCount} = check.value
  if (!Number.isSafeInteger(checkedAt) || checkedAt <= 0 || !Number.isSafeInteger(addedCount) || addedCount < 0) return ''
  const date = new Date(checkedAt * 1000)
  if (!Number.isFinite(date.getTime())) return ''
  try {
    const language = locale.value === 'kr' ? 'ko' : locale.value
    const formatted = new Intl.DateTimeFormat(language, {dateStyle: 'medium', timeStyle: 'short'}).format(date)
    const result = addedCount === 0 ? t('historyStatus.noNewPulls') : t('historyStatus.addedPulls', addedCount)
    return t('historyStatus.lastCheck', {date: formatted, result})
  } catch {
    return ''
  }
})
</script>

<template>
  <footer class="app-status">
    <div role="status" class="text-sm min-w-0">
      <div v-if="activeFlow && flow.busy">
        {{ $t(flow.result ? 'syncSuccess.title' : 'sync.loading') }}
      </div>
      <div v-else-if="activeFlow && (flow.reviewError || flow.error)">
        <span class="text-amber-200">{{ $t(flow.reviewError ? 'guide.reviewFailed' : 'guide.failed') }}</span>
      </div>
      <div>{{ checkLabel || $t(selectedUserID ? 'guide.savedHistory' : 'guide.noAccount') }}</div>
    </div>
  </footer>
</template>
