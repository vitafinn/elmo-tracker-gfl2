<script setup lang="ts">
import {useImportStore} from '../store/importStore'
import {useUserStore} from '../store/userStore'

const flow = useImportStore()
const users = useUserStore()
</script>

<template>
  <footer class="app-status">
    <div role="status" class="text-sm min-w-0">
      <template v-if="flow.busy">
        {{ $t(flow.result ? 'syncSuccess.title' : 'sync.loading') }}
      </template>
      <template v-else-if="flow.reviewError || flow.error">
        <span class="text-amber-200">{{ $t(flow.reviewError ? 'guide.reviewFailed' : 'guide.failed') }}</span>
      </template>
      <template v-else-if="flow.result">{{ flow.result }} <span class="text-slate-400">· {{ flow.lastSync }}</span></template>
      <template v-else>{{ $t(users.userId ? 'guide.savedHistory' : 'guide.noAccount') }}</template>
    </div>
  </footer>
</template>
