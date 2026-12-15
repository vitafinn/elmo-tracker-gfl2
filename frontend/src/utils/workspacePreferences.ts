export function readPreference(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

export function writePreference(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    // The current session remains usable when storage is unavailable.
  }
}

export const privacyModes = ['normal', 'hideUid', 'anonymous'] as const
export type PrivacyMode = typeof privacyModes[number]

const privacyKey = 'workspace.privacy'

export function readPrivacyPreference(): PrivacyMode {
  const value = readPreference(privacyKey)
  if (value === 'true' || value === 'anonymous') return 'anonymous'
  if (value === 'hideUid') return 'hideUid'
  return 'normal'
}

export function savePrivacyPreference(mode: PrivacyMode) {
  writePreference(privacyKey, mode)
}

export function readPoolPreference(userId: number | undefined): number | undefined {
  if (!userId) return
  const value = readPreference(`workspace.pool.${userId}`)
  if (value === null || !/^-?\d+$/.test(value)) return
  const pool = Number(value)
  return Number.isSafeInteger(pool) ? pool : undefined
}

export function savePoolPreference(userId: number | undefined, pool: number | undefined) {
  if (userId) writePreference(`workspace.pool.${userId}`, pool === undefined ? '' : String(pool))
}

export function readRecentPools(userId: number): number[] {
  const selected = readPoolPreference(userId)
  const saved = readPreference(`workspace.recentPools.${userId}`) ?? ''
  const recent = saved.split(',').filter(value => /^-?\d+$/.test(value)).map(Number).filter(Number.isSafeInteger)
  return [...new Set(selected === undefined ? recent : [selected, ...recent])]
}

export function saveRecentPools(userId: number, pools: number[]) {
  writePreference(`workspace.recentPools.${userId}`, pools.join(','))
}

const windowPreferenceKey = 'workspace.window'

export type WindowPreference = {w: number; h: number; maximized: boolean}

export function readWindowPreference(): WindowPreference | undefined {
  const value = readPreference(windowPreferenceKey)
  if (!value) return
  try {
    const {w, h, maximized} = JSON.parse(value)
    if (!Number.isSafeInteger(w) || w < 960 || !Number.isSafeInteger(h) || h < 600 ||
        typeof maximized !== 'boolean') return
    return {w, h, maximized}
  } catch {
    return undefined
  }
}

export function saveWindowPreference(value: WindowPreference) {
  writePreference(windowPreferenceKey, JSON.stringify(value))
}

function isShortcut(event: KeyboardEvent, key: string): boolean {
  return event.key.toLowerCase() === key && (event.ctrlKey || event.metaKey) && !event.shiftKey && !event.altKey &&
    !event.repeat && !event.isComposing && !event.defaultPrevented
}

export function isSettingsShortcut(event: KeyboardEvent): boolean {
  return isShortcut(event, ',')
}

export function isHistorySearchShortcut(event: KeyboardEvent): boolean {
  return isShortcut(event, 'f')
}
