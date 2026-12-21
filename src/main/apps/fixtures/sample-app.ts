import { execFileSync } from 'node:child_process'
import { copyFileSync, mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

type Sample = {
  id: string
  version: string
  info?: Record<string, string>
  executable?: string
}

// An ad hoc signature ties an app to one exact build, so the requirement names the identifier alone,
// as a developer's certificate would let every release share it.
export function makeApp(
  path: string,
  { id, version, info = {}, executable = '/usr/bin/true' }: Sample
): void {
  const strings = Object.entries({
    CFBundleIdentifier: id,
    CFBundleName: 'Sample',
    CFBundleExecutable: 'Sample',
    CFBundlePackageType: 'APPL',
    CFBundleShortVersionString: version,
    CFBundleVersion: version,
    ...info
  }).map(([key, value]) => `<key>${key}</key><string>${value}</string>`)

  mkdirSync(join(path, 'Contents/MacOS'), { recursive: true })
  copyFileSync(executable, join(path, 'Contents/MacOS/Sample'))
  writeFileSync(
    join(path, 'Contents/Info.plist'),
    `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
${strings.join('\n')}
<key>LSUIElement</key><true/>
</dict></plist>`
  )
  execFileSync(
    '/usr/bin/codesign',
    ['--force', '--sign', '-', `-r=designated => identifier "${id}"`, path],
    { stdio: 'pipe' }
  )
}
