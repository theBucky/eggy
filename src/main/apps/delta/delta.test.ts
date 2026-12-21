import { chmod, lstat, mkdtemp, readFile, readdir, readlink, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { beforeEach, expect, test } from 'vitest'
import { applyDelta } from '.'
import { after, before, write } from './fixtures/trees'

// `BinaryDelta create` from Sparkle 2.11.0 made these from the trees in `fixtures/trees.ts`. They
// hash folder modes too, so the trees need the same umask here.
const fixtures = join(import.meta.dirname, 'fixtures')

process.umask(0o022)

let work: string
let installed: string
let replacement: string

beforeEach(async () => {
  work = await mkdtemp(join(tmpdir(), 'eggy-delta-'))
  installed = join(work, 'installed.app')
  replacement = join(work, 'replacement.app')
  await write(installed, before)

  return () => rm(work, { recursive: true })
})

async function snapshot(root: string): Promise<Array<string>> {
  const names = await readdir(root, { recursive: true })

  return Promise.all(
    names.toSorted().map(async (name) => {
      const path = join(root, name)
      const stats = await lstat(path)
      const mode = (stats.mode & 0o7777).toString(8)

      if (stats.isSymbolicLink()) {
        return `${name} -> ${await readlink(path)}`
      }

      return stats.isFile()
        ? `${name} ${mode} ${await readFile(path, 'base64')}`
        : `${name}/ ${mode}`
    })
  )
}

test.for(['v3-lz4', 'v3-lzfse', 'v4-lzma', 'v4-zlib'])(
  'applyDelta turns the installed app into the release with %s',
  async (name) => {
    const release = join(work, 'release.app')

    await write(release, after)
    await applyDelta(installed, join(fixtures, `${name}.delta`), replacement)

    expect(await snapshot(replacement)).toEqual(await snapshot(release))
  }
)

test('applyDelta refuses an app that differs from the one the delta was made for', async () => {
  await chmod(join(installed, 'Contents/Resources/kept.txt'), 0o600)

  await expect(applyDelta(installed, join(fixtures, 'v4-lzma.delta'), replacement)).rejects.toThrow(
    "The delta doesn't patch the installed build."
  )
})

test('applyDelta rejects a delta that ends early and leaves the installed app alone', async () => {
  const cut = join(work, 'cut.delta')
  const original = await snapshot(installed)

  await writeFile(cut, (await readFile(join(fixtures, 'v3-lz4.delta'))).subarray(0, 500))

  await expect(applyDelta(installed, cut, replacement)).rejects.toThrow('The delta is corrupt.')
  expect(await snapshot(installed)).toEqual(original)
})
