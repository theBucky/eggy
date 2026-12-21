import { createHash } from 'node:crypto'
import { appendFile, mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { expect, onTestFinished, test } from 'vitest'
import { makeApp } from '../fixtures/sample-app'
import { makeSigner } from '../fixtures/signer'
import { verifyChecksum, verifyEdSignature, verifySigner } from './verify'

async function makeFolder(): Promise<string> {
  const folder = await mkdtemp(join(tmpdir(), 'eggy-verify-'))

  onTestFinished(() => rm(folder, { recursive: true }))

  return folder
}

async function makeArchive(content: string): Promise<string> {
  const path = join(await makeFolder(), 'archive.zip')

  await writeFile(path, content)

  return path
}

test('verifyEdSignature accepts only the bytes that the app key signed', async () => {
  const signer = makeSigner()
  const archive = await makeArchive('release')
  const mismatch = "The update's signature doesn't match the app's key."

  await verifyEdSignature(archive, signer.sign('release'), signer.key)

  await expect(verifyEdSignature(archive, signer.sign('other'), signer.key)).rejects.toThrow(
    mismatch
  )
  await expect(
    verifyEdSignature(archive, makeSigner().sign('release'), signer.key)
  ).rejects.toThrow(mismatch)
  await expect(verifyEdSignature(archive, undefined, signer.key)).rejects.toThrow(
    'The update is unsigned, but the app expects a signature.'
  )
})

test('verifyChecksum accepts only the published digest', async () => {
  const archive = await makeArchive('release')
  const digest = createHash('sha512').update('release').digest('base64')

  await verifyChecksum(archive, 'sha512', 'base64', digest)

  await appendFile(archive, '!')
  await expect(verifyChecksum(archive, 'sha512', 'base64', digest)).rejects.toThrow(
    "The download doesn't match the update's checksum."
  )
})

test('verifySigner accepts only an intact app that meets the installed requirement', async () => {
  const folder = await makeFolder()
  const installed = join(folder, 'Installed.app')
  const release = join(folder, 'Release.app')
  const impostor = join(folder, 'Impostor.app')
  const refusal = "The update isn't signed by the app's developer."

  makeApp(installed, { id: 'com.example.sample', version: '1.0' })
  makeApp(release, { id: 'com.example.sample', version: '2.0' })
  makeApp(impostor, { id: 'com.example.impostor', version: '2.0' })

  await verifySigner(installed, release)
  await expect(verifySigner(installed, impostor)).rejects.toThrow(refusal)

  await appendFile(join(release, 'Contents/Info.plist'), ' ')
  await expect(verifySigner(installed, release)).rejects.toThrow(refusal)
})
