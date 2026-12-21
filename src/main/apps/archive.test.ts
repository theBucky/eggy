import { execFileSync } from 'node:child_process'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { beforeEach, expect, test } from 'vitest'
import { unpack } from './archive'
import { readBundle } from './bundle'
import type { Bundle } from './bundle'
import { verifySigner } from './feeds/verify'
import { makeApp } from './fixtures/sample-app'

let folder: string
let release: string
let work: string
let installed: Bundle

beforeEach(async () => {
  folder = await mkdtemp(join(tmpdir(), 'eggy-archive-'))
  release = join(folder, 'release')
  work = join(folder, 'work')

  const path = join(folder, 'Installed.app')

  makeApp(path, { id: 'com.example.sample', version: '1.0' })
  makeApp(join(release, 'Helper.app'), { id: 'com.example.helper', version: '2.0' })
  makeApp(join(release, 'Renamed.app'), { id: 'com.example.sample', version: '2.0' })
  await mkdir(work)
  installed = await readBundle(path)

  return () => rm(folder, { recursive: true })
})

function makeZip(source: string, path: string): void {
  execFileSync('/usr/bin/ditto', ['-c', '-k', source, path])
}

function makeImage(path: string): void {
  execFileSync('/usr/bin/hdiutil', ['makehybrid', '-quiet', '-hfs', '-o', path, release])
}

async function expectRelease(archive: string): Promise<void> {
  const replacement = await unpack(archive, work, installed)

  expect(await readBundle(replacement)).toMatchObject({ id: 'com.example.sample', version: '2.0' })
  await verifySigner(installed.path, replacement)
}

test('unpack takes the app with the installed identifier out of a zip', async () => {
  const archive = join(folder, 'release.zip')

  makeZip(release, archive)
  await expectRelease(archive)
})

test('unpack copies the app off a disk image and detaches the image', async () => {
  const archive = join(folder, 'release.dmg')

  makeImage(archive)
  await expectRelease(archive)

  expect(execFileSync('/sbin/mount').toString()).not.toContain(work)
})

test('unpack reads the disk image inside a crx3', async () => {
  const wrapped = join(folder, 'wrapped')
  const zip = join(folder, 'wrapped.zip')
  const archive = join(folder, 'release.crx3')

  await mkdir(wrapped)
  makeImage(join(wrapped, 'release.dmg'))
  makeZip(wrapped, zip)
  await writeFile(
    archive,
    Buffer.concat([Buffer.from('Cr24\u0003\0\0\0\u0004\0\0\0sign'), await readFile(zip)])
  )

  await expectRelease(archive)
})

test('unpack refuses an archive without the installed app', async () => {
  const archive = join(folder, 'release.zip')

  makeZip(release, archive)

  await expect(unpack(archive, work, { ...installed, id: 'com.example.other' })).rejects.toThrow(
    'The download holds no app with the identifier com.example.other.'
  )
})
