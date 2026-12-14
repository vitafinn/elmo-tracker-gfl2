<script setup lang="ts">
import {computed, onMounted, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {ConfirmImport} from '../../wailsjs/go/handler/App'
import {useImportStore} from '../store/importStore'
import {useUserStore} from '../store/userStore'
import {usePoolStore} from '../store/poolStore'
import {useCaptureSecurityStore} from '../store/captureSecurityStore'

const props = defineProps<{reconnectDisabled: boolean}>()
const emit = defineEmits<{reconnect: []}>()
const flow = useImportStore()
const users = useUserStore()
const pools = usePoolStore()
const security = useCaptureSecurityStore()
const {t} = useI18n()
const review = ref<HTMLElement | null>(null)
const switching = ref(false)
const connected = computed(() => flow.preview?.Connected)
const switchId = computed(() => Number(connected.value?.LocalID) || 0)
const blocker = computed(() => {
  if (flow.preview?.Status === 'alreadyExists') return 'alreadySaved'
  if (flow.preview?.Status === 'selectionRequired') return 'selectRequired'
  return 'mismatch'
})
onMounted(() => review.value?.focus({preventScroll: true}))

async function switchAccount() {
  const current = flow.preview
  const id = switchId.value
  if (!id || props.reconnectDisabled || switching.value) return
  switching.value = true
  try {
    await users.updateUserId(id)
    if (flow.visible && flow.preview === current && users.userId === id) await flow.selectExistingAccount(id)
  } finally {
    switching.value = false
  }
}

async function confirm() {
  if (flow.preview?.Status === 'update' && flow.selectedAccountId !== users.userId) {
    await flow.selectExistingAccount(users.userId ?? 0)
    return
  }
  const review = flow.beginImport()
  const account = review?.Connected
  if (!review || !account) return
  const selectedAtConfirm = users.userId
  const removeAfterImport = security.removeAfterImport
  let success: Awaited<ReturnType<typeof ConfirmImport>>
  try {
    success = await ConfirmImport(review.Ticket, account.UID)
    users.historyCheckCommitted()
    flow.result = t(success.AddedCount === 0 ? 'guide.noNewRecords' : 'guide.imported', {
      count: success.AddedCount, server: t('server.' + account.Server), uid: account.UID
    })
  } catch (err) {
    await flow.failImport(err)
    return
  }

  let confirmedLocalId = Number(account.LocalID) || undefined
  await flow.finishImport()
  try {
    if (removeAfterImport) await security.remove()
    else await security.refresh()
    await users.updateUserList()
    if (!confirmedLocalId) {
      const user = users.userList.find(item => item.server === account.Server && String(item.uid) === account.UID)
      confirmedLocalId = user?.id
      if (user && users.userId === selectedAtConfirm && users.userId !== user.id) await users.updateUserId(user.id)
    }
    await pools.updatePoolInfo()
    if (pools.loadError) flow.refreshError = t('guide.loadFailed')
  } catch (err) {
    flow.refreshError = String(err)
  } finally {
    flow.selectedAccountId = users.userId ?? 0
    flow.busy = false
    flow.showSuccess(success, confirmedLocalId)
  }
}
</script>

<template>
  <section v-if="flow.preview && connected" ref="review" class="import-review" tabindex="-1">
    <template v-if="!flow.canConfirm">
      <div class="import-account-blocker" role="alert">
        <h2><span aria-hidden="true">!</span>{{ t('importReview.' + blocker + 'Title') }}</h2>
        <p>{{ t('importReview.' + blocker + 'Help') }}</p>
        <dl class="import-account-grid">
          <div>
            <dt>{{ t('importReview.viewing') }}</dt>
            <dd v-if="flow.preview.Selected"><strong>{{ flow.preview.Selected.UID }}</strong> <small>{{ t('server.' + flow.preview.Selected.Server) }}</small></dd>
            <dd v-else>{{ t('importReview.noneSelected') }}</dd>
          </div>
          <div>
            <dt>{{ t('importReview.connected') }}</dt>
            <dd><strong>{{ connected.UID }}</strong> <small>{{ t('server.' + connected.Server) }}</small></dd>
          </div>
        </dl>
        <p class="review-source">{{ t('importReview.sources.' + flow.preview.IdentitySource) }}</p>
      </div>
      <div class="review-actions">
        <button v-if="switchId" type="button" class="text-link" :disabled="reconnectDisabled || switching" @click="switchAccount">{{ flow.preview.Status === 'mismatch' ? t('savedConnection.switchTo', {uid: connected.UID}) : t('importReview.switchAccount') }}</button>
        <button type="button" class="action-button primary-action" :disabled="reconnectDisabled || switching" @click="emit('reconnect')">
          {{ flow.preview.Status === 'mismatch' && flow.preview.Selected ? t('savedConnection.connectTo', {uid: flow.preview.Selected.UID}) : t('guide.reconnect') }}
        </button>
      </div>
    </template>
    <template v-else>
      <p v-if="flow.captured" class="connected-label"><span aria-hidden="true">✓</span> {{ t('guide.connected') }}</p>
      <p>{{ t(flow.preview.Status === 'newAccount' ? 'importReview.newAccountDestination' : 'importReview.intro') }}</p>
      <div class="review-identity">
        <dl class="import-account-grid">
          <div><dt>{{ t(flow.preview.IdentitySource === 'hash' ? 'importReview.localId' : 'guide.uid') }}</dt><dd class="review-uid"><strong>{{ connected.UID }}</strong></dd></div>
          <div><dt>{{ t('importReview.region') }}</dt><dd><strong>{{ t('server.' + connected.Server) }}</strong></dd></div>
        </dl>
        <p class="review-source">{{ t('importReview.sources.' + flow.preview.IdentitySource) }}</p>
        <p v-if="flow.preview.IdentitySource === 'webshop'" class="review-source">{{ t('importReview.webshop') }}</p>
      </div>
      <label class="review-check"><input type="checkbox" v-model="flow.acknowledged"><span>{{ t('importReview.check') }}</span></label>
      <div class="review-actions">
        <button type="button" class="text-link" :disabled="reconnectDisabled" @click="emit('reconnect')">{{ t('guide.reconnect') }}</button>
        <button type="button" class="action-button primary-action" :disabled="!flow.acknowledged || reconnectDisabled" @click="confirm">{{ t('importReview.confirm') }}</button>
      </div>
    </template>
  </section>
</template>

<style scoped>
.import-review { display:grid; gap:14px; min-width:0 }
.import-review:focus { outline:none }
.connected-label { color:var(--ui-success); font-size:calc(14px * var(--text-scale)); font-weight:650 }
.review-identity { display:grid; gap:8px; padding:14px; background:var(--ui-surface); border:1px solid var(--ui-border); border-radius:10px }
.import-account-grid { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(11rem,100%),1fr)); gap:12px; margin:0 }
.import-account-grid dt { font-size:calc(13px * var(--text-scale)) }
.import-account-grid dd { margin:2px 0 0; color:var(--ui-text); overflow-wrap:anywhere; font-variant-numeric:tabular-nums }
.import-account-grid dd small { color:inherit; margin-inline-start:4px }
.review-source { font-size:calc(13px * var(--text-scale)); line-height:1.5 }
.review-check { display:flex; align-items:flex-start; gap:10px; padding:4px 0; color:var(--ui-text); cursor:pointer }
.review-check input { margin-top:4px; width:18px; height:18px; flex:none }
.review-actions { display:flex; flex-wrap:wrap; gap:10px 18px; align-items:center; justify-content:space-between }
.review-actions .primary-action { margin-inline-start:auto }
.review-actions .text-link { min-height:42px; text-align:start }
.review-actions button:disabled { cursor:not-allowed }
.import-account-blocker { display:grid; gap:10px; padding:14px; border:1px solid var(--ui-warning-border); border-inline-start-width:5px; border-radius:10px; background:var(--ui-warning-bg); color:var(--ui-warning) }
.import-account-blocker h2 { display:flex; gap:10px; align-items:center; color:inherit }
.import-account-blocker h2 span { display:inline-grid; place-items:center; width:22px; height:22px; border-radius:50%; border:1px solid currentColor }
.import-account-blocker .import-account-grid { border-block:1px solid var(--ui-warning-border); padding-block:9px }
</style>
