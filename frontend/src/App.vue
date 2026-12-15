<script setup lang="ts">
import AppHeader from "./components/AppHeader.vue";
import AppMain from "./components/AppMain.vue";
import AppFooter from "./components/AppFooter.vue";
import {useLangStore} from "./store/langStore.ts";
import {useUserStore} from "./store/userStore.ts";
import {usePoolStore} from "./store/poolStore.ts";
import {useImportStore} from './store/importStore';
import {computed, onBeforeMount, onMounted, onBeforeUnmount, watch} from "vue";
import zhCN from 'element-plus/es/locale/lang/zh-cn';
import zhTW from 'element-plus/es/locale/lang/zh-tw';
import en from 'element-plus/es/locale/lang/en';
import ja from 'element-plus/es/locale/lang/ja';
import ko from 'element-plus/es/locale/lang/ko';
import {EventsOn} from '../wailsjs/runtime/runtime';

const langStore = useLangStore()
const controls = new Map([['zh-CN', zhCN], ['zh-TW', zhTW], ['ja', ja], ['kr', ko]])
const controlsLocale = computed(() => controls.get(langStore.lang) ?? en)
const userStore = useUserStore()
const poolStore = usePoolStore()
const flow = useImportStore()
let initialized = false

onBeforeMount(async () => {
  await langStore.init()
  await userStore.init()
  initialized = true
  await poolStore.updatePoolInfo()
})

watch(() => userStore.userId, () => {
  if (initialized) void poolStore.updatePoolInfo()
})
watch(() => langStore.lang, () => {
  if (initialized) void poolStore.refreshDetails()
})
// The countdown labels update locally. Refresh the lineup only when a banner
// opens or closes, including after suspend and for pools hidden by preferences.
watch(() => poolStore.nextChange, (seconds, _, onCleanup) => {
  if (!seconds) return
  let timer: ReturnType<typeof setTimeout>
  let cancelled = false
  let refreshing = false
  function schedule() {
    clearTimeout(timer)
    if (cancelled || refreshing) return
    const wait = seconds * 1000 - Date.now()
    if (wait > 0) {
      timer = setTimeout(schedule, Math.min(wait, 2 ** 31 - 1))
      return
    }
    refreshing = true
    void poolStore.updatePoolInfo(true).finally(() => {
      refreshing = false
      if (!cancelled && poolStore.nextChange === seconds) timer = setTimeout(schedule, 60000)
    })
  }
  window.addEventListener('focus', schedule)
  onCleanup(() => {
    cancelled = true
    clearTimeout(timer)
    window.removeEventListener('focus', schedule)
  })
  schedule()
}, {immediate:true})
let stopProgress: (()=>void) | undefined
onMounted(() => {
  stopProgress=EventsOn('importProgress',(event:any)=>flow.addProgress(event))
})
onBeforeUnmount(() => stopProgress?.())
</script>

<template>
  <el-config-provider :locale="controlsLocale">
    <div class="app-frame">
      <AppHeader/>
      <AppMain/>
      <AppFooter/>
    </div>
  </el-config-provider>
</template>

<style>
:root {
  --theme-from: #0c1a32;
  --theme-to: #1c1917;
}
</style>
