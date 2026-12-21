import { z } from 'zod'
import type { Bundle } from '../bundle'
import { fetchFeed } from './feed'
import type { Feed, Update } from './feed'
import { parseReply } from './parse'
import { verifySigner } from './verify'
import { compare } from './version'

const Offer = z.object({ url: z.string(), name: z.string() })

type Source = {
  url: string
  changelog: string
}

async function check(bundle: Bundle, source: Source): Promise<Array<Update>> {
  const response = await fetchFeed(source.url)

  if (response.status === 204) {
    return []
  }

  const offer = parseReply(Offer, await response.json())

  // Some feeds, like Figma's, answer with their latest release even when that one is installed.
  if (compare(offer.name, bundle.version) <= 0) {
    return []
  }

  return [
    {
      release: {
        version: offer.name,
        build: offer.name,
        date: undefined,
        url: new URL(offer.url, source.url).href,
        size: undefined,
        notes: { format: 'link', url: source.changelog }
      },
      verify: (_, replacement) => verifySigner(bundle.path, replacement)
    }
  ]
}

export function squirrelFeed(bundle: Bundle, source: Source): Feed {
  return { url: source.url, check: () => check(bundle, source) }
}
