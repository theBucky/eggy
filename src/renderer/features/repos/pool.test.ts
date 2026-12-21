import fc from 'fast-check'
import { expect, test } from 'vitest'
import { Pool } from './pool'

test('Pool runs every task within its size, one at a time per key, in order per key', async () => {
  await fc.assert(
    fc.asyncProperty(
      fc.scheduler(),
      fc.integer({ min: 1, max: 4 }),
      fc.array(fc.record({ key: fc.constantFrom('a', 'b', 'c'), fails: fc.boolean() })),
      async (scheduler, size, tasks) => {
        const pool = new Pool(size)
        const running: Array<string> = []
        const finished: Array<{ key: string; index: number }> = []

        const settled = Promise.allSettled(
          tasks.map(({ key, fails }, index) =>
            pool.run(key, async () => {
              expect(running).not.toContain(key)
              running.push(key)
              expect(running.length).toBeLessThanOrEqual(size)
              await scheduler.schedule(Promise.resolve())
              running.splice(running.indexOf(key), 1)
              finished.push({ key, index })

              if (fails) {
                throw new Error('failed')
              }
            })
          )
        )

        await scheduler.waitFor(settled)

        expect((await settled).map(({ status }) => status)).toEqual(
          tasks.map(({ fails }) => (fails ? 'rejected' : 'fulfilled'))
        )

        for (const key of ['a', 'b', 'c']) {
          const order = finished.flatMap((task) => (task.key === key ? [task.index] : []))

          expect(order).toEqual(order.toSorted((a, b) => a - b))
        }
      }
    )
  )
})
