import { failure } from '$platform/errors'
import type { Handlers, Send } from '$platform/ipc'
import { isPrivileged } from '$shared/optimize'
import type {
  Events,
  Optimization,
  OptimizeOutcome,
  OptimizeState,
  Privileged,
  Requests
} from '$shared/optimize'
import { appDatabases, preferences, savedStates } from './applications'
import { networkVolumes, quickLook, sharedFileLists } from './finder'
import { inspectMachine } from './machine'
import { dnsCache, networkStack } from './network'
import { runAsRoot } from './root'
import type { Plan, Prepared } from './root'
import { launchAgents, loginItems, review } from './startup'
import { notifications, quarantine, spotlight } from './system'

type Report = (optimization: Optimization, state: OptimizeState) => void

const TASKS: Record<Exclude<Optimization, Privileged>, () => Promise<OptimizeOutcome>> = {
  savedStates,
  preferences,
  appDatabases,
  loginItems,
  launchAgents,
  quickLook,
  sharedFileLists,
  networkVolumes,
  notifications,
  quarantine
}

const ROOT_TASKS: Record<Privileged, () => Promise<Prepared>> = {
  dnsCache,
  networkStack,
  spotlight
}

async function runPrivileged(optimizations: Array<Privileged>, report: Report): Promise<void> {
  for (const optimization of optimizations) {
    report(optimization, { status: 'running' })
  }

  const planned = new Map<Privileged, Plan>()

  for (const optimization of optimizations) {
    const prepared = await ROOT_TASKS[optimization]().catch(failure)

    if (prepared.status === 'planned') {
      planned.set(optimization, prepared)
    } else {
      report(optimization, prepared)
    }
  }

  if (planned.size === 0) {
    return
  }

  try {
    for (const [optimization, outcome] of await runAsRoot(planned)) {
      report(optimization, outcome)
    }
  } catch (error) {
    for (const optimization of planned.keys()) {
      report(optimization, failure(error))
    }
  }
}

async function run(optimizations: Array<Optimization>, report: Report): Promise<void> {
  await runPrivileged(optimizations.filter(isPrivileged), report)

  for (const optimization of optimizations) {
    if (isPrivileged(optimization)) {
      continue
    }

    report(optimization, { status: 'running' })
    report(optimization, await TASKS[optimization]().catch(failure))
  }
}

export function handlers(send: Send<Events>): Handlers<Requests> {
  return {
    inspectMachine: () => inspectMachine(),
    optimize: (_, optimizations) =>
      run(optimizations, (optimization, state) => send('optimization', optimization, state)),
    review: (_, target) => review(target)
  }
}
