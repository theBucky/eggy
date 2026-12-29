import type { Failure } from '$client/failure'
import { home } from '$client/launch'
import { RepoService } from '$client/mygo'
import type { FetchResult, PullCommand, Repo, Sync } from '$client/mygo'
import { dirOf, tilde } from '$client/paths'
import { clauses } from '$primitives/format'
import { Source } from '$source/source.svelte'
import type { Action, Status } from '$source/status'
import { Pool } from './pool'

type Task =
  | { command: 'fetch' | PullCommand; status: 'queued' | 'running' }
  | { command: 'fetch'; status: 'fetched' }
  | { command: PullCommand; status: 'pulled'; added: number }
  | ({ command: 'fetch' | PullCommand } & Failure)

export type Entry = {
  id: string
  repo: Repo
  task?: Task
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

export class Repos extends Source<Entry> {
  root = $state(localStorage.getItem('root') ?? `${home}/repo`)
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
  protected override readonly labels = { upgrade: 'Pull', upgraded: 'Pulled' }
  // Linked worktrees share Git ref locks.
  #git = new Pool(8)

  statusOf(entry: Entry): Status {
    const { task } = entry

    if (task === undefined && this.phase === 'checking') {
      return 'checking'
    }

    if (task?.status === 'queued' || task?.status === 'running') {
      if (task.command === 'fetch') {
        return 'checking'
      }

      return task.status === 'queued' ? 'queued' : 'upgrading'
    }

    if (task?.status === 'failed' && !(task.command === 'pull' && diverged(entry))) {
      return task.command === 'fetch' ? 'check-failed' : 'upgrade-failed'
    }

    if (behind(entry)) {
      return diverged(entry) ? 'diverged' : 'outdated'
    }

    if (task === undefined) {
      return 'unknown'
    }

    return task.status === 'pulled' ? 'upgraded' : 'current'
  }

  override idleAction(entry: Entry): Action {
    return { status: 'action', label: this.labels.upgrade, run: () => this.upgrade([entry]) }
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

  async upgrade(entries: Array<Entry>): Promise<void> {
    await Promise.all(
      entries.map((entry) => {
        const command = diverged(entry) ? 'rebase' : 'pull'

        return this.#sync(
          entry,
          command,
          () => RepoService.pull(entry.repo.path, command),
          ({ added }) => ({ command, status: 'pulled', added })
        )
      })
    )
  }

  protected async list(): Promise<void> {
    const repos = await RepoService.scan(this.root)

    this.entries = repos.map((repo) => ({ id: repo.path, repo }))
  }

  protected async check(): Promise<void> {
    await Promise.all(this.entries.map((entry) => this.recheck(entry)))
  }

  protected async recheck(entry: Entry): Promise<void> {
    await this.#sync(
      entry,
      'fetch',
      () => RepoService.fetch(entry.repo.path),
      () => ({ command: 'fetch', status: 'fetched' })
    )
  }

  protected isOutdated(entry: Entry): boolean {
    return behind(entry)
  }

  protected progressOf({ task }: Entry): string {
    return task?.command === 'rebase' ? 'Rebasing' : 'Pulling'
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
    entry.task = { command, status: 'queued' }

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
