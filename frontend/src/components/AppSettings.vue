<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {appearancePreviewMessages} from '../i18n/appearancePreview'
import CaptureSecurity from './CaptureSecurity.vue'
import DataSettings from './DataSettings.vue'
import {useImportStore} from '../store/importStore'
import {privacyModes, type PrivacyMode} from '../utils/workspacePreferences'
import ButtonColorPalette from './ButtonColorPalette.vue'
import ButtonVersion from './ButtonVersion.vue'
import SelectorLanguage from './SelectorLanguage.vue'

const visible = defineModel<boolean>({required: true})
const privacy = defineModel<PrivacyMode>('privacy', {required: true})
const flow = useImportStore()
const {locale} = useI18n()
const appearanceTitle = computed(() => (appearancePreviewMessages[locale.value] ?? appearancePreviewMessages.en).title)
defineProps<{version: string; update: string; releases: string}>()

</script>

<template>
  <el-dialog
    v-model="visible"
    class="import-dialog settings-dialog"
    modal-class="app-dialog-overlay"
    align-center
    append-to-body
    destroy-on-close
    width="620"
    :title="$t('workspace.settings')"
    @close="visible = false"
  >
    <div class="settings-groups">
      <section class="settings-group" aria-labelledby="settings-general">
        <h2 id="settings-general">{{ $t('workspace.general') }}</h2>
        <SelectorLanguage/>
        <div class="settings-language">
          <label for="settings-privacy">{{ $t('workspace.privacy') }}</label>
          <select id="settings-privacy" v-model="privacy" aria-describedby="settings-privacy-help">
            <option v-for="mode in privacyModes" :key="mode" :value="mode">{{ $t(`workspace.${mode}`) }}</option>
          </select>
        </div>
        <p id="settings-privacy-help" class="detail-note">{{ $t('workspace.privacyHelp') }}</p>
        <p class="detail-note">{{ $t('workspace.shortcut') }}</p>
      </section>
      <details v-if="visible" class="settings-group settings-appearance-group">
        <summary><h2>{{ appearanceTitle }}</h2></summary>
        <ButtonColorPalette/>
      </details>
      <section class="settings-group" aria-labelledby="settings-data">
        <h2 id="settings-data">{{ $t('workspace.data') }}</h2>
        <DataSettings v-if="visible" :privacy="privacy"/>
      </section>
      <details class="settings-group">
        <summary>{{ $t('captureSecurity.title') }}</summary>
        <CaptureSecurity v-if="visible" :private-view="privacy !== 'normal'" :locked="flow.visible || flow.captureLocked || flow.reviewBlocked"/>
      </details>
      <section class="settings-group" aria-labelledby="settings-about">
        <h2 id="settings-about">{{ $t('workspace.about') }}</h2>
        <ButtonVersion :version="version" :update="update" :releases="releases"/>
      </section>
    </div>
  </el-dialog>
</template>

<style scoped>
.settings-groups {display:grid;gap:12px;}
.settings-group {display:grid;gap:12px;min-width:0;padding:14px;border:1px solid var(--ui-border);border-radius:10px;}
.settings-group h2,.settings-group summary {font-weight:650;color:var(--ui-text);}
.settings-group h2 {margin:0;font-size:1em;}
details.settings-group {display:block;}
.settings-group summary {cursor:pointer;}
.settings-group summary h2 {display:inline;}
.settings-group[open] > summary {margin-bottom:12px;}
.settings-group :deep(.settings-language) {display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:8px;}
.settings-group :deep(.settings-language select) {min-height:38px;max-width:100%;padding:5px 10px;border:1px solid var(--ui-control-border);border-radius:6px;background:var(--ui-input);color:var(--ui-text);}
</style>
