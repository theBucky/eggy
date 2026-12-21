import { writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { app } from 'electron'
import { errorCode, failure } from '$platform/errors'
import type { Handlers, Send } from '$platform/ipc'
import type {
  Events,
  Package,
  PackageCheck,
  PackageKind,
  PackageList,
  PackageUpgrade,
  Requests
} from '$shared/packages'
import { brew } from './brew'
import { parseInventory } from './inventory'

async function installed(): Promise<Array<Package>> {
  return parseInventory(await brew(['info', '--json=v2', '--installed']))
}

async function list(): Promise<PackageList> {
  try {
    return { status: 'listed', packages: await installed() }
  } catch (error) {
    return errorCode(error) === 'ENOENT' ? { status: 'missing' } : failure(error)
  }
}

async function check(): Promise<PackageCheck> {
  try {
    await brew(['update'])

    return { status: 'checked', packages: await installed() }
  } catch (error) {
    return failure(error)
  }
}

// sudo has no terminal to prompt in, so casks that run an installer ask for the password in a dialog.
async function writeAskpass(): Promise<string> {
  const path = join(app.getPath('userData'), 'askpass')

  await writeFile(
    path,
    `#!/bin/sh
exec /usr/bin/osascript -e 'text returned of (display dialog "eggy needs an administrator password to upgrade a package." default answer "" with title "eggy" with hidden answer with icon caution)'
`,
    { mode: 0o700 }
  )

  return path
}

async function upgrade(
  kind: PackageKind,
  fullName: string,
  report: (text: string) => void
): Promise<PackageUpgrade> {
  try {
    await brew(['upgrade', `--${kind}`, fullName], {
      env: { SUDO_ASKPASS: await writeAskpass() },
      report
    })

    return { status: 'upgraded' }
  } catch (error) {
    return failure(error)
  }
}

export function handlers(send: Send<Events>): Handlers<Requests> {
  return {
    listPackages: () => list(),
    checkPackages: () => check(),
    upgradePackage: (_, kind, fullName) =>
      upgrade(kind, fullName, (text) => send('packageOutput', kind, fullName, text))
  }
}
