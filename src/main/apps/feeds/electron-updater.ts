import { existsSync } from 'node:fs'
import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import { gt, prerelease, valid } from 'semver'
import { parse } from 'yaml'
import { z } from 'zod'
import type { Notes } from '$shared/apps'
import type { Bundle } from '../bundle'
import { fetchFeed } from './feed'
import type { Feed, Framework, Update } from './feed'
import { fetchGitHubReleases } from './github-releases'
import type { GitHubRelease } from './github-releases'
import { parseDate, parseReply } from './parse'
import { parseUpdateInfo, pickArchive } from './update-info'
import type { UpdateInfo } from './update-info'
import { verifyChecksum, verifySigner } from './verify'

const Generic = z.object({
  provider: z.literal('generic'),
  url: z.string(),
  channel: z.string().default('latest')
})

type Generic = z.infer<typeof Generic>

const GitHub = z.object({
  provider: z.literal('github'),
  owner: z.string(),
  repo: z.string(),
  channel: z.string().default('latest')
})

type GitHub = z.infer<typeof GitHub>

const Config = z.discriminatedUnion('provider', [Generic, GitHub])

const LatestRelease = z.object({ tag_name: z.string() })

type Channel = string | number | undefined

async function fetchInfo(url: string): Promise<UpdateInfo> {
  return parseUpdateInfo(await (await fetchFeed(url)).text())
}

function offer(bundle: Bundle, info: UpdateInfo, base: string, notes?: Notes): Array<Update> {
  if (!gt(info.version, bundle.version)) {
    return []
  }

  const file = pickArchive(info.files, process.arch)

  return [
    {
      release: {
        version: info.version,
        build: info.version,
        date: parseDate(info.releaseDate),
        url: new URL(file.url, base).href,
        size: file.size,
        notes
      },
      verify: async (archive, replacement) => {
        await verifyChecksum(archive, 'sha512', 'base64', file.sha512)
        await verifySigner(bundle.path, replacement)
      }
    }
  ]
}

export function genericFeed(bundle: Bundle, { url, channel }: Omit<Generic, 'provider'>): Feed {
  const base = url.endsWith('/') ? url : `${url}/`
  const file = new URL(`${channel}-mac.yml`, base).href

  return { url: file, check: async () => offer(bundle, await fetchInfo(file), base) }
}

function follows(installed: Channel, candidate: Channel): boolean {
  if (installed === 'alpha' || installed === 'beta') {
    return candidate === undefined || candidate === 'beta' || candidate === installed
  }

  return candidate === installed
}

async function findTag(
  releases: string,
  entries: Array<GitHubRelease>,
  installed: string
): Promise<string | undefined> {
  const channel = prerelease(installed)?.[0]

  if (channel === undefined) {
    const response = await fetchFeed(`${releases}/latest`, {
      headers: { accept: 'application/json' }
    })

    return parseReply(LatestRelease, await response.json()).tag_name
  }

  return entries.find(({ tag }) => valid(tag) && follows(channel, prerelease(tag)?.[0]))?.tag
}

export async function offerGitHubRelease(
  bundle: Bundle,
  releases: string,
  tag: string,
  channel: string,
  notes: Notes | undefined
): Promise<Array<Update>> {
  const base = `${releases}/download/${tag}/`
  const info = await fetchInfo(`${base}${prerelease(tag)?.[0] ?? channel}-mac.yml`)

  // electron-builder uploads files to GitHub with dashes in place of spaces.
  const files = info.files.map((file) => ({ ...file, url: file.url.replaceAll(' ', '-') }))

  return offer(bundle, { ...info, files }, base, notes)
}

function github(bundle: Bundle, config: GitHub): Feed {
  const releases = `https://github.com/${config.owner}/${config.repo}/releases`

  return {
    url: releases,
    check: async () => {
      const entries = await fetchGitHubReleases(releases)
      const tag = await findTag(releases, entries, bundle.version)

      if (tag === undefined) {
        throw new Error('The repository has no release for this channel.')
      }

      const notes = entries.find((entry) => entry.tag === tag)?.notes

      return offerGitHubRelease(bundle, releases, tag, config.channel, notes)
    }
  }
}

export const electronUpdater: Framework = async (bundle) => {
  const path = join(bundle.path, 'Contents/Resources/app-update.yml')

  if (!existsSync(path)) {
    return undefined
  }

  const config = Config.safeParse(parse(await readFile(path, 'utf8')))

  if (!config.success) {
    return undefined
  }

  return config.data.provider === 'generic'
    ? genericFeed(bundle, config.data)
    : github(bundle, config.data)
}
