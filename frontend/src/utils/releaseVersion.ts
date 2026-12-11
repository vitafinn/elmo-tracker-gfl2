const semanticVersion = /^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$/

function parseVersion(value: string) {
  const match = semanticVersion.exec(value)
  if (!match || match[0] !== value || match[4]?.split('.').some(identifier => /^0[0-9]+$/.test(identifier))) return null
  return {core: match.slice(1, 4), prerelease: match[4]}
}

export function releasesPage(repository: string): string {
  const match = /^https:\/\/github\.com\/[A-Za-z0-9-]+\/([A-Za-z0-9_.-]+)\/?$/.exec(repository)
  if (!match || match[0] !== repository || match[1] === '.' || match[1] === '..') return ''
  return repository.replace(/\/$/, '') + '/releases'
}

export function newerStableRelease(current: string, latest: string): string {
  const installed = parseVersion(current)
  const candidate = parseVersion(latest)
  if (!installed || !candidate || candidate.prerelease) return ''

  for (const [index, part] of candidate.core.entries()) {
    const previous = installed.core[index]
    if (part.length !== previous.length) return part.length > previous.length ? latest : ''
    if (part !== previous) return part > previous ? latest : ''
  }
  return installed.prerelease ? latest : ''
}
