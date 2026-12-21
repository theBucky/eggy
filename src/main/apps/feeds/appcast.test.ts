import fc from 'fast-check'
import { expect, test } from 'vitest'
import { findItem } from './appcast'

const appcast = { url: 'https://example.com/updates/appcast.xml', channel: 'beta' }
const mac = { system: '15.2', arch: 'arm64' }

function feed(...items: Array<string>): string {
  return `<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel>${items.join('')}</channel></rss>`
}

function item(build: string, fields = ''): string {
  return `<item><sparkle:version>${build}</sparkle:version>${fields}<enclosure url="${build}.zip"/></item>`
}

function buildOf(xml: string, installed = '100', on = mac): string | undefined {
  return findItem(xml, appcast, installed, on)?.release.build
}

test('findItem reads a release and the delta made for the installed build', () => {
  const xml = feed(`<item>
    <pubDate>Tue, 01 Jul 2025 10:00:00 +0000</pubDate>
    <sparkle:version>200</sparkle:version>
    <sparkle:shortVersionString>2.0</sparkle:shortVersionString>
    <description xml:lang="de">Neu</description>
    <description xml:lang="en" sparkle:format="markdown">New</description>
    <enclosure url="App 2.zip" length="5000" sparkle:edSignature="full"/>
    <sparkle:deltas>
      <enclosure url="90.delta" length="9" sparkle:deltaFrom="90" sparkle:edSignature="old"/>
      <enclosure url="/100.delta" length="10" sparkle:deltaFrom="100" sparkle:edSignature="patch"/>
    </sparkle:deltas>
  </item>`)

  expect(findItem(xml, appcast, '100', mac)).toEqual({
    release: {
      version: '2.0',
      build: '200',
      date: Date.UTC(2025, 6, 1, 10),
      notes: { format: 'markdown', text: 'New' }
    },
    archive: { url: 'https://example.com/updates/App%202.zip', size: 5000, signature: 'full' },
    delta: { url: 'https://example.com/100.delta', size: 10, signature: 'patch' }
  })
})

test('findItem reads the attributes that Sparkle 1 puts on the enclosure', () => {
  const xml = feed(
    '<item><enclosure url="a.zip" sparkle:version="200" sparkle:shortVersionString="2.0"/></item>'
  )

  expect(findItem(xml, appcast, '100', mac)?.release).toMatchObject({
    version: '2.0',
    build: '200'
  })
})

test('findItem offers the newest build in any order, and only when it beats the installed one', () => {
  const builds = fc.uniqueArray(fc.integer({ min: 1, max: 9 }), { minLength: 1, maxLength: 8 })

  fc.assert(
    fc.property(builds, fc.integer({ min: 1, max: 9 }), (offered, installed) => {
      const newest = Math.max(...offered)
      const found = buildOf(feed(...offered.map((build) => item(`${build}`))), `${installed}`)

      expect(found).toBe(newest > installed ? `${newest}` : undefined)
    })
  )
})

test.for([
  ['a channel the app does not follow', '<sparkle:channel>nightly</sparkle:channel>'],
  ['a newer macOS', '<sparkle:minimumSystemVersion>15.3</sparkle:minimumSystemVersion>'],
  ['an older macOS', '<sparkle:maximumSystemVersion>15.1</sparkle:maximumSystemVersion>']
] as const)('findItem passes over a build for %s', ([, fields]) => {
  expect(buildOf(feed(item('300', fields), item('200')))).toBe('200')
})

test.for([
  ['the channel the app follows', '<sparkle:channel>beta</sparkle:channel>'],
  ['this macOS at the least', '<sparkle:minimumSystemVersion>15.2</sparkle:minimumSystemVersion>'],
  ['this macOS at the most', '<sparkle:maximumSystemVersion>15.2</sparkle:maximumSystemVersion>']
] as const)('findItem takes a build for %s', ([, fields]) => {
  expect(buildOf(feed(item('300', fields), item('200')))).toBe('300')
})

test('findItem offers an Apple silicon build to Apple silicon alone', () => {
  const xml = feed(
    item('300', '<sparkle:hardwareRequirements>arm64</sparkle:hardwareRequirements>'),
    item('200')
  )

  expect(buildOf(xml, '100', { ...mac, arch: 'arm64' })).toBe('300')
  expect(buildOf(xml, '100', { ...mac, arch: 'x64' })).toBe('200')
})
