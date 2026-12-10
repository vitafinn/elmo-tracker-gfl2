<script setup lang="ts">
import {useImportStore} from '../store/importStore'
import {useCaptureSecurityStore} from '../store/captureSecurityStore'
const flow=useImportStore(),security=useCaptureSecurityStore()
const view=()=>{flow.successVisible=false;flow.visible=false}
const settings=()=>{flow.successVisible=false;flow.visible=true}
</script>
<template>
 <el-dialog v-model="flow.successVisible" class="import-dialog" width="560" :title="$t('syncSuccess.title')" :close-on-click-modal="false" append-to-body>
  <div class="sync-complete-content">
   <span class="sync-complete-icon" aria-hidden="true">✓</span>
   <p class="sync-complete-result" role="status">{{ flow.lastResult }}</p>
   <p>{{ $t('syncSuccess.done') }}</p>
   <p v-if="security.error" class="guide-error" role="status">{{ $t('syncSuccess.cleanupFailed') }}</p>
   <p v-else-if="security.status" class="detail-note">{{ $t(security.removed ? 'syncSuccess.removed' : security.status.Certificate?.Trusted ? 'syncSuccess.kept' : 'syncSuccess.none') }}</p>
   <div v-if="flow.refreshError" class="guide-error" role="alert">
     <p>{{ $t('syncSuccess.refreshFailed') }}</p>
     <details><summary>{{ $t('guide.technical') }}</summary><p class="break-all">{{ flow.refreshError }}</p></details>
   </div>
  </div>
  <template #footer><div class="editor-actions"><button class="action-button primary-action" @click="view">{{ $t('syncSuccess.view') }}</button><button class="action-button" @click="settings">{{ $t('syncSuccess.settings') }}</button></div></template>
 </el-dialog>
</template>
