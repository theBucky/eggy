import { Apps } from '$features/apps/apps.svelte'
import { Packages } from '$features/packages/packages.svelte'
import { Repos } from '$features/repos/repos.svelte'
import type { Status } from '$source/status'

export class Sources {
  readonly apps = new Apps()
  readonly packages = new Packages()
  readonly repos = new Repos()
  readonly #all = [this.apps, this.packages, this.repos]
  refreshing = $state(false)
  scanning = $derived(this.#all.some((source) => source.scanning))
  loading = $derived(this.#all.some((source) => source.checking))
  checking = $derived(this.loading || this.count('checking') > 0)
  upgrading = $derived(this.count('queued', 'upgrading') > 0)
  busy = $derived(this.#all.some((source) => source.busy))
  checked = $derived(this.#all.every((source) => source.checked))
  total = $derived(this.#all.reduce((count, source) => count + source.entries.length, 0))
  outdated = $derived(this.#all.reduce((count, source) => count + source.outdated.length, 0))
  ready = $derived(this.count('outdated'))
  failed = $derived(
    this.count('check-failed', 'upgrade-failed') +
      (this.packages.listing?.status === 'failed' ? 1 : 0)
  )

  count(...statuses: Array<Status>): number {
    return this.#all.reduce((count, source) => count + source.count(...statuses), 0)
  }

  async scan(): Promise<void> {
    await Promise.all(this.#all.map((source) => source.scan()))
  }

  async refresh(): Promise<void> {
    this.refreshing = true
    await Promise.all(this.#all.map((source) => source.refresh()))
    this.refreshing = false
  }

  async upgradeReady(): Promise<void> {
    await Promise.all(this.#all.map((source) => source.upgradeReady()))
  }
}
