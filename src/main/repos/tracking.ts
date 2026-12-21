import { z } from 'zod'
import type { Commit, History, Sync, Tracking } from '$shared/repos'
import { git } from './git'
import { pagesOf } from './remote'

const Counts = z
  .tuple([z.coerce.number().int(), z.coerce.number().int()])
  .transform(([ahead, behind]): Sync => ({ ahead, behind }))

async function readSync(path: string): Promise<Sync | undefined> {
  const { stdout } = await git(path, ['rev-list', '--left-right', '--count', 'HEAD...@{upstream}'])

  return Counts.safeParse(stdout.trim().split('\t')).data
}

const log = ['log', '--no-show-signature', '--max-count=10', '--format=%h%x1f%s%x1f%an%x1f%ct']

const LogLine = z.tuple([z.string(), z.string(), z.string(), z.coerce.number()])

function parseLog(stdout: string, pages?: string): Array<Commit> {
  return stdout.split('\n').flatMap((line) => {
    const fields = LogLine.safeParse(line.split('\u001f'))

    if (!fields.success) {
      return []
    }

    const [hash, subject, author, seconds] = fields.data
    const url = pages === undefined ? undefined : `${pages}${hash}`

    return [{ hash, subject, author, date: seconds * 1000, url }]
  })
}

async function readHistory(path: string, pages: string | undefined): Promise<History> {
  const [unpushed, bases] = await Promise.all([
    git(path, [...log, '@{upstream}..HEAD']),
    git(path, ['merge-base', '--all', 'HEAD', '@{upstream}'])
  ])

  const pushed = await git(path, [
    ...log,
    ...(unpushed.ok ? bases.stdout.trim().split('\n') : ['HEAD'])
  ])

  return {
    unpushed: parseLog(unpushed.stdout),
    pushed: parseLog(pushed.stdout, pages)
  }
}

export async function readTracking(path: string): Promise<Tracking> {
  const url = (await git(path, ['ls-remote', '--get-url'])).stdout.trim()
  const pages = pagesOf(url)
  const [sync, history] = await Promise.all([readSync(path), readHistory(path, pages?.commits)])

  return { remote: { url, page: pages?.repo }, sync, history }
}
