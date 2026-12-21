import { expect, test } from 'vitest'
import type { Package } from '$shared/packages'
import { parseInventory } from './inventory'

const formula = {
  name: 'ffmpeg',
  full_name: 'ffmpeg',
  tap: 'homebrew/core',
  desc: 'Play audio',
  homepage: 'https://ffmpeg.org/',
  versions: { stable: '8.0', head: 'HEAD' },
  revision: 0,
  installed: [{ version: '7.1', installed_on_request: true }],
  linked_keg: '7.1',
  pinned: false,
  outdated: true
}

const cask = {
  token: 'orbstack',
  full_token: 'orbstack',
  tap: 'homebrew/cask',
  desc: null,
  homepage: null,
  version: '2.0',
  installed: '1.9',
  outdated: true
}

function parse(changes: object): Package | undefined {
  return parseInventory(JSON.stringify({ formulae: [{ ...formula, ...changes }], casks: [] }))[0]
}

test('parseInventory reads formulae and casks in one alphabetical list', () => {
  expect(parseInventory(JSON.stringify({ casks: [cask], formulae: [formula] }))).toEqual([
    {
      kind: 'formula',
      name: 'ffmpeg',
      fullName: 'ffmpeg',
      description: 'Play audio',
      homepage: 'https://ffmpeg.org/',
      tap: 'homebrew/core',
      version: '7.1',
      latest: '8.0',
      requested: true,
      state: 'outdated'
    },
    {
      kind: 'cask',
      name: 'orbstack',
      fullName: 'orbstack',
      description: undefined,
      homepage: undefined,
      tap: 'homebrew/cask',
      version: '1.9',
      latest: '2.0',
      requested: true,
      state: 'outdated'
    }
  ])
})

test('parseInventory shows the linked version, and the newest one when none is linked', () => {
  const installed = [
    { version: '6.0', installed_on_request: true },
    { version: '7.1', installed_on_request: false }
  ]

  expect(parse({ installed, linked_keg: '6.0' })).toMatchObject({ version: '6.0' })
  expect(parse({ installed, linked_keg: null })).toMatchObject({
    version: '7.1',
    requested: true
  })
})

test('parseInventory adds the revision that brew appends to installed versions', () => {
  expect(parse({ revision: 2 })).toMatchObject({ latest: '8.0_2' })
})

test('parseInventory never offers a pinned package', () => {
  expect(parse({ pinned: true })).toMatchObject({ state: 'pinned' })
})

test('parseInventory rejects a shape it does not know', () => {
  expect(() => parseInventory('{"formulae":[{}],"casks":[]}')).toThrow(
    'brew described its packages in an unexpected shape.'
  )
})
