import { chmod, mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { expect, onTestFinished, test } from 'vitest'
import { broken } from './plists'

test('broken finds only readable files that no longer parse', async () => {
  const folder = await mkdtemp(join(tmpdir(), 'eggy-plists-'))

  onTestFinished(() => rm(folder, { recursive: true }))

  // One more than plutil gets at a time, so the broken file sits alone in the second batch.
  const paths = Array.from({ length: 257 }, (_, index) => join(folder, `${index}.plist`))
  const locked = join(folder, '0.plist')
  const corrupt = join(folder, '256.plist')

  for (const path of paths) {
    await writeFile(path, '<plist version="1.0"><dict/></plist>')
  }

  await writeFile(locked, 'not a property list <')
  await chmod(locked, 0o000)
  await writeFile(corrupt, '<plist version="1.0"><dict>')

  expect(await broken(paths)).toEqual([corrupt])
})
