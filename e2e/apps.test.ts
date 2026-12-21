import { execFileSync, spawn } from 'node:child_process'
import { createHash } from 'node:crypto'
import { once } from 'node:events'
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import type { Page } from 'playwright-core'
import { expect, onTestFinished, test } from 'vitest'
import { z } from 'zod'
import { makeApp } from '../src/main/apps/fixtures/sample-app'
import { makeSigner } from '../src/main/apps/fixtures/signer'
import { makeMac, openEggy } from './eggy'

const Address = z.object({ port: z.number() })
const Box = z.object({ x: z.number(), y: z.number(), height: z.number() })

const id = 'com.example.eggy-e2e'

async function serve(files: Map<string, Buffer | string>): Promise<string> {
  const server = createServer(({ url = '' }, response) => {
    const file = files.get(url)

    response.writeHead(file === undefined ? 404 : 200).end(file)
  }).listen(0, '127.0.0.1')

  await once(server, 'listening')
  onTestFinished(() => {
    server.close()
  })

  return `http://127.0.0.1:${Address.parse(server.address()).port}`
}

function zipRelease(added: Array<string> = []): Buffer {
  const folder = mkdtempSync(join(tmpdir(), 'eggy-release-'))
  const archive = join(folder, 'Sample.zip')
  const app = join(folder, 'release/Sample.app')

  makeApp(app, { id, version: '2.0.0' })

  for (const name of added) {
    writeFileSync(join(app, 'Contents', name), 'added after signing')
  }

  execFileSync('/usr/bin/ditto', ['-c', '-k', join(folder, 'release'), archive])

  const zip = readFileSync(archive)

  rmSync(folder, { recursive: true })

  return zip
}

function versionOf(app: string): string {
  return execFileSync(
    '/usr/bin/plutil',
    ['-extract', 'CFBundleShortVersionString', 'raw', join(app, 'Contents/Info.plist')],
    { encoding: 'utf8' }
  ).trim()
}

type SparkleApp = {
  home: string
  zip: Buffer
  signed?: Buffer
  notes?: string
  executable?: string
}

async function installSparkleApp({
  home,
  zip,
  signed = zip,
  notes = 'Fixes everything.',
  executable
}: SparkleApp): Promise<string> {
  const signer = makeSigner()
  const app = join(home, 'Applications/Sample.app')

  const origin = await serve(
    new Map<string, Buffer | string>([
      ['/Sample.zip', zip],
      [
        '/appcast.xml',
        `<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel><item>
<sparkle:version>2.0.0</sparkle:version>
<description><![CDATA[${notes}]]></description>
<enclosure url="Sample.zip" sparkle:edSignature="${signer.sign(signed)}"/>
</item></channel></rss>`
      ]
    ])
  )

  makeApp(app, {
    id,
    version: '1.0.0',
    executable,
    info: { SUFeedURL: `${origin}/appcast.xml`, SUPublicEDKey: signer.key }
  })
  mkdirSync(join(app, 'Contents/Frameworks/Sparkle.framework'), { recursive: true })

  return app
}

async function check(page: Page): Promise<void> {
  await page.getByRole('button', { name: 'Check', exact: true }).click()
  await page.getByRole('heading', { name: '1 upgrade waiting' }).waitFor()
}

function upgrade(page: Page): Promise<void> {
  return page.getByRole('button', { name: 'Upgrade', exact: true }).click()
}

test('upgrading replaces the app with the signed release and trashes the old one', async () => {
  const mac = makeMac()
  const app = await installSparkleApp({ home: mac.home, zip: zipRelease() })
  const page = await openEggy(mac)

  await check(page)
  await page.getByRole('main').getByRole('button', { name: 'Sample' }).click()
  await page.getByText('Fixes everything.').waitFor()
  await upgrade(page)
  await page.getByText('Upgraded', { exact: true }).waitFor()

  expect(versionOf(app)).toBe('2.0.0')
  expect(versionOf(join(mac.trash, 'Sample.app'))).toBe('1.0.0')
  expect(readdirSync(join(mac.home, 'Applications'))).toEqual(['Sample.app'])
})

test('a release that the app key did not sign is refused and the app stays', async () => {
  const mac = makeMac()
  const app = await installSparkleApp({
    home: mac.home,
    zip: zipRelease(),
    signed: Buffer.from('another release')
  })
  const page = await openEggy(mac)

  await check(page)
  await upgrade(page)
  await page.getByText("The update's signature doesn't match the app's key.").waitFor()

  expect(versionOf(app)).toBe('1.0.0')
  expect(readdirSync(join(mac.home, 'Applications'))).toEqual(['Sample.app'])
})

test('a running app is force quit only after confirmation', async () => {
  const mac = makeMac()
  const app = await installSparkleApp({
    home: mac.home,
    zip: zipRelease(),
    executable: '/bin/sleep'
  })
  const running = spawn(join(app, 'Contents/MacOS/Sample'), ['300'])

  onTestFinished(() => {
    running.kill()
  })

  const page = await openEggy(mac)
  const dialog = page.getByRole('alertdialog', { name: 'Sample is running' })

  await check(page)
  await upgrade(page)
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await page.getByRole('button', { name: 'Upgrade', exact: true, disabled: false }).waitFor()

  expect(running.exitCode ?? running.signalCode).toBeNull()
  expect(versionOf(app)).toBe('1.0.0')
  expect(readdirSync(join(mac.home, 'Applications'))).toEqual(['Sample.app'])

  await upgrade(page)
  await dialog.getByRole('button', { name: 'Quit and upgrade' }).click()
  await page.getByRole('heading', { name: 'Everything is up to date' }).waitFor()

  expect(running.signalCode).toBe('SIGKILL')
  expect(versionOf(app)).toBe('2.0.0')
})

test('the scrollbar of a tall code block waits right below the notes and drags the code', async () => {
  const mac = makeMac()
  const code = Array.from({ length: 80 }, () => 'wide '.repeat(100)).join('\n')

  await installSparkleApp({ home: mac.home, zip: zipRelease(), notes: `<pre>${code}</pre>` })

  const page = await openEggy(mac)

  await check(page)
  await page.getByRole('main').getByRole('button', { name: 'Sample' }).click()

  const notes = page.locator('section .overflow-y-auto')
  const bar = page.locator('[data-axis="x"] > .scrollbar')
  const thumb = bar.locator('.scrollbar-thumb')

  await notes.hover()
  await page.mouse.wheel(200, 0)
  await bar.hover()

  const port = Box.parse(await notes.boundingBox())
  const track = Box.parse(await bar.boundingBox())

  expect(track.y).toBeCloseTo(port.y + port.height, 0)

  const held = Box.parse(await thumb.boundingBox())

  await page.mouse.move(held.x + 10, held.y + 2)
  await page.mouse.down()
  await page.mouse.move(held.x + 110, held.y + 2)
  await page.mouse.up()
  await expect.poll(async () => (await thumb.boundingBox())?.x).toBeCloseTo(held.x + 100, 0)
})

test('an electron-updater release altered after signing is refused', async () => {
  const mac = makeMac()
  const zip = zipRelease(['payload'])
  const name = `Sample-${process.arch}.zip`
  const digest = createHash('sha512').update(zip).digest('base64')
  const app = join(mac.home, 'Applications/Sample.app')

  const origin = await serve(
    new Map<string, Buffer | string>([
      [`/${name}`, zip],
      ['/latest-mac.yml', `version: 2.0.0\nfiles:\n  - url: ${name}\n    sha512: ${digest}\n`]
    ])
  )

  makeApp(app, { id, version: '1.0.0' })
  mkdirSync(join(app, 'Contents/Resources'))
  writeFileSync(
    join(app, 'Contents/Resources/app-update.yml'),
    `provider: generic\nurl: ${origin}\n`
  )

  const page = await openEggy(mac)

  await check(page)
  await upgrade(page)
  await page.getByText("The update isn't signed by the app's developer.").waitFor()

  expect(versionOf(app)).toBe('1.0.0')
})
