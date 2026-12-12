<script setup lang="ts">
import {computed, ref} from 'vue'
import SavedConnection from './SavedConnection.vue'
import {useImportStore} from '../store/importStore'
import {useUserStore} from '../store/userStore'

const flow = useImportStore()
const userStore = useUserStore()
const forgetVisible = ref(false)
const selected = computed(() => userStore.userList.find(user => user.id === userStore.userId))
</script>
<template>
  <el-dropdown v-if="selected" trigger="click" style="--wails-draggable:no-drag">
    <button type="button" class="account-button" :aria-label="$t('guide.switchAccount')">{{ $t(`server.${selected.server}`) }} · {{ selected.uid }} <span aria-hidden="true">⌄</span></button>
    <template #dropdown><el-dropdown-menu>
      <el-dropdown-item v-for="user in userStore.userList" :key="user.id" @click="userStore.updateUserId(user.id)">
        <span>{{ user.id === userStore.userId ? '✓ ' : '' }}{{ $t(`server.${user.server}`) }} · {{ user.uid }}</span>
      </el-dropdown-item>
      <el-dropdown-item divided :disabled="flow.visible || flow.preparing" @click="flow.openUpdate(true, selected.id, 'add-account')">
        {{ $t('importReview.addAccount') }}
      </el-dropdown-item>
      <el-dropdown-item :disabled="flow.visible || flow.reviewBlocked" @click="forgetVisible = true">
        {{ $t('savedConnection.forget') }}
      </el-dropdown-item>
    </el-dropdown-menu></template>
  </el-dropdown>
  <SavedConnection v-model="forgetVisible" :locked="flow.visible || flow.reviewBlocked" @forgotten="flow.forgetConnection()"/>
</template>
