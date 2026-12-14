<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {appearancePreviewMessages} from '../i18n/appearancePreview'
import {portraitSizeMin, portraitSizeMax, portraitSizeStep} from '../store/themeStore'

const size = defineModel<number>('size', {required: true})
const names = defineModel<boolean>('names', {required: true})
const {locale} = useI18n()
const labels = computed(() => appearancePreviewMessages[locale.value] ?? appearancePreviewMessages.en)
</script>

<template>
  <div class="appearance-portrait-controls">
    <label class="appearance-field">
      <span class="appearance-portrait-size-label">
        {{ labels.portraitSize }}
        <span aria-hidden="true">{{ size }} px</span>
      </span>
      <input v-model.number="size" type="range" :min="portraitSizeMin" :max="portraitSizeMax"
        :step="portraitSizeStep" :aria-valuetext="`${size} px`">
    </label>
    <label class="appearance-portrait-name-option">
      <input v-model="names" type="checkbox">
      {{ labels.showPortraitNames }}
    </label>
  </div>
</template>
