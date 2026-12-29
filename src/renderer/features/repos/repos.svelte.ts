import type { Failure } from '$client/failure'
import { home } from '$client/launch'
import { RepoService } from '$client/mygo'
import type { FetchResult, PullCommand, Repo, Sync } from '$client/mygo'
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
        this.#sync(
          entry,
          command,
          () => RepoService.pull(entry.repo.path, command),
          ({ added }) => ({ command, status: 'pulled', added })
        )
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
        this.#sync(
          entry,
          'fetch',
          () => RepoService.fetch(entry.repo.path),
          () => ({ command: 'fetch', status: 'fetched' })
        )
      )
    )
  }

  protected pending(entry: Entry): boolean {
    return pendingPull(entry) !== undefined
  }

  protected clear(entry: Entry): void {
    entry.task = undefined
  }

  async #sync<Result extends FetchResult>(
    entry: Entry,
    command: Task['command'],
    request: () => Promise<Result>,
    succeed: (result: Result) => Task
  ): Promise<void> {
    await this.#git.run(entry.repo.commonDir, async () => {
      entry.task = { command, status: 'running' }

      const result = await request()

      entry.repo.tracking = result.tracking
      entry.task =
        result.failure === undefined
          ? succeed(result)
          : { command, status: 'failed', message: result.failure }
    })
  }
}
