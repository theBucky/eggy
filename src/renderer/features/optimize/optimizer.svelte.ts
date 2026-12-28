import { Channel } from 'mygo-runtime'
import { OptimizeService } from '$client/mygo'
import type { Machine, Optimization, Update } from '$client/mygo'
import { TASKS } from './catalog'

export class Optimizer {
  machine = $state.raw<Machine>()
  batch = $state.raw<Array<Optimization>>([])
  #updates = $state<Partial<Record<Optimization, Update>>>({})
  outcomes = $derived(TASKS.flatMap(({ optimization }) => this.outcomeOf(optimization) ?? []))
  done = $derived(
    this.batch.filter((optimization) => this.outcomeOf(optimization) !== undefined).length
  )
  running = $derived(this.done < this.batch.length)

  outcomeOf(optimization: Optimization): Update | undefined {
    const update = this.#updates[optimization]

    return update?.status === 'running' ? undefined : update
  }

  isRunning(optimization: Optimization): boolean {
    return this.#updates[optimization]?.status === 'running'
  }

  async inspect(): Promise<void> {
    this.machine = await OptimizeService.inspect().catch(() => this.machine)
  }

  async optimize(optimizations: Array<Optimization>): Promise<void> {
    for (const optimization of optimizations) {
      delete this.#updates[optimization]
    }

    const updates = new Channel<Update>((update) => {
      this.#updates[update.optimization] = update
    })

    this.batch = optimizations
    await OptimizeService.run(optimizations, updates)
    await this.inspect()
  }
}
