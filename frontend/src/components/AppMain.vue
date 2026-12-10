<script setup lang="ts">
import PoolMain from "./PoolMain.vue";
import PoolRadio from "./PoolRadio.vue";

import {nextTick, ref} from 'vue'
import {usePoolStore} from '../store/poolStore'
import {useThemeStore} from '../store/themeStore'
import {useUserStore} from '../store/userStore'

const poolStore = usePoolStore()
const theme = useThemeStore()
const users = useUserStore()
const content = ref<HTMLElement>()

async function showAllPools() {
  theme.updateHideUnusedPools(false)
  await nextTick()
  content.value?.focus()
}
</script>

<template>
  <div class="dashboard-shell">
    <nav v-if="users.userId && poolStore.poolTypes.length" class="pool-navigation" :aria-label="$t('dashboard.procurement')">
      <p class="eyebrow">{{ $t('dashboard.procurement') }}</p>
      <PoolRadio v-for="poolType in poolStore.poolTypes" :key="poolType" :poolType="poolType"/>
      <div v-if="poolStore.hiddenPoolCount" class="pool-navigation-filter">
        <p>{{ $t('dashboard.hiddenPools', {count: poolStore.hiddenPoolCount}) }}</p>
        <button type="button" class="text-link" @click="showAllPools">{{ $t('dashboard.showAllPools') }}</button>
      </div>
    </nav>
    <main ref="content" class="dashboard-content" tabindex="-1">
      <PoolMain :key="`${users.userId}:${poolStore.poolType}`" @show-all-pools="showAllPools"/>
    </main>
  </div>
</template>
