const itemTypes = {doll: 10, weapon: 20} as const

type RewardKind = keyof typeof itemTypes

type RewardIconAsset = {kind: RewardKind; url: string; srcset?: string}

export function createRewardIconLookup(assets: Readonly<Record<string, string>>) {
  const byId = new Map<number, RewardIconAsset | null>()
  for (const [path, url] of Object.entries(assets)) {
    const match = /^\.\.\/assets\/rewards\/(doll|weapon)\/([1-9][0-9]*)\.webp$/.exec(path)
    if (!match || !url) continue
    const itemId = Number(match[2])
    if (!Number.isSafeInteger(itemId)) continue
    const kind = match[1] as RewardKind
    const asset: RewardIconAsset = {kind, url}
    // Optional larger artwork must belong to the same ID and kind as a known thumbnail.
    const variants = [256, 320, 384].flatMap(width => {
      const large = assets[path.replace(/\.webp$/, `.${width}w.webp`)]
      return large ? [`${large} ${width}w`] : []
    })
    if (variants.length) asset.srcset = [`${url} ${kind === 'doll' ? 96 : 128}w`, ...variants].join(', ')
    byId.set(itemId, byId.has(itemId) ? null : asset)
  }

  function findRewardIcon(itemId: unknown, itemType?: unknown) {
    if (typeof itemId !== 'number' || !Number.isSafeInteger(itemId) || itemId <= 0) return
    const asset = byId.get(itemId)
    if (asset && (itemType == null || itemType === itemTypes[asset.kind])) return asset
  }

  const hasArtwork = Array.from(byId.values()).some(asset => asset !== null)
  return Object.assign(findRewardIcon, {hasArtwork})
}
