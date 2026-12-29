import type { Action, Status, Step } from './status'

type Phase = 'idle' | 'scanning' | 'checking'

export abstract class Source<Entry extends { id: string } = { id: string }> {
  entries = $state<Array<Entry>>([])
  #phase = $state<Phase>('idle')
  #listed = false
  scanning = $derived(this.#phase === 'scanning')
  checking = $derived(this.#phase !== 'idle')
  checked = $derived(this.count('unknown') === 0)
  busy = $derived(this.checking || this.count('checking', 'queued', 'upgrading') > 0)
  outdated = $derived(this.entries.filter((entry) => this.isOutdated(entry)))
  ready = $derived(this.entries.filter((entry) => this.statusOf(entry) === 'outdated'))
  rows = $derived(this.entries.filter((entry) => this.#isListed(entry)))
  protected readonly labels = { upgrade: 'Upgrade', upgraded: 'Upgraded' }

  protected get phase(): Phase {
    return this.#phase
  }

  find(id: string): Entry | undefined {
    return this.entries.find((entry) => entry.id === id)
  }

  count(...statuses: Array<Status>): number {
    return this.entries.filter((entry) => statuses.includes(this.statusOf(entry))).length
  }

  stepOf(entry: Entry): Step | undefined {
    const upgrade = (): Promise<void> => this.upgrade([entry])

    switch (this.statusOf(entry)) {
      case 'unknown':
      case 'current':
        return undefined
      case 'checking':
        return { status: 'running', label: 'Checking' }
      case 'check-failed':
        return { status: 'action', label: 'Retry', run: () => this.recheck(entry) }
      case 'outdated':
        return { status: 'action', label: this.labels.upgrade, run: upgrade }
      case 'diverged':
        return { status: 'action', label: 'Rebase', run: upgrade }
      case 'queued':
        return { status: 'queued', label: 'Queued' }
      case 'upgrading':
        return { status: 'running', label: this.progressOf(entry) }
      case 'upgrade-failed':
        return { status: 'action', label: 'Retry', run: upgrade }
      case 'upgraded':
        return { status: 'done', label: this.labels.upgraded }
    }
  }

  idleAction(entry: Entry): Action {
    return { status: 'action', label: 'Check', run: () => this.recheck(entry) }
  }

  async scan(): Promise<void> {
    this.#phase = 'scanning'
    this.entries = []
    await this.#list()
    this.#phase = 'idle'
  }

  async refresh(): Promise<void> {
    this.#phase = this.#listed ? 'checking' : 'scanning'

    for (const entry of this.entries) {
      this.clear(entry)
    }

    await this.#list()
    this.#phase = 'checking'
    await this.check()
    this.#phase = 'idle'
  }

  async upgradeReady(): Promise<void> {
    await this.upgrade(this.ready)
  }

  abstract statusOf(entry: Entry): Status

  abstract upgrade(entries: Array<Entry>): Promise<void>

  protected abstract isOutdated(entry: Entry): boolean

  protected abstract progressOf(entry: Entry): string

  protected abstract list(): Promise<void>

  protected abstract recheck(entry: Entry): Promise<void>

  protected abstract clear(entry: Entry): void

  protected async check(): Promise<void> {
    await Promise.all(this.entries.map((entry) => this.recheck(entry)))
  }

  async #list(): Promise<void> {
    await this.list()
    this.#listed = true
  }

  #isListed(entry: Entry): boolean {
    switch (this.statusOf(entry)) {
      case 'unknown':
      case 'current':
        return false
      case 'checking':
        return !this.checking || this.isOutdated(entry)
      default:
        return true
    }
  }
}
