import { checked, exec } from '$platform/exec'
import { access } from './files'

async function parses(paths: Array<string>): Promise<boolean> {
  const ran = await exec('/usr/bin/plutil', ['-lint', '-s', ...paths], { timeout: 30_000 })

  if (ran.exit === 1) {
    return false
  }

  checked(ran)

  return true
}

export async function broken(paths: Array<string>): Promise<Array<string>> {
  const found: Array<string> = []

  for (let start = 0; start < paths.length; start += 256) {
    const batch = paths.slice(start, start + 256)

    if (await parses(batch)) {
      continue
    }

    for (const path of batch) {
      if ((await access(path)) === 'readable' && !(await parses([path]))) {
        found.push(path)
      }
    }
  }

  return found
}
