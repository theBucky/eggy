import { readdir } from 'node:fs/promises'
import { join } from 'node:path'
import type { Repo } from '$shared/repos'
import { git } from './git'
import { readTracking } from './tracking'

async function readRepo(path: string): Promise<Repo | undefined> {
  // Upstream config survives a missing local ref, where `@{upstream}` fails.
  const [commonDir, heads] = await Promise.all([
    git(path, ['rev-parse', '--path-format=absolute', '--git-common-dir']),
    git(path, [
      'for-each-ref',
      '--format=%(HEAD)%(refname:lstrip=2) %(upstream:short)',
      'refs/heads'
    ])
  ])

  const [, branch, upstream] = /^\*(\S+) (\S+)$/m.exec(heads.stdout) ?? []

  if (branch === undefined || upstream === undefined) {
    return undefined
  }

  return {
    path,
    commonDir: commonDir.stdout.trim(),
    branch,
    upstream,
    ...(await readTracking(path))
  }
}

async function findRepos(dir: string): Promise<Array<string>> {
  const entries = await readdir(dir, { withFileTypes: true }).catch(() => [])

  if (entries.some((entry) => entry.name === '.git')) {
    return [dir]
  }

  const nested = await Promise.all(
    entries.flatMap((entry) =>
      entry.isDirectory() && !entry.name.startsWith('.') && entry.name !== 'node_modules'
        ? [findRepos(join(dir, entry.name))]
        : []
    )
  )

  return nested.flat()
}

export async function scanRepos(root: string): Promise<Array<Repo>> {
  const queue = (await findRepos(root)).entries()
  const repos: Array<Repo | undefined> = []

  await Promise.all(
    Array.from({ length: 16 }, async () => {
      for (const [index, path] of queue) {
        repos[index] = await readRepo(path)
      }
    })
  )

  return repos.filter((repo) => repo !== undefined)
}
