<script setup lang="ts">
import {ref} from 'vue'
import {useLangStore} from '../store/langStore'

const langOptions = [
  {label: '简体中文', value: 'zh-CN'},
  {label: '繁體中文', value: 'zh-TW'},
  {label: 'English', value: 'en'},
  {label: '日本語', value: 'ja'},
  {label: '한국어', value: 'kr'},
]
const langStore = useLangStore()
const updating = ref(false)

async function changeLanguage(event: Event) {
  const select = event.target as HTMLSelectElement
  updating.value = true
  try {
    await langStore.updateLang(select.value)
  } finally {
    select.value = langStore.lang || 'en'
    updating.value = false
  }
}
</script>

<template>
  <label class="settings-language">
    <span>{{ $t('appearance.language') }}</span>
    <select :value="langStore.lang || 'en'" :disabled="updating" @change="changeLanguage">
      <option v-for="lang in langOptions" :key="lang.value" :value="lang.value" :lang="lang.value === 'kr' ? 'ko' : lang.value">
        {{ lang.label }}
      </option>
    </select>
  </label>
</template>
