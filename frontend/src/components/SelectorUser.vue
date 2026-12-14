<script setup lang="ts">
import {computed, ref} from 'vue'
import {HasSavedConnection} from '../../wailsjs/go/handler/App'
import SavedConnection from './SavedConnection.vue'
import {useImportStore} from '../store/importStore'
import {useUserStore} from '../store/userStore'

import type {PrivacyMode} from '../utils/workspacePreferences'

const props = withDefaults(defineProps<{privacy?: PrivacyMode}>(), {privacy: 'normal'})

const flow = useImportStore()
const userStore = useUserStore()
const forgetVisible = ref(false)
const hasSavedConnection = ref(false)
const selectedIndex = computed(() => userStore.userList.findIndex(user => user.id === userStore.userId))
const selected = computed(() => userStore.userList[selectedIndex.value])

function accountLabel(user: typeof userStore.userList[number], fallback: string) {
  if (props.privacy === 'anonymous') return fallback
  if (props.privacy === 'hideUid') return user.nickname || fallback
  return user.nickname ? `${user.uid} · ${user.nickname}` : String(user.uid)
}
let savedConnectionCheck = 0

async function checkSavedConnection(open: boolean) {
  const check = ++savedConnectionCheck
  hasSavedConnection.value = false
  if (!open) return
  const exists = await HasSavedConnection().catch(() => false)
  if (check === savedConnectionCheck) hasSavedConnection.value = exists
}
</script>
<template>
  <el-dropdown v-if="selected" trigger="click" style="--wails-draggable:no-drag" @visible-change="checkSavedConnection">
    <button type="button" class="account-button">
      <span class="sr-only">{{ $t('guide.switchAccount') }}. </span>
      <span class="account-label">{{ $t(`server.${selected.server}`) }} · <bdi>{{ accountLabel(selected, $t('workspace.privateAccount', {number: selectedIndex + 1})) }}</bdi></span>
      <span aria-hidden="true">⌄</span>
    </button>
    <template #dropdown><el-dropdown-menu>
      <el-dropdown-item v-for="(user, index) in userStore.userList" :key="user.id" @click="userStore.updateUserId(user.id)">
        <span>
          {{ user.id === userStore.userId ? '✓ ' : '' }}{{ $t(`server.${user.server}`) }} · <bdi>{{ accountLabel(user, $t('workspace.privateAccount', {number: index + 1})) }}</bdi>
        </span>
      </el-dropdown-item>
      <el-dropdown-item divided :disabled="flow.visible || flow.preparing" @click="flow.openUpdate(true, selected.id, 'add-account')">
        {{ $t('importReview.addAccount') }}
      </el-dropdown-item>
      <el-dropdown-item v-if="hasSavedConnection" :disabled="flow.visible || flow.reviewBlocked" @click="forgetVisible = true">
        {{ $t('savedConnection.forget') }}
      </el-dropdown-item>
    </el-dropdown-menu></template>
  </el-dropdown>
  <SavedConnection v-model="forgetVisible" :locked="flow.visible || flow.reviewBlocked"/>
</template>
