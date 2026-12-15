import {defineStore} from 'pinia'
import {ref} from 'vue'
import {readPreference, writePreference} from '../utils/workspacePreferences.ts'

export const appearanceModes = ['elmo', 'midnight', 'jade', 'amethyst', 'rosewood', 'graphite', 'porcelain', 'contrast'] as const
export const accentModes = ['preset', 'champagne', 'sky', 'mint', 'lavender', 'rose'] as const
export const defaultAppearance = 'midnight'
export const defaultFrame = '#18212d'
export const portraitSizeMin = 40
export const portraitSizeMax = 160
export const portraitSizeStep = 4
export const defaultPortraitSize = 96
export const defaultShowPortraitNames = true
export const reviewButtonModes = ['always', 'unresolved', 'hidden'] as const
export type ReviewButtonMode = typeof reviewButtonModes[number]
export const defaultReviewButtons = 'unresolved'

export function getAppearance(mode: string | null) {
  const migrated = mode === 'slate' ? 'midnight' : mode
  return appearanceModes.find(option => option === migrated) ?? defaultAppearance
}

const getAccent = (mode: string | null) => accentModes.find(option => option === mode) ?? 'preset'
const getTextSize = (size: string | null) => size === 'large' ? 'large' : 'comfortable'
const getDensity = (value: string | null) => value === 'compact' || value === 'dense' ? 'compact' : 'comfortable'

function migrateHistoryLayout() {
  const layoutKey = 'workspace.historyLayout'
  const densityKey = 'appearanceDensity'
  let density: string | null = null
  try {
    density = localStorage.getItem(densityKey)
    const layout = localStorage.getItem(layoutKey)
    const dense = density === 'dense'
    const migratedLayout = layout === 'portraits' ? (dense ? 'grid' : 'cards')
      : layout === 'table' || (layout === null && dense) ? 'list' : null
    if (migratedLayout) localStorage.setItem(layoutKey, migratedLayout)
    if (dense) localStorage.setItem(densityKey, 'compact')
  } catch {
    // Write layout first so a failed layout write keeps the legacy density for a retry.
  }
  return getDensity(density)
}

function getPortraitSize(value: number) {
  if (!Number.isFinite(value)) return defaultPortraitSize
  const clamped = Math.min(portraitSizeMax, Math.max(portraitSizeMin, value))
  return portraitSizeMin + Math.round((clamped - portraitSizeMin) / portraitSizeStep) * portraitSizeStep
}

export const useThemeStore = defineStore('theme', () => {
  const density = ref(migrateHistoryLayout())
  const savedFrom = readPreference('themeFrom')
  const savedTo = readPreference('themeTo')
  const gradientFrom = ref(savedFrom || defaultFrame)
  const gradientTo = ref(savedTo || defaultFrame)
  const customFrame = ref(Boolean(savedFrom || savedTo))
  const savedAppearance = readPreference('appearance')
  const appearance = ref(getAppearance(savedAppearance))
  const textSize = ref(getTextSize(readPreference('textSize')))
  const accent = ref(getAccent(readPreference('appearanceAccent')))
  const savedPortraitSize = readPreference('portraitSize')
  const portraitSize = ref(getPortraitSize(savedPortraitSize?.trim() ? Number(savedPortraitSize) : defaultPortraitSize))
  const savedShowPortraitNames = readPreference('showPortraitNames')
  const showPortraitNames = ref(savedShowPortraitNames === 'false' ? false : defaultShowPortraitNames)
  const hideUnusedPools = ref(readPreference('hideUnusedPools') !== 'false')
  const savedReviewButtons = readPreference('reviewButtons')
  const reviewButtons = ref(reviewButtonModes.find(mode => mode === savedReviewButtons) ?? defaultReviewButtons)

  if (savedAppearance === 'slate') writePreference('appearance', appearance.value)

  function updateHideUnusedPools(hide: boolean) {
    writePreference('hideUnusedPools', String(hide))
    hideUnusedPools.value = hide
  }

  function apply() {
    const root = document.documentElement
    root.dataset.appearance = appearance.value
    root.dataset.accent = accent.value
    root.dataset.density = density.value
    root.style.setProperty('--text-scale', textSize.value === 'large' ? '1.15' : '1')
    root.style.setProperty('--theme-from', customFrame.value ? gradientFrom.value : '')
    root.style.setProperty('--theme-to', customFrame.value ? gradientTo.value : '')
  }

  function setPortraitSize(value: number) {
    portraitSize.value = getPortraitSize(value)
    writePreference('portraitSize', String(portraitSize.value))
  }

  function setPortraitNames(visible: boolean) {
    showPortraitNames.value = visible
    writePreference('showPortraitNames', String(visible))
  }

  function updateAppearance(mode: string, size: string, spacing = density.value, accentMode = accent.value,
    portrait?: number, showNames?: boolean, reviewMode?: ReviewButtonMode) {
    appearance.value = getAppearance(mode)
    textSize.value = getTextSize(size)
    density.value = getDensity(spacing)
    accent.value = getAccent(accentMode)
    if (portrait !== undefined) setPortraitSize(portrait)
    if (showNames !== undefined) setPortraitNames(showNames)
    if (reviewMode !== undefined) {
      reviewButtons.value = reviewMode
      writePreference('reviewButtons', reviewMode)
    }
    localStorage.setItem('appearance', appearance.value)
    localStorage.setItem('textSize', textSize.value)
    localStorage.setItem('appearanceDensity', density.value)
    localStorage.setItem('appearanceAccent', accent.value)
    apply()
  }

  function updateTheme(from: string, to: string) {
    gradientFrom.value = from
    gradientTo.value = to
    customFrame.value = true
    localStorage.setItem('themeFrom', from)
    localStorage.setItem('themeTo', to)
    apply()
  }

  function resetFrame() {
    gradientFrom.value = defaultFrame
    gradientTo.value = defaultFrame
    customFrame.value = false
    localStorage.removeItem('themeFrom')
    localStorage.removeItem('themeTo')
    apply()
  }

  apply()
  return {gradientFrom, gradientTo, customFrame, appearance, textSize, density, accent, hideUnusedPools,
    portraitSize, showPortraitNames, reviewButtons, setPortraitSize, setPortraitNames, updateTheme, resetFrame, updateAppearance, updateHideUnusedPools}
})
