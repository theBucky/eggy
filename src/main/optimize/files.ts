import { open, readdir, stat } from 'node:fs/promises'
import { errorCode } from '$platform/errors'
import type { OptimizeOutcome } from '$shared/optimize'

// Privacy protections refuse to open files under some folders with EPERM until the app has Full Disk
// Access, unlike file permissions, which refuse with EACCES.
export async function access(
  path: string
): Promise<'readable' | 'missing' | 'denied' | 'unreadable'> {
  try {
    await (await open(path, 'r')).close()

    return 'readable'
  } catch (error) {
    const code = errorCode(error)

    if (code === 'ENOENT') {
      return 'missing'
    }

    if (code === 'EPERM') {
      return 'denied'
    }

    if (code === 'EACCES') {
      return 'unreadable'
    }

    throw error
  }
}

export const NEEDS_FULL_DISK_ACCESS = {
  status: 'skipped',
  message: 'Needs Full Disk Access in System Settings.'
} as const satisfies OptimizeOutcome

export async function entries(folder: string): Promise<Array<string>> {
  try {
    return await readdir(folder)
  } catch (error) {
    if (errorCode(error) === 'ENOENT') {
      return []
    }

    throw error
  }
}

export async function exists(path: string): Promise<boolean> {
  try {
    await stat(path)

    return true
  } catch (error) {
    if (errorCode(error) === 'ENOENT') {
      return false
    }

    throw error
  }
}
