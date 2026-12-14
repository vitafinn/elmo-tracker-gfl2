import type {handler} from '../../wailsjs/go/models'
import {timingEstimate} from './luck.ts'

export type PullDistributionRecord = Pick<handler.DisplayRecord, 'PoolType' | 'Count' | 'SequenceEstimated'>

const bucketSize = 10

export function buildPullDistribution(
  poolType: number | undefined,
  records: readonly PullDistributionRecord[] | null | undefined,
) {
  if (poolType === undefined || !records?.length) return null
  const hardCap = timingEstimate(poolType, 1)?.hard
  if (!hardCap) return null

  const buckets = Array.from({length: Math.ceil(hardCap / bucketSize)}, (_, index) => ({
    from: index * bucketSize + 1,
    to: Math.min((index + 1) * bucketSize, hardCap),
    frequency: 0,
  }))
  let included = 0
  let omitted = 0
  let peak = 0

  // In supported pools, the full overview record list contains completed 5★ sequences.
  for (const {PoolType, Count, SequenceEstimated} of records) {
    if (PoolType !== poolType) continue
    if (SequenceEstimated || !Number.isInteger(Count) || Count < 1 || Count > hardCap) {
      omitted++
      continue
    }
    const bucket = buckets[Math.floor((Count - 1) / bucketSize)]
    bucket.frequency++
    peak = Math.max(peak, bucket.frequency)
    included++
  }

  return included || omitted ? {buckets, included, omitted, peak} : null
}
