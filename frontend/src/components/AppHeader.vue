<script setup lang="ts">
import {onBeforeUnmount, onMounted, ref, watch} from 'vue'
import {QuestionFilled, Setting} from '@element-plus/icons-vue'
import {WindowIsMaximised, WindowMaximise, WindowUnmaximise} from '../../wailsjs/runtime'
import AppSettings from './AppSettings.vue'
import ButtonWindowMinimise from './ButtonWindowMinimise.vue'
import ButtonWindowMaxmise from './ButtonWindowMaxmise.vue'
import ButtonWindowClose from './ButtonWindowClose.vue'
import SelectorUser from './SelectorUser.vue'
import CaptureDialog from './CaptureDialog.vue'
import HelpDialog from './HelpDialog.vue'
import {useImportStore} from '../store/importStore'
import {useUserStore} from '../store/userStore'
import {useReleaseStatus} from '../utils/useReleaseStatus'
import {useWindowPreference} from '../utils/useWindowPreference'
import {isSettingsShortcut, readPrivacyPreference, savePrivacyPreference} from '../utils/workspacePreferences'

const flow = useImportStore()
const users = useUserStore()
const helpVisible = ref(false)
const settingsVisible = ref(false)
const privacy = ref(readPrivacyPreference())
const {version, update, releases} = useReleaseStatus()
useWindowPreference()

watch(privacy, savePrivacyPreference, {flush: 'sync', immediate: true})
watch(settingsVisible, open => {
  if (!open) void users.updateUserList()
})

async function handleWindowMaximise() {
  if (await WindowIsMaximised()) WindowUnmaximise()
  else WindowMaximise()
}

function handleShortcut(event: KeyboardEvent) {
  if (!isSettingsShortcut(event) || flow.visible || helpVisible.value || settingsVisible.value) return
  if (Array.from(document.querySelectorAll('[aria-modal="true"]')).some(dialog => dialog.getClientRects().length)) return
  event.preventDefault()
  settingsVisible.value = true
}

onMounted(() => window.addEventListener('keydown', handleShortcut))
onBeforeUnmount(() => window.removeEventListener('keydown', handleShortcut))
</script>

<template>
  <header class="app-header" @dblclick.self="handleWindowMaximise">
    <div class="app-brand" @dblclick="handleWindowMaximise">{{ $t('window.title') }}</div>

    <div class="header-actions">
      <SelectorUser :privacy="privacy"/>
      <button type="button" class="action-button primary-action" :disabled="flow.preparing || !users.initialized" @click="flow.openUpdate(users.userList.length > 0, users.userId)">
        {{ $t('guide.import') }}
      </button>
      <button type="button" class="header-control header-icon" :aria-label="update ? $t('workspace.settingsWithUpdate') : $t('workspace.settings')"
              :title="update ? $t('workspace.settingsWithUpdate') : $t('workspace.settings')" aria-haspopup="dialog" @click="settingsVisible = true">
        <Setting aria-hidden="true" width="1em" height="1em"/>
        <span v-if="update" class="header-update-dot" aria-hidden="true"/>
      </button>
      <button type="button" class="header-control header-icon" :aria-label="$t('guide.help')" :title="$t('guide.help')" aria-haspopup="dialog" @click="helpVisible = true">
        <QuestionFilled aria-hidden="true" width="1em" height="1em"/>
      </button>
    </div>

    <div class="window-controls">
      <ButtonWindowMinimise/>
      <ButtonWindowMaxmise/>
      <ButtonWindowClose/>
    </div>
  </header>

  <CaptureDialog v-model="flow.visible" :private-view="privacy !== 'normal'"/>
  <HelpDialog v-model="helpVisible"/>
  <AppSettings v-model="settingsVisible" v-model:privacy="privacy" :version="version" :update="update" :releases="releases"/>
</template>
