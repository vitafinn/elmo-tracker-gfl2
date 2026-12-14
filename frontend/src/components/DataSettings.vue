<script setup lang="ts">
import {computed, onBeforeUnmount, onMounted, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {
  ConfirmHistoryReview, DiscardHistoryReview, ExportHistoryAccountBackup, ExportHistoryBackup, GetDataSettings,
  OpenHistoryDirectory, PrepareHistoryAccountRemoval, PrepareHistoryRestore, RenameHistoryAccount, SetHistorySafetyRetention,
} from '../../wailsjs/go/handler/App'
import type {db, handler} from '../../wailsjs/go/models'
import {ClipboardSetText, WindowReloadApp} from '../../wailsjs/runtime/runtime'
import {dataSettingsMessages} from '../i18n/dataSettings'
import type {PrivacyMode} from '../utils/workspacePreferences'

const props = withDefaults(defineProps<{privacy?: PrivacyMode}>(), {privacy: 'normal'})
const {t, locale} = useI18n({useScope: 'local', messages: dataSettingsMessages})
const {t: workspaceText} = useI18n({useScope: 'global'})

type Review = {
  details: handler.HistoryReview
  action: {kind: 'restore'} | {kind: 'remove'; accountId: number}
}

const overview = ref<handler.DataSettings>()
const working = ref(false)
const error = ref('')
const status = ref('')
const retention = ref<number | string>(5)
const retentionValid = computed(() => typeof retention.value === 'number' && Number.isInteger(retention.value) && retention.value >= 1 && retention.value <= 100)
const review = ref<Review>()
const editing = ref<{id: number; nickname: string}>()
const locked = computed(() => working.value || !!review.value || !!editing.value)
let closed = false

const dateFormat = computed(() => new Intl.DateTimeFormat(locale.value === 'kr' ? 'ko' : locale.value, {
  dateStyle: 'medium', timeStyle: 'short',
}))

function date(timestamp: number) {
  return timestamp > 0 ? dateFormat.value.format(timestamp * 1000) : t('unknown')
}

function privateText(value: string) {
  return props.privacy === 'normal' ? value : t('hidden')
}

function accountLabel(account: db.AccountSummary) {
  return (props.privacy !== 'anonymous' && account.nickname) || t('account', {id: account.localId})
}

function messageFor(cause: unknown) {
  switch (cause instanceof Error ? cause.message : cause) {
    case 'dataReviewChanged': return 'changed'
    case 'dataBusy': return 'busy'
    case 'dataInvalidBackup': return 'invalidBackup'
    case 'dataInvalidNickname': return 'invalidNickname'
    default: return 'operation'
  }
}

async function run(operation: () => Promise<void>) {
  if (working.value || closed) return
  working.value = true
  error.value = ''
  status.value = ''
  try {
    await operation()
  } catch (cause) {
    if (closed) return
    const message = messageFor(cause)
    if (message === 'changed') {
      editing.value = undefined
      overview.value = undefined
      await load().catch(() => {})
    }
    if (!closed) error.value = message
  } finally {
    working.value = false
  }
}

async function load() {
  const result = await GetDataSettings()
  if (!closed) {
    overview.value = result
    retention.value = result.safetyRetention
  }
}

async function exportBackup(accountId?: number) {
  if (locked.value) return
  await run(async () => {
    const saved = accountId === undefined ? await ExportHistoryBackup() : await ExportHistoryAccountBackup(accountId)
    if (saved && !closed) status.value = 'exported'
  })
}

async function copyUid(uid: string) {
  if (locked.value || props.privacy !== 'normal') return
  await run(async () => {
    if (!await ClipboardSetText(uid)) throw Error('clipboard failed')
    if (!closed && props.privacy === 'normal') status.value = 'uidCopied'
  })
}

async function saveRetention() {
  if (locked.value || !retentionValid.value || typeof retention.value !== 'number') return
  const keep = retention.value
  await run(async () => {
    await SetHistorySafetyRetention(keep)
    if (!closed && overview.value) {
      overview.value.safetyRetention = keep
      status.value = 'retentionSaved'
    }
  })
}

function editNickname(account: db.AccountSummary) {
  if (locked.value || props.privacy === 'anonymous') return
  error.value = ''
  status.value = ''
  editing.value = {id: account.localId, nickname: account.nickname || ''}
}

async function saveNickname() {
  if (!editing.value || props.privacy === 'anonymous') return
  const {id, nickname} = editing.value
  await run(async () => {
    await RenameHistoryAccount(id, nickname.trim())
    if (closed) return
    editing.value = undefined
    await load()
    if (!closed) status.value = 'renamed'
  })
}

watch(() => props.privacy, mode => {
  if (mode === 'anonymous') editing.value = undefined
  if (mode !== 'normal' && status.value === 'uidCopied') status.value = ''
}, {flush: 'sync'})

async function discard(ticket: string) {
  if (!ticket) return
  await DiscardHistoryReview(ticket)
}

async function prepare(action: Review['action']) {
  if (locked.value) return
  await run(async () => {
    const details = action.kind === 'restore'
      ? await PrepareHistoryRestore()
      : await PrepareHistoryAccountRemoval(action.accountId)
    if (!details?.ticket) return
    if (closed) await discard(details.ticket)
    else review.value = {action, details}
  })
}

async function cancelReview() {
  if (!review.value || working.value) return
  const {ticket} = review.value.details
  review.value = undefined
  await run(() => discard(ticket))
}

async function confirm() {
  if (!review.value || working.value || closed) return
  const {ticket} = review.value.details
  review.value = undefined
  await run(async () => {
    try {
      await ConfirmHistoryReview(ticket)
    } catch (cause) {
      await discard(ticket).catch(() => {})
      throw cause
    }
    // Restore can remap local IDs. Reinitialize selection and all cached views together.
    overview.value = undefined
    WindowReloadApp()
  })
}

onMounted(() => void run(load))
onBeforeUnmount(() => {
  closed = true
  editing.value = undefined
  const pending = review.value
  review.value = undefined
  if (pending) void discard(pending.details.ticket).catch(() => {})
})
</script>

<template>
  <div class="data-settings">
    <p v-if="error" role="alert">{{ t(error) }}</p>
    <p v-if="status" role="status">{{ t(status) }}</p>
    <p v-if="!overview && working" role="status">{{ t('loading') }}</p>
    <div v-if="error && !working && !review && !editing">
      <button type="button" class="action-button" @click="run(load)">{{ t('retry') }}</button>
    </div>
    <template v-if="overview">
      <dl class="data-facts">
        <dt>{{ t('database') }}</dt>
        <dd v-if="privacy === 'normal'"><bdi>{{ overview.location.path }}</bdi></dd>
        <dd v-else class="detail-note">{{ t('databasePrivate', {mode: workspaceText(`workspace.${privacy}`), normal: workspaceText('workspace.normal')}) }}</dd>
        <template v-if="privacy === 'normal' && overview.location.legacyPath">
          <dt>{{ t('legacy') }}</dt><dd><bdi>{{ overview.location.legacyPath }}</bdi></dd>
        </template>
      </dl>
      <p v-if="overview.location.legacyMode === 'active'" class="detail-note">{{ t('legacyActive') }}</p>
      <p v-else-if="overview.location.legacyMode === 'separate'" class="detail-note">{{ t('legacySeparate') }}</p>
      <p class="detail-note">{{ t('backupHelp') }}</p>
      <div class="data-actions">
        <button v-if="privacy === 'normal'" type="button" class="action-button" :disabled="locked" @click="!locked && run(OpenHistoryDirectory)">{{ t('openDirectory') }}</button>
        <button type="button" class="action-button" :disabled="locked" @click="exportBackup()">{{ t('export') }}</button>
        <button type="button" class="action-button" :disabled="locked" @click="prepare({kind: 'restore'})">{{ t('restore') }}</button>
      </div>
      <form class="data-card" @submit.prevent="saveRetention">
        <label>{{ t('retention') }}<input type="number" :value="retention" @input="retention = ($event.target as HTMLInputElement).valueAsNumber" min="1" max="100" step="1" required :disabled="locked" aria-describedby="history-retention-help"></label>
        <p id="history-retention-help" class="detail-note">{{ t('retentionHelp') }}</p>
        <div class="data-actions">
          <button type="submit" class="action-button" :disabled="locked || !retentionValid || retention === overview.safetyRetention">{{ t('save') }}</button>
        </div>
      </form>
      <h3>{{ t('accounts') }}</h3>
      <p v-if="!overview.accounts?.length" class="detail-note">{{ t('empty') }}</p>
      <div v-for="account in overview.accounts" :key="account.localId" class="data-card">
        <h4><bdi>{{ accountLabel(account) }}</bdi></h4>
        <dl class="data-facts">
          <dt>{{ t('uid') }}</dt><dd><bdi>{{ privateText(account.uid) }}</bdi>
            <button v-if="privacy === 'normal'" type="button" class="action-button copy-uid" :disabled="locked" @click="copyUid(account.uid)">{{ t('copyUid') }}</button>
          </dd>
          <dt>{{ t('server') }}</dt><dd>{{ account.server }}</dd>
          <dt>{{ t('pulls') }}</dt><dd>{{ account.pullCount }}</dd>
          <dt>{{ t('firstPull') }}</dt><dd>{{ date(account.firstPull) }}</dd>
          <dt>{{ t('lastPull') }}</dt><dd>{{ date(account.lastPull) }}</dd>
          <dt>{{ t('checked') }}</dt><dd>{{ date(account.checkedAt) }}</dd>
          <template v-if="account.checkedAt > 0">
            <dt>{{ t('added') }}</dt><dd>{{ account.addedCount }}</dd>
          </template>
        </dl>
        <form v-if="privacy !== 'anonymous' && editing?.id === account.localId" class="data-card" @submit.prevent="saveNickname">
          <label>{{ t('nickname') }}<input v-model="editing.nickname" type="text" :disabled="working" autocomplete="off"></label>
          <p class="detail-note">{{ t('nicknameHelp') }}</p>
          <div class="data-actions">
            <button type="button" class="action-button" :disabled="working" @click="editing = undefined">{{ t('cancel') }}</button>
            <button type="submit" class="action-button" :disabled="working">{{ t('save') }}</button>
          </div>
        </form>
        <div v-else class="data-actions">
          <button v-if="privacy !== 'anonymous'" type="button" class="action-button" :disabled="locked" @click="editNickname(account)">{{ t('rename') }}</button>
          <button type="button" class="action-button" :disabled="locked" @click="exportBackup(account.localId)">{{ t('exportAccount') }}</button>
          <button type="button" class="action-button" :disabled="locked" @click="prepare({kind: 'remove', accountId: account.localId})">{{ t('remove') }}</button>
        </div>
        <template v-if="review?.action.kind === 'remove' && review.action.accountId === account.localId">
          <section class="data-card data-review" aria-labelledby="history-remove-review">
            <h4 id="history-remove-review">{{ t('removeReview') }}</h4>
            <p>{{ t('removeWarning') }}</p>
            <p>{{ t('safety') }}</p>
            <dl class="data-facts">
              <dt>{{ t('current') }}</dt><dd>{{ t('totals', {accounts: review.details.currentAccounts, pulls: review.details.currentPulls}) }}</dd>
              <dt>{{ t('removed') }}</dt><dd>{{ t('totals', {accounts: review.details.accounts, pulls: review.details.pulls}) }}</dd>
            </dl>
            <div class="data-actions">
              <button type="button" class="action-button" :disabled="working" @click="cancelReview">{{ t('cancel') }}</button>
              <button type="button" class="action-button data-danger" :disabled="working" @click="confirm">{{ t('confirmRemove') }}</button>
            </div>
          </section>
        </template>
      </div>
      <section v-if="review?.action.kind === 'restore'" class="data-card data-review" aria-labelledby="history-restore-review">
        <h4 id="history-restore-review">{{ t('restoreReview') }}</h4>
        <p>{{ t(review.details.accountOnly ? 'accountRestoreWarning' : 'restoreWarning') }}</p>
        <p>{{ t('safety') }}</p>
        <dl class="data-facts">
          <dt>{{ t(review.details.accountOnly ? 'currentAccount' : 'current') }}</dt><dd>{{ t('totals', {accounts: review.details.currentAccounts, pulls: review.details.currentPulls}) }}</dd>
          <dt>{{ t('incoming') }}</dt><dd>{{ t('totals', {accounts: review.details.accounts, pulls: review.details.pulls}) }}</dd>
        </dl>
        <div class="data-actions">
          <button type="button" class="action-button" :disabled="working" @click="cancelReview">{{ t('cancel') }}</button>
          <button type="button" class="action-button data-danger" :disabled="working" @click="confirm">{{ t(review.details.accountOnly ? 'confirmAccountRestore' : 'confirmRestore') }}</button>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.data-settings,.data-card {display:grid;gap:8px;min-width:0;}
.data-card {padding:10px;border:1px solid var(--ui-border);border-radius:8px;}
.data-settings h3,.data-card h4 {font-weight:650;color:var(--ui-text);overflow-wrap:anywhere;}
.data-actions {display:flex;flex-wrap:wrap;gap:8px;}
.data-facts {display:grid;grid-template-columns:minmax(0,1fr) minmax(0,2fr);gap:4px 12px;}
.data-facts dd {margin:0;overflow-wrap:anywhere;color:var(--ui-text);}
.data-card label {display:grid;gap:4px;}
.data-card input {width:100%;padding:6px 8px;border:1px solid var(--ui-control-border);border-radius:6px;background:var(--ui-input);color:var(--ui-text);}
.data-review {border-color:var(--ui-danger,var(--ui-border));}
.copy-uid {margin-inline-start:8px;}
.data-danger {color:var(--ui-danger,var(--ui-text));}
</style>
