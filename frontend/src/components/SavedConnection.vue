<script setup lang="ts">
import {ref, watch} from 'vue'
import {ForgetSavedConnection, HasSavedConnection} from '../../wailsjs/go/handler/App'

const props = defineProps<{locked: boolean}>()
const emit = defineEmits<{forgotten: []}>()
const visible = defineModel<boolean>({required: true})
const forgetting = ref(false)
const available = ref(false)
const forgotten = ref(false)
const loading = ref(false)
const error = ref('')

watch(visible, async (open, _previous, onCleanup) => {
  if (!open) return
  let current = true
  onCleanup(() => { current = false })
  available.value = false
  forgotten.value = false
  error.value = ''
  loading.value = true
  try {
    const exists = await HasSavedConnection()
    if (current) available.value = exists
  } catch {
    if (current) error.value = 'savedConnection.checkFailed'
  } finally {
    if (current) loading.value = false
  }
})

async function forget() {
  if (props.locked || forgetting.value || !available.value) return
  forgetting.value = true
  error.value = ''
  try {
    await ForgetSavedConnection()
    available.value = false
    forgotten.value = true
    emit('forgotten')
  } catch (reason) {
    error.value = reason === 'SAVED_CONNECTION_BUSY' ? 'savedConnection.busy' : 'savedConnection.forgetFailed'
  } finally {
    forgetting.value = false
  }
}
</script>

<template>
  <el-dialog v-model="visible" class="import-dialog saved-connection-dialog" modal-class="app-dialog-overlay"
    align-center append-to-body width="520" :title="$t('savedConnection.forget')"
    :before-close="(done: () => void) => { if (!forgetting) done() }">
    <p v-if="loading" role="status">{{ $t('guide.loading') }}</p>
    <p v-else-if="forgotten" role="status">{{ $t('savedConnection.forgotten') }}</p>
    <p v-else-if="available">{{ $t('savedConnection.scope') }}</p>
    <p v-else-if="!error">{{ $t('savedConnection.unavailable') }}</p>
    <p v-if="error" role="alert">{{ $t(error) }}</p>
    <template #footer v-if="available">
      <div class="editor-actions">
        <button type="button" class="action-button" :disabled="forgetting" @click="visible = false">{{ $t('savedConnection.cancel') }}</button>
        <button type="button" class="action-button primary-action" :disabled="locked || forgetting" @click="forget">
          {{ $t(forgetting ? 'savedConnection.working' : 'savedConnection.confirm') }}
        </button>
      </div>
    </template>
  </el-dialog>
</template>
