import {onBeforeUnmount, onMounted} from 'vue'
import {WindowGetSize, WindowIsMaximised, WindowIsNormal, WindowMaximise, WindowSetSize} from '../../wailsjs/runtime/runtime'
import {readWindowPreference, saveWindowPreference} from './workspacePreferences'

export function useWindowPreference() {
  const saved = readWindowPreference()
  let normalSize = saved && {w: saved.w, h: saved.h}
  let timer: ReturnType<typeof setTimeout> | undefined
  let revision = 0

  async function remember(current: number) {
    try {
      const maximized = await WindowIsMaximised()
      const size = !maximized && await WindowIsNormal() ? await WindowGetSize() : undefined
      if (current !== revision) return
      if (size && size.w >= 960 && size.h >= 600) normalSize = size
      if (normalSize && (size || maximized)) saveWindowPreference({...normalSize, maximized})
    } catch {
      // The native runtime may be closing or unavailable in a web preview.
    }
  }

  function resized() {
    clearTimeout(timer)
    const current = ++revision
    timer = setTimeout(() => void remember(current), 150)
  }

  onMounted(() => {
    if (!('runtime' in window)) return
    if (saved) {
      WindowSetSize(saved.w, saved.h)
      if (saved.maximized) WindowMaximise()
    } else {
      void remember(revision)
    }
    window.addEventListener('resize', resized)
  })

  onBeforeUnmount(() => {
    window.removeEventListener('resize', resized)
    clearTimeout(timer)
    revision++
  })
}
