import { Channel } from 'mygo-runtime'
import { failure } from '$client/failure'
import type { Failure } from '$client/failure'
import { PackageService } from '$client/mygo'
import type { Inventory, Package } from '$client/mygo'
import { Source } from '$source/source.svelte'
import type { Action, Status } from '$source/status'

type Listing = { status: 'missing' | 'listed' | 'checked' } | Failure

type Task =
  | { status: 'queued' }
  | { status: 'running'; output: string }
  | { status: 'upgraded'; output?: string }
  | ({ output: string } & Failure)

export type Entry = {
  id: string
  package: Package
  task?: Task
}

function idOf({ kind, fullName }: Pick<Package, 'kind' | 'fullName'>): string {
  return `${kind}:${fullName}`
}

function entryOf(pkg: Package): Entry {
  return { id: idOf(pkg), package: pkg }
}

export class Packages extends Source<Entry> {
  listing = $state<Listing>()
  installed = $derived(this.listing !== undefined && this.listing.status !== 'missing')
  requested = $derived(this.entries.filter(({ package: pkg }) => pkg.requested))
  // Concurrent brew upgrades can contend for the same dependency lock.
  #queue = Promise.resolve()

  statusOf({ package: pkg, task }: Entry): Status {
    if (task?.status === 'queued') {
      return 'queued'
    }

    if (task?.status === 'running') {
      return 'upgrading'
    }

    if (task?.status === 'failed') {
      return 'upgrade-failed'
    }

    if (this.phase === 'checking') {
      return 'checking'
    }

    if (pkg.state === 'outdated') {
      return 'outdated'
    }

    if (task !== undefined) {
      return 'upgraded'
    }

    return this.listing?.status === 'checked' ? 'current' : 'unknown'
  }

  override idleAction(entry: Entry): Action {
    const action = super.idleAction(entry)

    return this.busy ? { ...action, run: undefined } : action
  }

  async upgrade(entries: Array<Entry>): Promise<void> {
    for (const entry of entries) {
      entry.task = { status: 'queued' }
    }

    this.#queue = this.#queue.then(async () => {
      for (const entry of entries) {
        if (entry.task?.status !== 'queued') {
          continue
        }

        await this.#upgrade(entry)
      }
    })

    await this.#queue
  }

  protected async list(): Promise<void> {
    await this.#load('listed', PackageService.list())
  }

  protected async check(): Promise<void> {
    if (this.installed) {
      await this.#load('checked', PackageService.check())
    }
  }

  // Homebrew can only update every package's metadata at once.
  protected async recheck(): Promise<void> {
    await this.refresh()
  }

  protected isOutdated({ package: pkg }: Entry): boolean {
    return pkg.state === 'outdated'
  }

  protected progressOf(): string {
    return 'Upgrading'
  }

  protected clear(entry: Entry): void {
    entry.task = undefined
  }

  async #load(status: 'listed' | 'checked', reply: Promise<Inventory | null>): Promise<void> {
    try {
      const inventory = await reply

      this.entries = inventory?.packages.map(entryOf) ?? []
      this.listing = { status: inventory ? status : 'missing' }
    } catch (error) {
      this.listing = failure(error)
    }
  }

  async #upgrade(entry: Entry): Promise<void> {
    const { kind, fullName } = entry.package
    let output = ''

    const report = new Channel<string>((text) => {
      output += text
      entry.task = { status: 'running', output }
    })

    entry.task = { status: 'running', output }

    const outcome = await PackageService.upgrade(kind, fullName, report).then(
      () => ({ status: 'upgraded' as const }),
      failure
    )

    const inventory = await PackageService.list().catch(() => null)

    if (inventory) {
      this.#merge(inventory.packages)
    }

    entry.task = { output, ...outcome }
  }

  #merge(packages: Array<Package>): void {
    const entries = new Map(this.entries.map((entry) => [entry.id, entry]))

    this.entries = packages.map((pkg) => {
      const entry = entries.get(idOf(pkg))

      if (entry === undefined) {
        return entryOf(pkg)
      }

      if (entry.task && this.isOutdated(entry) && pkg.state !== 'outdated') {
        entry.task = { status: 'upgraded' }
      }

      entry.package = pkg

      return entry
    })
  }
}
