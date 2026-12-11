<script setup lang="ts">
import {onMounted, ref} from 'vue'
import {GetLatestVersion, GetVersion} from '../../wailsjs/go/handler/App'
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime'
import {newerStableRelease, releasesPage} from '../utils/releaseVersion'

const version = ref('dev')
const update = ref('')
const releases = releasesPage(import.meta.env.VITE_REPOSITORY_URL || '')

onMounted(async () => {
  try {
    version.value = await GetVersion() || 'dev'
    if (releases && version.value !== 'dev') {
      update.value = newerStableRelease(version.value, await GetLatestVersion())
    }
  } catch {
    // Keep the current version and Releases link available if the check fails.
  }
})
</script>

<template>
  <div class="version-controls">
    <span class="version-number" :title="$t('release.current', {version})">
      <span class="sr-only">{{ $t('release.current', {version}) }}</span>
      <span aria-hidden="true">{{ version }}</span>
    </span>
    <span v-if="releases" aria-live="polite">
      <button
        type="button"
        class="release-control"
        :class="{'update-available': update}"
        :aria-label="update ? $t('release.availableVersion', {version: update}) : undefined"
        @click="BrowserOpenURL(releases)"
      >
        {{ $t(update ? 'release.available' : 'release.releases') }} <span aria-hidden="true">↗</span>
      </button>
    </span>
  </div>
</template>

<style scoped>
.version-controls {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-inline-start: 10px;
  font-size: calc(12px * var(--text-scale));
  font-weight: 400;
  letter-spacing: normal;
}

.version-number {
  max-inline-size: 12ch;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--ui-muted);
  font-variant-numeric: tabular-nums;
}

.release-control {
  --wails-draggable: no-drag;
  padding: 3px 6px;
  border: 1px solid transparent;
  border-radius: 5px;
  color: var(--ui-muted);
  cursor: pointer;
}

.release-control:hover {
  color: var(--ui-action);
  text-decoration: underline;
}

.update-available {
  border-color: var(--ui-control-border);
  color: var(--ui-action);
  background: var(--ui-selected);
  font-weight: 650;
}

@media (max-width: 1250px) {
  .version-controls {
    display: grid;
    gap: 0;
    justify-items: start;
    margin-inline-start: 6px;
  }
}
</style>
