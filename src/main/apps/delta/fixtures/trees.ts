import { createHash } from 'node:crypto'
import { chmod, mkdir, symlink, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'

type Entry = { content: Buffer | string; mode?: number } | { link: string } | { folder: number }

type Tree = Record<string, Entry>

function noise(seed: string, length: number): Buffer {
  const blocks = Array.from({ length: Math.ceil(length / 32) }, (_, index) =>
    createHash('sha256').update(`${seed}${index}`).digest()
  )

  return Buffer.concat(blocks).subarray(0, length)
}

function edited(content: Buffer): Buffer {
  const copy = Buffer.from(content)

  copy.write('patched in place', 1000)

  return Buffer.concat([copy.subarray(0, 9000), Buffer.from('inserted'), copy.subarray(9000)])
}

const executable = noise('executable', 40_000)
const framework = noise('framework', 20_000)
const moved = noise('moved', 8000)

export const before = {
  'Contents/Info.plist': { content: '<plist>1.0</plist>' },
  'Contents/MacOS/Sample': { content: executable, mode: 0o755 },
  'Contents/Resources/kept.txt': { content: 'kept' },
  'Contents/Resources/deleted.txt': { content: 'deleted' },
  'Contents/Resources/deleted/nested.txt': { content: 'nested' },
  'Contents/Resources/script.sh': { content: '#!/bin/sh' },
  'Contents/Resources/becomes-link': { content: 'file' },
  [`Contents/Resources/${'é'.normalize('NFD')}.txt`]: { content: 'accent' },
  'Contents/Frameworks/Kit.framework/Versions/A/Kit': { content: framework, mode: 0o755 },
  'Contents/Frameworks/Kit.framework/Versions/A/moved.bin': { content: moved },
  'Contents/Frameworks/Kit.framework/Versions/Current': { link: 'A' }
} satisfies Tree

export const after = {
  'Contents/Info.plist': { content: '<plist>2.0</plist>' },
  'Contents/MacOS/Sample': { content: edited(executable), mode: 0o755 },
  'Contents/Resources/kept.txt': { content: 'kept' },
  'Contents/Resources/script.sh': { content: '#!/bin/sh', mode: 0o755 },
  'Contents/Resources/becomes-link': { link: 'kept.txt' },
  [`Contents/Resources/${'é'.normalize('NFD')}.txt`]: { content: 'accent, changed' },
  'Contents/Resources/added/empty': { folder: 0o755 },
  'Contents/Resources/added/new.txt': { content: 'new' },
  'Contents/Frameworks/Kit.framework/Versions/B/Kit': { content: edited(framework), mode: 0o755 },
  'Contents/Frameworks/Kit.framework/Versions/B/moved.bin': { content: moved },
  'Contents/Frameworks/Kit.framework/Versions/Current': { link: 'B' }
} satisfies Tree

export async function write(root: string, tree: Tree): Promise<void> {
  for (const [relative, entry] of Object.entries(tree)) {
    const path = join(root, relative)

    await mkdir(dirname(path), { recursive: true })

    if ('link' in entry) {
      await symlink(entry.link, path)
    } else if ('folder' in entry) {
      await mkdir(path)
      await chmod(path, entry.folder)
    } else {
      await writeFile(path, entry.content)
      await chmod(path, entry.mode ?? 0o644)
    }
  }
}
