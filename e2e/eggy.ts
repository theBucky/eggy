import { execFileSync } from 'node:child_process'
import { chmodSync, mkdirSync, mkdtempSync, realpathSync, rmSync, writeFileSync } from 'node:fs'
import { homedir, tmpdir, userInfo } from 'node:os'
import { join } from 'node:path'
import electron from 'electron'
import { _electron } from 'playwright-core'
import type { Page } from 'playwright-core'
import { onTestFinished } from 'vitest'
import { z } from 'zod'

// Outside Electron, its package exports the path of the executable, though its types describe the API.
const executable = z.string().parse(electron)

type Mac = { home: string; trash: string }

function hdiutil(...args: Array<string>): void {
  execFileSync('/usr/bin/hdiutil', args, { stdio: 'pipe' })
}

// The home folder sits on its own volume, since macOS then moves files to that volume's Trash.
export function makeMac(): Mac {
  const folder = realpathSync(mkdtempSync(join(tmpdir(), 'eggy-e2e-')))
  const image = join(folder, 'disk.sparseimage')
  const home = join(folder, 'home')

  mkdirSync(home)
  hdiutil('create', '-size', '200m', '-fs', 'HFS+', '-layout', 'NONE', '-type', 'SPARSE', image)
  hdiutil('attach', image, '-mountpoint', home, '-nobrowse', '-owners', 'on')
  onTestFinished(() => {
    hdiutil('detach', home, '-force')
    rmSync(folder, { recursive: true })
  })

  return { home, trash: join(home, '.Trashes', String(userInfo().uid)) }
}

function writeScript(path: string, script: string): string {
  writeFileSync(path, `#!/bin/sh\n${script}\n`)
  chmodSync(path, 0o755)

  return path
}

// Hides the real applications, and keeps a mistake here from reaching the real Trash. Chromium can't
// nest its own sandbox inside this one, which also refuses setuid programs such as ps by default.
const PROFILE = `(version 1)
(allow default)
(deny file-read* (subpath "/Applications"))
(deny file-write* (subpath "${homedir()}/.Trash"))
(allow process-exec* (with no-sandbox) (literal "/bin/ps"))`

export async function openEggy({ home }: Mac): Promise<Page> {
  const app = await _electron.launch({
    executablePath: writeScript(
      join(home, 'eggy.sh'),
      `exec /usr/bin/sandbox-exec -p '${PROFILE}' '${executable}' "$@"`
    ),
    args: ['--no-sandbox', `--user-data-dir=${join(home, 'data')}`, '.'],
    env: {
      HOME: home,
      TMPDIR: tmpdir(),
      // eggy asks the login shell for the PATH, and this one leaves out Homebrew.
      SHELL: writeScript(join(home, 'shell.sh'), 'printf %s /usr/bin:/bin:/usr/sbin:/sbin')
    }
  })

  onTestFinished(() => app.close())

  const page = await app.firstWindow()

  page.setDefaultTimeout(20_000)

  return page
}
