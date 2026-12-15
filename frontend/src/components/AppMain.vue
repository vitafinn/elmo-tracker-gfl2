<script setup lang="ts">
import PoolMain from "./PoolMain.vue";
import PoolRadio from "./PoolRadio.vue";

import {nextTick, onBeforeUnmount, onMounted, ref, watch} from 'vue'
import {usePoolStore} from '../store/poolStore'
import {useThemeStore} from '../store/themeStore'
import {useUserStore} from '../store/userStore'

import {isHistorySearchShortcut} from '../utils/workspacePreferences'

const poolStore = usePoolStore()
const theme = useThemeStore()
const users = useUserStore()
const content = ref<HTMLElement>()
const navigation = ref<HTMLElement>()
const poolToggle = ref<HTMLButtonElement>()
const poolMain = ref<InstanceType<typeof PoolMain>>()

// Keep positions in this window only. The history table can arrive after its summary.
const positions = new Map<string, number>()
const currentPage = () => users.userId && poolStore.poolType !== undefined
  ? `${users.userId}:${poolStore.poolType}` : ''
watch(currentPage, (current, previous, onCleanup) => {
  const main = content.value
  if (!main) return
  if (previous) positions.set(previous, main.scrollTop)
  main.scrollTop = 0
  const target = positions.get(current)
  if (!target) return
  let cancelled = false
  let observer: ResizeObserver | undefined
  let timeout: ReturnType<typeof setTimeout> | undefined
  const stop = () => {
    cancelled = true
    observer?.disconnect()
    clearTimeout(timeout)
    for (const event of ['wheel', 'pointerdown', 'keydown']) main.removeEventListener(event, stop)
  }
  onCleanup(stop)
  void nextTick(() => {
    if (cancelled || !main.firstElementChild) return
    const restore = () => {
      if (cancelled || currentPage() !== current) return
      main.scrollTop = target
      if (Math.abs(main.scrollTop - target) < 1) stop()
    }
    for (const event of ['wheel', 'pointerdown', 'keydown']) main.addEventListener(event, stop, {passive: true})
    observer = new ResizeObserver(restore)
    observer.observe(main.firstElementChild)
    timeout = setTimeout(stop, 4000)
    restore()
  })
}, {flush: 'pre'})

watch(() => poolStore.poolTypes.length, async length => {
  if (length || !navigation.value?.contains(document.activeElement)) return
  await nextTick()
  if (navigation.value) return
  if (!poolMain.value?.focusPoolRecovery()) content.value?.focus({preventScroll: true})
})

function handleSearchShortcut(event: KeyboardEvent) {
  if (!isHistorySearchShortcut(event)) return
  const dialogs = Array.from(document.querySelectorAll('[aria-modal="true"]'))
  const scope = dialogs.reverse().find(dialog => dialog.getClientRects().length) ?? content.value
  const search = Array.from(scope?.querySelectorAll<HTMLInputElement>('input[type="search"]:enabled') ?? [])
    .find(input => input.getClientRects().length)
  if (!search) return
  event.preventDefault()
  search.focus()
  search.select()
}

onMounted(() => window.addEventListener('keydown', handleSearchShortcut))
onBeforeUnmount(() => window.removeEventListener('keydown', handleSearchShortcut))

async function toggleUnusedPools() {
  theme.updateHideUnusedPools(!theme.hideUnusedPools)
  await nextTick()
  if (poolToggle.value === document.activeElement) poolToggle.value?.scrollIntoView({block: 'nearest'})
}

async function showAllPools() {
  theme.updateHideUnusedPools(false)
  await nextTick()
  poolToggle.value?.focus()
}
</script>

<template>
  <div class="dashboard-shell">
    <nav v-if="users.userId && poolStore.poolTypes.length" ref="navigation" class="pool-navigation" :aria-label="$t('dashboard.procurement')">
      <p class="eyebrow">{{ $t('dashboard.procurement') }}</p>
      <div id="pool-nav-list" class="pool-nav-list">
        <PoolRadio v-for="poolType in poolStore.poolTypes" :key="poolType" :poolType="poolType"/>
      </div>
      <div v-if="poolStore.unusedPoolCount" class="pool-navigation-filter">
        <button ref="poolToggle" type="button" class="text-link" :aria-expanded="!theme.hideUnusedPools"
          aria-controls="pool-nav-list" @click="toggleUnusedPools">
          <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true" focusable="false">
            <path :d="theme.hideUnusedPools ? 'm4 6 4 4 4-4' : 'm4 10 4-4 4 4'" fill="none" stroke="currentColor" stroke-width="1.5"/>
          </svg>
          <span>{{ theme.hideUnusedPools ? $t('dashboard.showHiddenPools', poolStore.unusedPoolCount) : $t('appearance.hideUnusedPools') }}</span>
        </button>
      </div>
    </nav>
    <main ref="content" class="dashboard-content" tabindex="-1">
      <PoolMain ref="poolMain" :key="`${users.userId}:${poolStore.poolType}`" @show-all-pools="showAllPools"/>
    </main>
  </div>
</template>
