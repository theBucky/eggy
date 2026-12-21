import { checked, exec } from '$platform/exec'
import type { OptimizeOutcome } from '$shared/optimize'

type Exit = { code: number; printed: string }

export type Plan = {
  status: 'planned'
  script: string
  interpret: (exit: Exit) => OptimizeOutcome
}

export type Prepared = OptimizeOutcome | Plan

export type Guard = { check: string; stopped: OptimizeOutcome }

export const EXIT = { refused: 75, stopped: 76, unsure: 77 } as const

export async function guarded(guard: Guard, task: () => Promise<Prepared>): Promise<Prepared> {
  const ran = await exec('/bin/sh', ['-c', guard.check], { timeout: 10_000 })

  if (ran.exit === 1) {
    return guard.stopped
  }

  if (ran.exit !== 0) {
    throw new Error((ran.stdout + ran.stderr).trim() || 'A safety check failed.')
  }

  const plan = await task()

  if (plan.status !== 'planned') {
    return plan
  }

  return {
    status: 'planned',
    script: `(${guard.check}) || case $? in 1) exit ${EXIT.stopped} ;; *) exit ${EXIT.unsure} ;; esac
${plan.script}`,
    interpret: (exit) => {
      if (exit.code === EXIT.stopped) {
        return guard.stopped
      }

      if (exit.code === EXIT.unsure) {
        return { status: 'failed', message: exit.printed || 'A safety check failed.' }
      }

      return plan.interpret(exit)
    }
  }
}

export function quote(argument: string): string {
  return `'${argument.replaceAll("'", `'\\''`)}'`
}

export function command(...argv: Array<string>): string {
  return argv.map(quote).join(' ')
}

const CODE = '\u001f'
const END = '\u001e'

export function batch(scripts: Array<string>): string {
  return scripts.map((script) => `(${script}) 2>&1; printf '${CODE}%d${END}' "$?"`).join('\n')
}

export function readBatch(printed: string): Array<Exit> {
  return printed
    .split(END)
    .slice(0, -1)
    .map((result) => {
      const split = result.lastIndexOf(CODE)

      return { code: Number(result.slice(split + 1)), printed: result.slice(0, split).trim() }
    })
}

export function appleScriptString(text: string): string {
  return `"${text.replaceAll('\\', String.raw`\\`).replaceAll('"', String.raw`\"`)}"`
}

export async function runAsRoot<Key>(plans: Map<Key, Plan>): Promise<Map<Key, OptimizeOutcome>> {
  const shell = batch(Array.from(plans.values(), ({ script }) => script))
  const names = plans.size === 1 ? 'an optimization' : `${plans.size} optimizations`
  const prompt = `eggy needs an administrator to run ${names}.`
  const source = `do shell script ${appleScriptString(shell)} with prompt ${appleScriptString(prompt)} with administrator privileges without altering line endings`

  const ran = await exec('/usr/bin/osascript', ['-e', source])

  const settle = (
    outcomeOf: (plan: Plan, index: number) => OptimizeOutcome
  ): Map<Key, OptimizeOutcome> =>
    new Map(Array.from(plans, ([key, plan], index) => [key, outcomeOf(plan, index)]))

  if (ran.exit !== 0 && ran.stderr.includes('(-128)')) {
    return settle(() => ({ status: 'skipped', message: 'Administrator access was not granted.' }))
  }

  const exits = readBatch(checked(ran))

  return settle((plan, index) => {
    const exit = exits[index]

    if (exit === undefined) {
      throw new Error("The administrator script didn't report every result.")
    }

    return plan.interpret(exit)
  })
}
