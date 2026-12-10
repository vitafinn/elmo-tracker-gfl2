<script setup lang="ts">
import {useImportStore} from '../store/importStore'

defineProps<{review?: boolean}>()
const flow = useImportStore()
</script>

<template>
  <el-button type="primary" :loading="flow.preparing" :disabled="flow.reviewBlocked" @click="flow.prepareReview()">
    {{ $t(flow.preparing ? 'importReview.preparing' : review ? 'importReview.title' : 'guide.sync') }}
  </el-button>
</template>
