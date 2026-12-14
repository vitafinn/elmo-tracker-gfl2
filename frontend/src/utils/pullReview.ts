import type {handler} from '../../wailsjs/go/models'
import type {BannerTarget} from './bannerTargets'

export type PullTargetResult = handler.BannerTargetResult
export type ReviewBanner = {banner: BannerTarget; pull: PullTargetResult}
export type ReviewCatalog = Map<number, Map<string, ReviewBanner>>

export function isSelectorReviewPool(poolType: number) {
  return [6, 7, -6, -7].includes(poolType)
}

export function isRecordedPullId(id: string) {
  return typeof id === 'string' && /^[1-9]\d*$/.test(id)
}

export function indexReviewBanners(banners: readonly BannerTarget[]) {
  const records = new Map<string, ReviewBanner>()
  for (const banner of banners) {
    for (const pull of banner.results ?? []) {
      if (isRecordedPullId(pull.recordId)) records.set(`${banner.bannerId}:${pull.recordId}`, {banner, pull})
    }
  }
  return records
}

export function findReviewBanner(catalog: ReviewCatalog, poolType: number, bannerId: number, id: string, itemId: number) {
  const match = catalog.get(poolType)?.get(`${bannerId}:${id}`)
  return match?.pull.itemId === itemId ? match : undefined
}

export function eligibleReviewPull(pull: PullTargetResult) {
  return pull.eligible === true && pull.outcome !== 'beforeSelector' && isRecordedPullId(pull.recordId)
}

export function standardNoGuaranteeAction(poolType: number, batch: boolean, pull: PullTargetResult, targetId: number) {
  if (poolType !== 1 || batch || !eligibleReviewPull(pull) || targetId <= 0 || targetId !== pull.targetId || targetId !== pull.itemId) return
  if (pull.noGuaranteeConfirmed === true) return 'clearNoGuarantee'
  if (pull.canConfirmNoGuarantee === true && pull.outcome === 'unknown') return 'confirmNoGuarantee'
}

export function reviewRun(pulls: readonly PullTargetResult[], start: string) {
  // The backend supplies oldest-first order, including the numeric ID tie-break within each second.
  const from = pulls.findIndex(pull => pull.recordId === start)
  if (from < 0) return []
  let to = from
  while (to < pulls.length && eligibleReviewPull(pulls[to])) to++
  return pulls.slice(from, to)
}

export function reviewBounds(pulls: readonly PullTargetResult[], anchor: string) {
  const index = pulls.findIndex(pull => pull.recordId === anchor && eligibleReviewPull(pull))
  if (index < 0) return {starts: [], ends: []}
  let first = index
  while (first > 0 && eligibleReviewPull(pulls[first - 1])) first--
  const run = reviewRun(pulls, pulls[first].recordId)
  return {
    starts: run.slice(0, Math.min(index - first + 1, run.length - 1)),
    ends: run.slice(index - first),
  }
}

export function reviewRange(pulls: readonly PullTargetResult[], anchor: string, batch: boolean, start: string, end: string) {
  if (!pulls.some(pull => pull.recordId === anchor && eligibleReviewPull(pull))) return []
  if (!batch) return reviewRun(pulls, anchor).slice(0, 1)
  const {starts, ends} = reviewBounds(pulls, anchor)
  if (!starts.some(pull => pull.recordId === start) || !ends.some(pull => pull.recordId === end)) return []
  const run = reviewRun(pulls, start)
  const to = run.findIndex(pull => pull.recordId === end)
  return to < 1 ? [] : run.slice(0, to + 1)
}

export function matchesReviewResults(ids: readonly string[], results: readonly PullTargetResult[] | null | undefined) {
  return results?.length === ids.length && results.every((result, index) => result.recordId === ids[index])
}
