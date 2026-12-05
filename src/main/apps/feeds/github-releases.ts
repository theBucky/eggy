import { net } from 'electron'
import { prerelease } from 'semver'
import type { Notes } from '$shared/apps'
import type { Bundle } from '../bundle'
import { parseXml } from '../xml'
import { fetchFeed, type Feed } from './feed'
import { verifySigner } from './verify'
import { compare } from './version'

export type GitHubRelease = {
  tag: string
  date: number | undefined
  notes: Notes | undefined
}

type Source = {
  repo: string
  asset: (tag: string) => string
}

const tagLink = /\/tag\/([^/]+)$/

export async function fetchGitHubReleases(releases: string): Promise<GitHubRelease[]> {
  const atom = await (await fetchFeed(`${releases}.atom`)).text()

  return [...parseXml(atom).getElementsByTagName('entry')].flatMap((entry) => {
    const link = entry.getElementsByTagName('link').item(0)?.getAttribute('href')
    const tag = tagLink.exec(link ?? '')?.[1]

    if (tag === undefined) return []

    const date = Date.parse(entry.getElementsByTagName('updated').item(0)?.textContent ?? '')
    const content = entry.getElementsByTagName('content').item(0)?.textContent?.trim()

    return [
      {
        tag,
        date: Number.isNaN(date) ? undefined : date,
        // GitHub fills in an empty description with this placeholder.
        notes: content && content !== 'No content.' ? { format: 'html', text: content } : undefined
      }
    ]
  })
}

export function githubReleasesFeed(bundle: Bundle, { repo, asset }: Source): Feed {
  const releases = `https://github.com/${repo}/releases`

  return {
    url: releases,
    check: async () => {
      const newer = (await fetchGitHubReleases(releases))
        .filter(({ tag }) => prerelease(tag) === null && compare(tag, bundle.version) > 0)
        .toSorted((a, b) => compare(b.tag, a.tag))

      for (const { tag, date, notes } of newer) {
        const url = `${releases}/download/${tag}/${asset(tag)}`
        const response = await net.fetch(url, { method: 'HEAD' })

        // A release can ship without a build for macOS.
        if (response.status === 404) continue

        if (!response.ok) throw new Error(`The update feed answered with HTTP ${response.status}.`)

        return [
          {
            release: {
              version: tag,
              build: tag,
              date,
              url,
              size: Number(response.headers.get('content-length')) || undefined,
              notes
            },
            verify: (_, replacement) => verifySigner(bundle.path, replacement)
          }
        ]
      }

      return []
    }
  }
}
