import { Channel } from 'mygo-runtime'
import { OptimizeService } from '$client/mygo'
import type { Machine, Optimization, Outcome, Update } from '$client/mygo'
import { TASKS } from './tasks'

export class Optimizer {
  machine = $state.raw<Machine>()
  batch = $state.raw<Array<Optimization>>([])
  #updates = $state<Partial<Record<Optimization, Update>>>({})
  outcomes = $derived(TASKS.flatMap(({ optimization }) => this.outcomeOf(optimization) ?? []))
  done = $derived(
    this.batch.filter((optimization) => this.outcomeOf(optimization) !== undefined).length
  )
  running = $derived(this.done < this.batch.length)

  outcomeOf(optimization: Optimization): Outcome | undefined {
    return this.#updates[optimization]?.outcome
  }

  isRunning(optimization: Optimization): boolean {
    const update = this.#updates[optimization]

    return update !== undefined && update.outcome === undefined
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
