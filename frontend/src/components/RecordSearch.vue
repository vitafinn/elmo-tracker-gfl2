<script setup lang="ts">
import {ref} from 'vue'

const query = defineModel<string>({default:''})
const input = ref<HTMLInputElement | null>(null)
defineProps<{count?: number; allPulls?: boolean; scopeText?: string; compact?: boolean}>()
defineExpose({focus: () => input.value?.focus()})
</script>
<template>
 <div class="record-search" :class="{compact}">
  <label><span :class="{'sr-only':compact}">{{ $t('recordSearch.label') }}</span><input ref="input" v-model="query" type="search" :placeholder="$t(allPulls ? 'recordedPulls.placeholder' : 'recordSearch.placeholder')"></label>
  <button v-if="query" type="button" class="action-button" @click="query=''; input?.focus()">{{ $t('recordSearch.clear') }}</button>
  <p v-if="query && count !== undefined" role="status">{{ $t('recordSearch.count',{count}) }}</p>
  <small v-if="!compact">{{ scopeText ?? $t('recordSearch.scope') }}</small>
 </div>
</template>
<style scoped>
.record-search {display:flex;align-items:flex-end;flex-wrap:wrap;gap:10px 14px;color:var(--ui-muted)}
label {display:grid;gap:6px;flex:1;min-width:min(240px,100%);color:var(--ui-text)}
input {min-height:44px;width:100%;padding:10px 12px;border:1px solid var(--ui-border);border-radius:8px;background:var(--ui-input);color:var(--ui-text);font:inherit}
input:focus-visible {outline:2px solid var(--ui-focus);outline-offset:2px}
p {padding-bottom:10px} small {flex-basis:100%;font-size:.85em}
.compact label { min-width:min(12rem,100%) }
.compact input { border-color:var(--ui-control-border) }
.compact .sr-only { position:absolute; width:1px; height:1px; padding:0; margin:-1px; overflow:hidden; clip-path:inset(50%); white-space:nowrap; border:0 }
</style>
