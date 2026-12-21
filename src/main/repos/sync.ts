import { existsSync } from 'node:fs'
import type { FetchResult, PullCommand, PullResult } from '$shared/repos'
import { git, messageOf } from './git'
import { readTracking } from './tracking'

export async function fetchRepo(path: string): Promise<FetchResult> {
  const fetched = await git(path, ['fetch', '--tags', '--force'])
  const tracking = await readTracking(path)

  if (!fetched.ok) {
    return { tracking, outcome: { status: 'failed', message: messageOf(fetched) } }
  }

  if (tracking.sync === undefined) {
    return {
      tracking,
      outcome: { status: 'failed', message: 'The upstream branch no longer exists.' }
    }
  }

  return { tracking, outcome: { status: 'fetched' } }
}

export async function pullRepo(path: string, command: PullCommand): Promise<PullResult> {
  // Git keeps a paused rebase's state in one of these directories, even after switching branches.
  const { stdout } = await git(path, [
    'rev-parse',
    '--path-format=absolute',
    'HEAD',
    '--git-path',
    'rebase-merge',
    '--git-path',
    'rebase-apply'
  ])

  const [before, ...states] = stdout.trim().split('\n')
  const rebasing = states.some((state) => existsSync(state))

  const pulled = await git(
    path,
    command === 'rebase'
      ? ['-c', 'advice.mergeConflict=false', 'pull', '--rebase', '--autostash']
      : ['pull', '--ff-only']
  )

  // A conflicted rebase detaches HEAD, hiding the repository from branch scans.
  const aborted =
    command === 'rebase' && !rebasing && !pulled.ok && (await git(path, ['rebase', '--abort'])).ok

  const [tracking, added, unmerged] = await Promise.all([
    readTracking(path),
    git(path, ['rev-list', '--count', `${before}..@{upstream}`]),
    // Git still exits cleanly when the stashed changes conflict on top of the rebased branch.
    git(path, ['diff', '--name-only', '--diff-filter=U'])
  ])

  if (!pulled.ok || unmerged.stdout !== '') {
    const message = messageOf(pulled)

    return {
      tracking,
      outcome: {
        status: 'failed',
        message: aborted ? `${message}\n\nRebase aborted, so the branch is unchanged.` : message
      }
    }
  }

  const count = Number(added.stdout)

  return { tracking, outcome: count === 0 ? { status: 'current' } : { status: 'updated', count } }
}
