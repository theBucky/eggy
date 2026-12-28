import { Channel } from 'mygo-runtime'
import { failure } from '$client/failure'
import type { Failure } from '$client/failure'
import { PackageService } from '$client/mygo'
import type { Inventory, Package } from '$client/mygo'
import { Source } from '$source/source.svelte'
import type { Status } from '$source/status'

type Listing = { status: 'missing' | 'listed' | 'checked' } | Failure

type Task =
  | { status: 'queued' }
  | { status: 'running'; output: string }
  | ({ output: string } & ({ status: 'upgraded' } | Failure))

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
  checked = $derived(this.listing?.status === 'checked' || this.listing?.status === 'failed')
  checkFailed = $derived(this.listing?.status === 'failed')
  outdated = $derived(this.entries.filter(({ package: pkg }) => pkg.state === 'outdated'))
  requested = $derived(this.entries.filter(({ package: pkg }) => pkg.requested))
  // brew locks the kegs it installs, so upgrades that share dependencies would collide.
  #queue = Promise.resolve()

  statusOf(entry: Entry): Status {
    const { package: pkg, task } = entry

    if (this.pending(entry)) {
      return 'running'
    }

    if (task?.status === 'failed') {
      return 'failed'
    }

    if (this.phase === 'checking') {
      return 'running'
    }

    if (pkg.state === 'outdated') {
      return 'outdated'
    }

    return task === undefined && this.listing?.status !== 'checked' ? 'unknown' : 'current'
  }

  async upgrade(entries: Array<Entry>): Promise<void> {
    for (const entry of entries) {
      entry.task = { status: 'queued' }
    }

    this.#queue = this.#queue.then(async () => {
      for (const entry of entries) {
        if (entry.package.state !== 'outdated') {
          entry.task = undefined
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

  protected pending({ task }: Entry): boolean {
    return task?.status === 'queued' || task?.status === 'running'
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

    entry.task = { output, ...outcome }

    if (inventory) {
      this.#merge(inventory.packages)
    }
  }

  #merge(packages: Array<Package>): void {
    const entries = new Map(this.entries.map((entry) => [entry.id, entry]))

    this.entries = packages.map((pkg) => {
      const entry = entries.get(idOf(pkg))

      if (entry === undefined) {
        return entryOf(pkg)
      }

      entry.package = pkg

      return entry
    })
  }
}
