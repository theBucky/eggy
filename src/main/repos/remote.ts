function webOriginOf(url: URL): string | undefined {
  if (url.protocol === 'https:' || url.protocol === 'http:') {
    return url.origin
  }

  if (url.protocol === 'ssh:' || url.protocol === 'git:') {
    return `https://${url.hostname}`
  }

  return undefined
}

function commitRouteOf(hostname: string): string {
  if (hostname === 'bitbucket.org') {
    return 'commits'
  }

  if (hostname.endsWith('.googlesource.com')) {
    return '+'
  }

  return 'commit'
}

type Pages = { repo: string; commits: string }

export function pagesOf(remote: string): Pages | undefined {
  const scp = /^(?:[^@/]+@)?([^/:]+):(?!\/\/)(.+)$/.exec(remote)
  const url = URL.parse(scp ? `ssh://${scp[1]}/${scp[2]}` : remote)

  if (url === null) {
    return undefined
  }

  const origin = webOriginOf(url)

  if (origin === undefined) {
    return undefined
  }

  const repo = origin + url.pathname.replace(/(\.git)?\/?$/, '')

  return { repo, commits: `${repo}/${commitRouteOf(url.hostname)}/` }
}
