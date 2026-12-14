import {onMounted, ref} from 'vue'
import {GetLatestVersion, GetVersion} from '../../wailsjs/go/handler/App'
import {newerStableRelease, releasesPage} from './releaseVersion'

export function useReleaseStatus() {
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

  return {version, update, releases}
}
