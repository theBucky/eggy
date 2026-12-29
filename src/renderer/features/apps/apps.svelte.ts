import { Channel } from 'mygo-runtime'
import { failure } from '$client/failure'
import type { Failure } from '$client/failure'
import { AppService } from '$client/mygo'
import type { App, Installed, Progress, Release } from '$client/mygo'
import { Source } from '$source/source.svelte'
import type { Status } from '$source/status'
import { QuitPrompt } from './quit-prompt.svelte'

type Upgrade = { status: 'running'; progress: Progress } | Failure

export type Standing =
  | { status: 'checking' | 'current' | 'upgraded' }
  | { status: 'outdated'; release: Release; upgrade?: Upgrade }
  | Failure

export type Entry = {
  id: string
  app: App
  standing?: Standing
}

export function releaseOf({ standing }: Entry): Release | undefined {
  return standing?.status === 'outdated' ? standing.release : undefined
}

function upgradeOf({ standing }: Entry): Upgrade | undefined {
  return standing?.status === 'outdated' ? standing.upgrade : undefined
}

export function failureOf(entry: Entry): Failure | undefined {
  const upgrade = upgradeOf(entry)

  if (upgrade?.status === 'failed') {
    return upgrade
  }

  return entry.standing?.status === 'failed' ? entry.standing : undefined
}

export function labelOf({ version, build }: Installed): string {
  return version === build ? version : `${version} (${build})`
}

export class Apps extends Source<Entry> {
  readonly prompt = new QuitPrompt()

  statusOf({ standing }: Entry): Status {
    if (standing === undefined) {
      return this.phase === 'checking' ? 'checking' : 'unknown'
    }

    if (standing.status === 'failed') {
      return 'check-failed'
    }

    if (standing.status !== 'outdated') {
      return standing.status
    }

    if (standing.upgrade === undefined) {
      return 'outdated'
    }

    return standing.upgrade.status === 'running' ? 'upgrading' : 'upgrade-failed'
  }

  async upgrade(entries: Array<Entry>): Promise<void> {
    await Promise.all(entries.map((entry) => this.#upgrade(entry)))
  }

  protected async list(): Promise<void> {
    this.entries = (await AppService.list()).map((app) => ({ id: app.path, app }))
  }

  protected async check(): Promise<void> {
    await Promise.all(this.entries.map((entry) => this.recheck(entry)))
  }

  protected async recheck(entry: Entry): Promise<void> {
    entry.standing = { status: 'checking' }
    entry.standing = await AppService.check(entry.app.path).then(
      (release) => (release ? { status: 'outdated', release } : { status: 'current' }),
      failure
    )
  }

  protected isOutdated(entry: Entry): boolean {
    return releaseOf(entry) !== undefined
  }

  protected progressOf(entry: Entry): string {
    const upgrade = upgradeOf(entry)

    if (upgrade?.status !== 'running' || upgrade.progress.stage !== 'download') {
      return 'Installing'
    }

    const { percent } = upgrade.progress

    return percent === undefined ? 'Downloading' : `${percent}%`
  }

  protected clear(entry: Entry): void {
    entry.standing = undefined
  }

  async #upgrade(entry: Entry): Promise<void> {
    const { app, standing } = entry

    if (standing?.status !== 'outdated') {
      return
    }

    const progress = new Channel<Progress>((value) => {
      standing.upgrade = { status: 'running', progress: value }

      if (value.stage === 'waiting') {
        void this.prompt.ask(app).then((quit) => AppService.answerQuit(app.path, quit))
      }
    })

    standing.upgrade = { status: 'running', progress: { stage: 'download', percent: 0 } }

    try {
      const installed = await AppService.upgrade(app.path, progress)

      if (installed) {
        Object.assign(app, installed)
        entry.standing = { status: 'upgraded' }
      } else {
        standing.upgrade = undefined
      }
    } catch (error) {
      standing.upgrade = failure(error)
    }
  }
}
