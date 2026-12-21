import { expect, test } from 'vitest'
import { parseUpdateInfo, pickArchive } from './update-info'

function pick(arch: string, urls: Array<string>): string {
  return pickArchive(
    urls.map((url) => ({ url, sha512: '' })),
    arch
  ).url
}

test.for<[string, Array<string>, string]>([
  ['arm64', ['App-x64.zip', 'App-arm64.zip'], 'App-arm64.zip'],
  ['x64', ['App-arm64.zip', 'App-x64.zip'], 'App-x64.zip'],
  ['x64', ['App-arm64.zip', 'App.zip'], 'App.zip'],
  ['arm64', ['App.dmg', 'App.zip'], 'App.zip']
])('pickArchive on %s takes from %j the archive %s', ([arch, urls, expected]) => {
  expect(pick(arch, urls)).toBe(expected)
})

test.for<[string, Array<string>]>([
  ['x64', ['App-arm64.zip']],
  ['arm64', ['App-arm64.dmg', 'App-x64.zip']]
])('pickArchive on %s refuses %j', ([arch, urls]) => {
  expect(() => pick(arch, urls)).toThrow('The update offers no zip archive for this Mac.')
})

test('parseUpdateInfo reads what electron-builder writes', () => {
  const yaml = `version: 2.0.0
files:
  - url: App-arm64.zip
    sha512: abc==
    size: 10
    blockMapSize: 5
path: App-arm64.zip
releaseDate: '2025-07-01T10:00:00.000Z'
`

  expect(parseUpdateInfo(yaml)).toEqual({
    version: '2.0.0',
    files: [{ url: 'App-arm64.zip', sha512: 'abc==', size: 10 }],
    releaseDate: '2025-07-01T10:00:00.000Z'
  })
})

test('parseUpdateInfo refuses a feed without files', () => {
  expect(() => parseUpdateInfo('version: 2.0.0')).toThrow('The update feed is malformed.')
})
