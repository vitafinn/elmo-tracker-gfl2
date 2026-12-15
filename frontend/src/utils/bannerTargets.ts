import type {handler} from '../../wailsjs/go/models'

export type BannerStatus = 'active' | 'expired' | 'unknown'
export type BannerTarget = handler.BannerTargets

export const STANDARD_TARGET_POOL = 1
export const UNSELECTED_TARGET = 0
export const UNKNOWN_TARGET = -1
export const DELETE_TARGET_CHANGE = -2

export function supportsBannerTargets(poolType: number) {
  return [STANDARD_TARGET_POOL, -5, 6, 7, -6, -7].includes(poolType)
}

export function bannerStatusAt(banner: Pick<BannerTarget, 'status' | 'endTime'>, now: number): BannerStatus {
  if (banner.status === 'active') {
    return banner.endTime > 0 && banner.endTime + 1 <= now ? 'expired' : 'active'
  }
  return banner.status === 'expired' ? 'expired' : 'unknown'
}

export function nextBannerExpiry(banners: readonly Pick<BannerTarget, 'status' | 'endTime'>[], now: number) {
  let next = Infinity
  for (const banner of banners) {
    if (banner.status === 'active' && banner.endTime + 1 > now && banner.endTime > 0) {
      next = Math.min(next, banner.endTime + 1)
    }
  }
  return next === Infinity ? null : next
}

export function countPulledTargets(options: readonly Pick<BannerTarget['options'][number], 'id' | 'copies'>[]) {
  return new Set(options.filter(option => option.copies > 0).map(option => option.id)).size
}

export function createRequestGuard() {
  let revision = 0
  return () => {
    const current = ++revision
    return () => revision === current
  }
}
