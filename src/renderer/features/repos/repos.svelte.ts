import type { Failure } from '$client/failure'
import { home } from '$client/launch'
import { RepoService } from '$client/mygo'
import type { PullCommand, Repo, Sync } from '$client/mygo'
import { dirOf, tilde } from '$client/paths'
import { clauses } from '$primitives/format'
import { Source } from '$source/source.svelte'
import type { Status } from '$source/status'
import { Pool } from './pool'

type Task =
  | { command: 'fetch'; status: 'running' }
  | { command: PullCommand; status: 'queued' | 'running' }
  | { command: 'fetch'; status: 'fetched' }
  | { command: PullCommand; status: 'pulled'; added: number }
  | ({ command: 'fetch' | PullCommand } & Failure)

export type Entry = {
  id: string
  repo: Repo
  task?: Task
}

function unsettled(
  task: Task | undefined
): task is Extract<Task, { status: 'queued' | 'running' }> {
  return task?.status === 'queued' || task?.status === 'running'
}

export function behind({ repo }: Entry): boolean {
  return (repo.tracking.sync?.behind ?? 0) > 0
}

export function diverged({ repo }: Entry): boolean {
  const { sync } = repo.tracking

  return sync !== null && sync.ahead > 0 && sync.behind > 0
}

export function offsetsOf({ ahead, behind }: Sync): string {
  return clauses(ahead > 0 && `${ahead} ahead`, behind > 0 && `${behind} behind`)
}

export function pendingPull({ task }: Entry): PullCommand | undefined {
  return unsettled(task) && task.command !== 'fetch' ? task.command : undefined
}

export class Repos extends Source<Entry> {
  root = $state(localStorage.getItem('root') ?? `${home}/repo`)
  checked = $derived(this.entries.some(({ task }) => task !== undefined && !unsettled(task)))
  checkFailed = $derived(
    this.entries.some(({ task }) => task?.status === 'failed' && task.command === 'fetch')
  )
  outdated = $derived(this.entries.filter(behind))
  folders = $derived(
    Array.from(
      Map.groupBy(
        this.entries.toSorted((a, b) => a.repo.path.localeCompare(b.repo.path)),
        (entry) => dirOf(entry.repo.path)
      ),
      ([dir, entries]) => ({
        dir,
        label: dir.startsWith(`${this.root}/`) ? dir.slice(this.root.length + 1) : tilde(dir),
        entries
      })
    ).toSorted((a, b) => a.dir.localeCompare(b.dir))
  )
  // Linked worktrees share refs, so their git commands run one after another to avoid lock errors.
  #git = new Pool(8)

  statusOf(entry: Entry): Status {
    const { task } = entry

    if (unsettled(task) || (task === undefined && this.phase === 'checking')) {
      return 'running'
    }

    if (task?.status === 'failed') {
      return 'failed'
    }

    if (behind(entry)) {
      return 'outdated'
    }

    return task === undefined ? 'unknown' : 'current'
  }

  async chooseRoot(): Promise<void> {
    const root = await RepoService.chooseRoot(this.root)

    if (root === '') {
      return
    }

    this.root = root
    localStorage.setItem('root', root)
    await this.scan()
  }

  async upgrade(entries: Array<Entry>, command: PullCommand = 'pull'): Promise<void> {
    for (const entry of entries) {
      entry.task = { command, status: 'queued' }
    }

    await Promise.all(
      entries.map((entry) =>
        this.#git.run(entry.repo.commonDir, async () => {
          entry.task = { command, status: 'running' }

          const { tracking, added, failure } = await RepoService.pull(entry.repo.path, command)

          entry.repo.tracking = tracking
          entry.task =
            failure === undefined
              ? { command, status: 'pulled', added }
              : { command, status: 'failed', message: failure }
        })
      )
    )
  }

  protected async list(): Promise<void> {
    const repos = await RepoService.scan(this.root)

    this.entries = repos.map((repo) => ({ id: repo.path, repo }))
  }

  protected async check(): Promise<void> {
    await Promise.all(
      this.entries.map((entry) =>
        this.#git.run(entry.repo.commonDir, async () => {
          entry.task = { command: 'fetch', status: 'running' }

          const { tracking, failure } = await RepoService.fetch(entry.repo.path)

          entry.repo.tracking = tracking
          entry.task =
            failure === undefined
              ? { command: 'fetch', status: 'fetched' }
              : { command: 'fetch', status: 'failed', message: failure }
        })
      )
    )
  }

  protected pending(entry: Entry): boolean {
    return pendingPull(entry) !== undefined
  }

  protected clear(entry: Entry): void {
    entry.task = undefined
  }
}
