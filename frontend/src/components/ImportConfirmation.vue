<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {ConfirmImport} from '../../wailsjs/go/handler/App'
import {useImportStore} from '../store/importStore'
import {useUserStore} from '../store/userStore'
import {usePoolStore} from '../store/poolStore'
import {useCaptureSecurityStore} from '../store/captureSecurityStore'

const flow = useImportStore()
const users = useUserStore()
const pools = usePoolStore()
const security = useCaptureSecurityStore()
const {t} = useI18n()
const mismatch = computed(() => {
  const user = users.userList.find(item => item.id === users.userId)
  return user && flow.preview && (String(user.uid) !== flow.preview.UID || user.server !== flow.preview.Server)
})

async function confirm() {
  const account = flow.beginImport()
  if (!account) return
  const removeAfterImport = security.removeAfterImport
  try {
    const result = await ConfirmImport(account.Ticket, account.UID)
    const count = (result.DiffList || []).reduce((sum, diff) => sum + diff.Count, 0)
    flow.result = t('guide.imported', {count, server: t(`server.${account.Server}`), uid: account.UID})
    flow.lastResult = flow.result
    flow.lastSync = new Date().toLocaleString()
    flow.addProgress({Stage: 'syncDone'})
  } catch (err) {
    flow.error = String(err)
    flow.addProgress({Stage: 'failed'})
    flow.busy = false
    return
  }

  try {
    if (removeAfterImport) await security.remove()
    else await security.refresh()
    await users.updateUserList()
    const user = users.userList.find(user => user.server === account.Server && String(user.uid) === account.UID)
    if (user) await users.updateUserId(user.id)
    await pools.updatePoolInfo()
    if (pools.loadError) flow.refreshError = t('guide.loadFailed')
  } catch (err) {
    flow.refreshError = String(err)
  } finally {
    flow.busy = false
    flow.successVisible = true
  }
}

function beforeClose(done: () => void) {
  flow.dismissReview()
  done()
}
</script>

<template>
  <el-dialog :model-value="flow.confirming" class="import-dialog" width="640" :title="t('importReview.title')" :close-on-click-modal="false" :before-close="beforeClose" append-to-body>
    <div v-if="flow.preview" class="import-guide">
      <p>{{ t('importReview.intro') }}</p>
      <section class="guide-step">
        <h3>{{ t(`server.${flow.preview.Server}`) }}</h3>
        <p class="review-uid">{{ flow.preview.IdentitySource === 'hash' ? t('importReview.localId') : t('guide.uid') }} <strong>{{ flow.preview.UID }}</strong></p>
        <p>{{ t(`importReview.sources.${flow.preview.IdentitySource}`) }}</p>
      </section>
      <p v-if="flow.preview.IdentitySource === 'webshop'" class="cost-caveat">{{ t('importReview.webshop') }}</p>
      <p v-if="mismatch" class="cost-caveat">{{ t('importReview.mismatch') }}</p>
      <label class="appearance-option"><input type="checkbox" v-model="flow.acknowledged"><span>{{ t('importReview.check') }}</span></label>
      <div class="editor-actions">
        <button class="action-button" @click="flow.dismissReview()">{{ t('importReview.back') }}</button>
        <button class="action-button primary-action" :disabled="!flow.acknowledged" @click="confirm">{{ t('importReview.confirm') }}</button>
      </div>
    </div>
  </el-dialog>
</template>
