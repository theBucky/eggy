import { execFileSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import fc from 'fast-check'
import { expect, onTestFinished, test } from 'vitest'
import { appleScriptString, batch, command, guarded, readBatch } from './root'
import type { Plan } from './root'

// Everything but the administrator prompt, which needs a person.
function run(...scripts: Array<string>): ReturnType<typeof readBatch> {
  const source = `do shell script ${appleScriptString(batch(scripts))} without altering line endings`

  return readBatch(execFileSync('/usr/bin/osascript', ['-e', source], { encoding: 'utf8' }))
}

test('a batch reports what each script printed and how it exited, in order', () => {
  expect(
    run('echo one', 'echo two >&2; exit 3', 'false', `printf '"quoted" \\\\ %s' "$((1 + 1))"`)
  ).toEqual([
    { code: 0, printed: 'one' },
    { code: 3, printed: 'two' },
    { code: 1, printed: '' },
    { code: 0, printed: String.raw`"quoted" \ 2` }
  ])
})

test('command passes any arguments through the shell unchanged', () => {
  const special = fc.constantFrom("'", '"', '\\', '$', '`', '!', '*', ';', '&', ' ', '\n', '-', 'é')
  const argument = fc.string({ unit: special })

  fc.assert(
    fc.property(fc.array(argument, { minLength: 1, maxLength: 4 }), (args) => {
      const printed = execFileSync('/bin/sh', [
        '-c',
        command('/usr/bin/printf', String.raw`%s\0`, ...args)
      ])

      expect(printed.toString().split('\0').slice(0, -1)).toEqual(args)
    })
  )
})

test('a guard stops a task that turns unsafe between planning and running', async () => {
  const folder = await mkdtemp(join(tmpdir(), 'eggy-root-'))
  const unsafe = join(folder, 'unsafe')
  const ran = join(folder, 'ran')
  const stopped = { status: 'skipped', message: 'Unsafe.' } as const
  const guard = { check: `[ ! -e ${command(unsafe)} ]`, stopped }

  onTestFinished(() => rm(folder, { recursive: true }))

  const plan: Plan = {
    status: 'planned',
    script: command('/usr/bin/touch', ran),
    interpret: ({ code }) => ({ status: 'applied', message: `${code}` })
  }

  const prepared = await guarded(guard, async () => plan)

  if (prepared.status !== 'planned') {
    throw new Error('The guard stopped a safe task.')
  }

  await writeFile(unsafe, '')
  expect(run(prepared.script).map(prepared.interpret)).toEqual([stopped])
  expect(existsSync(ran)).toBe(false)
  expect(await guarded(guard, async () => plan)).toEqual(stopped)

  await rm(unsafe)
  expect(run(prepared.script).map(prepared.interpret)).toEqual([
    { status: 'applied', message: '0' }
  ])
  expect(existsSync(ran)).toBe(true)
})

test('a guard that cannot tell keeps the task from running', async () => {
  const guard = {
    check: 'echo broken; exit 2',
    stopped: { status: 'skipped', message: '' }
  } as const

  await expect(guarded(guard, () => Promise.reject(new Error('The task ran.')))).rejects.toThrow(
    'broken'
  )
})
