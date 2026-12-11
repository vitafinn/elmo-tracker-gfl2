<script setup lang="ts">
import {useImportStore} from '../store/importStore'

const flow = useImportStore()
</script>

<template>
  <el-button type="primary" :loading="flow.preparing" :disabled="flow.reviewBlocked" @click="flow.prepareReview()">
    {{ $t('importReview.title') }}
  </el-button>
</template>
