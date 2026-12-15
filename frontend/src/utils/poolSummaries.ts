import type {handler} from '../../wailsjs/go/models'

export const STARTER_CAP = 50
export type StarterPoolInfo = handler.PoolInfo & {starterUncertain?: boolean}

export function starterProgress(info: StarterPoolInfo) {
  // PoolInfo lists 5★ records newest first. Count on the oldest row is its pull position.
  const records = info.recordList ?? []
  const first = records[records.length - 1]
  const {totalCount: total, rank5Count} = info
  const uncertain = info.starterUncertain === true || !isCount(total) || total > STARTER_CAP ||
    (total === STARTER_CAP && (!isCount(rank5Count) || rank5Count === 0))
  const remaining = uncertain ? null : STARTER_CAP - total
  const firstAt = first && !uncertain && !first.SequenceEstimated && isCount(first.Count) &&
    first.Count > 0 && first.Count <= total && records.length === info.rank5Count ? first.Count : null

  return {remaining, first, firstAt}
}

function isCount(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value >= 0
}

export function standardRate(info: handler.PoolInfo) {
  const {targetWins: wins, targetAttempts: attempts} = info
  if (!isCount(wins) || !isCount(attempts) || wins > attempts) return null
  return {wins, attempts, misses: attempts - wins, rate: attempts > 0 ? wins / attempts : null}
}

const counts = () => ({wins: 0, misses: 0, guaranteed: 0, unknown: 0, unselected: 0, beforeSelector: 0})
type Counts = ReturnType<typeof counts>
type Target = Counts & {id: number; name?: string; kind?: string}

function outcomeKey(outcome: string): keyof Counts {
  switch (outcome) {
    case 'win': return 'wins'
    case 'loss': return 'misses'
    case 'initial':
    case 'guaranteed': return 'guaranteed'
    case 'unselected': return 'unselected'
    case 'beforeSelector': return 'beforeSelector'
    default: return 'unknown'
  }
}

export function standardTargets(banners: readonly handler.BannerTargets[]) {
  const seen = new Set<string>()
  const options = new Map<number, handler.BannerTargetOption>()
  const targets = new Map<number, Target>()
  const totals = counts()
  for (const banner of banners) {
    for (const option of banner.options ?? []) {
      if (!options.has(option.id) || (!options.get(option.id)?.name && option.name)) options.set(option.id, option)
    }
    for (const result of banner.results ?? []) {
      // Keep long decimal IDs as strings and deduplicate across all returned banners.
      if (!result.recordId || seen.has(result.recordId)) continue
      seen.add(result.recordId)
      const key = outcomeKey(result.outcome)
      totals[key]++
      const id = result.targetId
      if (!isCount(id) || id === 0 || key === 'unselected' || key === 'beforeSelector') continue
      let target = targets.get(id)
      if (!target) {
        target = {id, ...counts()}
        targets.set(id, target)
      }
      target[key]++
    }
  }
  return {
    totals,
    resultCount: seen.size,
    targets: [...targets.values()].map(target => {
      const option = options.get(target.id)
      return {...target, name: option?.name, kind: option?.kind}
    }),
  }
}

export function standardDetails(info: handler.PoolInfo, summary: ReturnType<typeof standardTargets>) {
  const infoRate = standardRate(info)
  // PoolInfo can include pulls missing from the banner response (or loaded before it arrives).
  const records = info.recordList ?? []
  let classified: Pick<Counts, 'guaranteed' | 'unselected'> | undefined
  if (isCount(info.rank5Count) && summary.resultCount === info.rank5Count) {
    classified = summary.totals
  } else if (isCount(info.rank5Count) && records.length === info.rank5Count && records.every(record => record.Outcome)) {
    classified = counts()
    for (const record of records) {
      const key = outcomeKey(record.Outcome)
      if (key === 'guaranteed' || key === 'unselected') classified[key]++
    }
  }
  return {
    wins: infoRate?.wins,
    misses: infoRate?.misses,
    guaranteed: classified?.guaranteed,
    unknown: isCount(info.unknownOutcomes) ? info.unknownOutcomes : undefined,
    unselected: classified?.unselected,
    beforeSelector: isCount(info.beforeSelectorCount) ? info.beforeSelectorCount : undefined,
  }
}
