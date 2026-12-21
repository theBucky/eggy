import { execFileSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { beforeEach, expect, test } from 'vitest'
import type { Commit } from '$shared/repos'
import { showCommit } from './commit'
import { scanRepos } from './scan'
import { fetchRepo, pullRepo } from './sync'

let root: string
let mine: string
let theirs: string

function git(cwd: string, ...args: Array<string>): string {
  return execFileSync('git', args, { cwd, encoding: 'utf8', stdio: 'pipe' }).trim()
}

async function commit(repo: string, file: string, content: string): Promise<void> {
  await writeFile(join(repo, file), content)
  git(repo, 'add', '--all')
  git(repo, 'commit', '--message', `${file}: ${content}`)
}

async function publish(file: string, content: string): Promise<void> {
  await commit(theirs, file, content)
  git(theirs, 'push')
}

function clone(name: string): string {
  const path = join(root, name)

  git(root, 'clone', '--quiet', join(root, 'origin'), name)
  git(path, 'config', 'user.name', name)
  git(path, 'config', 'user.email', `${name}@example.com`)

  return path
}

function subjects(commits: Array<Commit>): Array<string> {
  return commits.map(({ subject }) => subject)
}

beforeEach(async () => {
  root = await mkdtemp(join(tmpdir(), 'eggy-repos-'))
  git(root, 'init', '--bare', '--initial-branch', 'main', 'origin')
  theirs = clone('theirs')
  await commit(theirs, 'shared', 'base')
  git(theirs, 'push', '--set-upstream', 'origin', 'HEAD:main')
  mine = clone('mine')

  return () => rm(root, { recursive: true })
})

test('scanRepos lists only repositories whose branch tracks an upstream', async () => {
  git(theirs, 'switch', '--create', 'local')
  git(root, 'init', 'untracked')
  await commit(mine, 'mine', 'local')

  const [repo, ...others] = await scanRepos(root)

  expect(others).toEqual([])
  expect(repo).toMatchObject({
    path: mine,
    branch: 'main',
    upstream: 'origin/main',
    remote: { url: join(root, 'origin'), page: undefined },
    sync: { ahead: 1, behind: 0 }
  })
  expect(subjects(repo?.history.unpushed ?? [])).toEqual(['mine: local'])
  expect(subjects(repo?.history.pushed ?? [])).toEqual(['shared: base'])
})

test('fetchRepo counts new upstream commits without touching the working tree', async () => {
  await publish('shared', 'theirs')

  const { tracking, outcome } = await fetchRepo(mine)

  expect(outcome).toEqual({ status: 'fetched' })
  expect(tracking.sync).toEqual({ ahead: 0, behind: 1 })
  expect(await readFile(join(mine, 'shared'), 'utf8')).toBe('base')
})

test('fetchRepo reports an upstream branch that was deleted', async () => {
  git(mine, 'switch', '--create', 'feature')
  git(mine, 'push', '--set-upstream', 'origin', 'feature')
  git(theirs, 'push', 'origin', '--delete', 'feature')
  git(mine, 'config', 'fetch.prune', 'true')

  const { tracking, outcome } = await fetchRepo(mine)

  expect(outcome).toEqual({ status: 'failed', message: 'The upstream branch no longer exists.' })
  expect(tracking.sync).toBeUndefined()
})

test('pulling fast-forwards and counts the new commits, then has nothing left to do', async () => {
  await publish('shared', 'one')
  await publish('shared', 'two')

  const { tracking, outcome } = await pullRepo(mine, 'pull')

  expect(outcome).toEqual({ status: 'updated', count: 2 })
  expect(tracking.sync).toEqual({ ahead: 0, behind: 0 })
  expect(await readFile(join(mine, 'shared'), 'utf8')).toBe('two')
  expect((await pullRepo(mine, 'pull')).outcome).toEqual({ status: 'current' })
})

test('pulling a diverged branch fails and leaves it as it was', async () => {
  await publish('shared', 'theirs')
  await commit(mine, 'mine', 'local')

  const head = git(mine, 'rev-parse', 'HEAD')
  const { tracking, outcome } = await pullRepo(mine, 'pull')

  expect(outcome.status).toBe('failed')
  expect(tracking.sync).toEqual({ ahead: 1, behind: 1 })
  expect(git(mine, 'rev-parse', 'HEAD')).toBe(head)
})

test('rebasing replays local commits and keeps uncommitted changes', async () => {
  await publish('shared', 'theirs')
  await commit(mine, 'mine', 'local')
  await writeFile(join(mine, 'mine'), 'uncommitted')

  const { tracking, outcome } = await pullRepo(mine, 'rebase')

  expect(outcome).toEqual({ status: 'updated', count: 1 })
  expect(tracking.sync).toEqual({ ahead: 1, behind: 0 })
  expect(await readFile(join(mine, 'shared'), 'utf8')).toBe('theirs')
  expect(await readFile(join(mine, 'mine'), 'utf8')).toBe('uncommitted')
})

test('a rebase that conflicts is aborted, restoring the branch and uncommitted changes', async () => {
  await commit(mine, 'mine', 'local')
  await publish('shared', 'theirs')
  await commit(mine, 'shared', 'ours')
  await writeFile(join(mine, 'mine'), 'uncommitted')

  const head = git(mine, 'rev-parse', 'HEAD')
  const { outcome } = await pullRepo(mine, 'rebase')

  expect(outcome).toEqual({
    status: 'failed',
    message: expect.stringMatching(/\n\nRebase aborted, so the branch is unchanged\.$/)
  })
  expect(git(mine, 'symbolic-ref', '--short', 'HEAD')).toBe('main')
  expect(git(mine, 'rev-parse', 'HEAD')).toBe(head)
  expect(git(mine, 'status', '--porcelain')).toBe('M mine')
  expect(await readFile(join(mine, 'mine'), 'utf8')).toBe('uncommitted')
})

test('a rebase that the user paused is never aborted', async () => {
  await publish('shared', 'theirs')
  await commit(mine, 'shared', 'ours')
  expect(() => git(mine, 'pull', '--rebase')).toThrow()

  const { outcome } = await pullRepo(mine, 'rebase')

  expect(outcome.status).toBe('failed')
  expect(existsSync(join(mine, '.git/rebase-merge'))).toBe(true)
})

test('uncommitted changes that conflict with the rebased branch count as a failure', async () => {
  await publish('shared', 'theirs')
  await writeFile(join(mine, 'shared'), 'uncommitted')

  expect((await pullRepo(mine, 'rebase')).outcome.status).toBe('failed')
  expect(git(mine, 'stash', 'list')).not.toBe('')
})

test('showCommit diffs a merge against its first parent', async () => {
  git(mine, 'switch', '--create', 'feature')
  await commit(mine, 'feature', 'merged')
  git(mine, 'switch', 'main')
  await commit(mine, 'mine', 'local')
  git(mine, 'merge', '--no-ff', '--message', 'Merge', '--message', 'With a body.', 'feature')

  expect(await showCommit(mine, 'HEAD')).toEqual({
    status: 'shown',
    body: 'With a body.',
    patch: expect.stringContaining('+++ b/feature')
  })
  expect(await showCommit(mine, 'HEAD')).not.toMatchObject({
    patch: expect.stringContaining('+++ b/mine')
  })
})

test('showCommit reports a commit that git cannot read', async () => {
  expect(await showCommit(mine, 'f'.repeat(40))).toEqual({
    status: 'failed',
    message: expect.stringContaining('bad object')
  })
})
