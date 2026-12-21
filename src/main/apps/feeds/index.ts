import type { Bundle } from '../bundle'
import { electronUpdater } from './electron-updater'
import type { Feed, Framework, Update } from './feed'
import { knownApps } from './known-apps'
import { sparkle } from './sparkle'

const frameworks: Array<Framework> = [knownApps, sparkle, electronUpdater]

export async function feedOf(bundle: Bundle): Promise<Feed | undefined> {
  for (const framework of frameworks) {
    const feed = await framework(bundle)

    if (feed !== undefined) {
      return feed
    }
  }

  return undefined
}

export async function fetchUpdates(bundle: Bundle): Promise<Array<Update>> {
  const feed = await feedOf(bundle)

  if (feed === undefined) {
    throw new Error(`${bundle.name} no longer names its update feed.`)
  }

  return feed.check()
}
