import fc from 'fast-check'
import { expect, test } from 'vitest'
import { Pool } from './pool'

test('independent repositories fill the pool while worktrees sharing refs run in order', async () => {
  await fc.assert(
    fc.asyncProperty(
      fc.scheduler(),
      fc.integer({ min: 1, max: 4 }),
      fc.array(fc.record({ key: fc.constantFrom('a', 'b', 'c', 'd'), fails: fc.boolean() })),
      async (scheduler, size, input) => {
        const pool = new Pool(size)
        const tasks = input.map(({ key, fails }, index) => ({
          key,
          index,
          failure: fails ? new Error(`failed: ${index}`) : undefined
        }))
        const active = new Set<string>()
        const finished: typeof tasks = []
        let peak = 0

        const settled = Promise.allSettled(
          tasks.map((task) =>
            pool.run(task.key, async () => {
              expect(active.has(task.key)).toBe(false)
              active.add(task.key)
              peak = Math.max(peak, active.size)
              await scheduler.schedule(Promise.resolve(), `${task.key}:${task.index}`)
              active.delete(task.key)
              finished.push(task)

              if (task.failure) {
                throw task.failure
              }
            })
          )
        )

        await scheduler.waitIdle()
        const expected = Map.groupBy(tasks, (task) => task.key)
        expect(peak).toBe(Math.min(expected.size, size))
        expect(Map.groupBy(finished, (task) => task.key)).toEqual(expected)
        expect(await settled).toEqual(
          tasks.map(({ failure }) =>
            failure
              ? { status: 'rejected', reason: failure }
              : { status: 'fulfilled', value: undefined }
          )
        )
      }
    ),
    { seed: 1 }
  )
})
