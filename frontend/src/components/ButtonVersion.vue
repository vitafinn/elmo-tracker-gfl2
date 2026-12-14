<script setup lang="ts">
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime'

defineProps<{version: string; update: string; releases: string}>()
</script>

<template>
  <div class="version-controls">
    <span class="version-number" :title="$t('release.current', {version})">
      {{ $t('release.current', {version}) }}
    </span>
    <button
      v-if="releases"
      type="button"
      class="release-control"
      :class="{'update-available': update}"
      :aria-label="update ? $t('release.availableVersion', {version: update}) : undefined"
      @click="BrowserOpenURL(releases)"
    >
      {{ $t(update ? 'release.available' : 'release.releases') }} <span aria-hidden="true">↗</span>
    </button>
  </div>
</template>

<style scoped>
.version-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
}

.version-number {
  overflow-wrap: anywhere;
  font-variant-numeric: tabular-nums;
}

.release-control {
  padding: 5px 10px;
  border: 1px solid var(--ui-control-border);
  border-radius: 6px;
  color: var(--ui-action);
  cursor: pointer;
}

.release-control:hover {
  background: var(--ui-selected);
  text-decoration: underline;
}

.update-available {
  background: var(--ui-selected);
  font-weight: 650;
}
</style>
