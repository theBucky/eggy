import type { CommitReply } from '$shared/repos'
import { git, messageOf } from './git'

export async function showCommit(path: string, hash: string): Promise<CommitReply> {
  // A merge diffs against its first parent, since combined diffs have no patch form to parse. The
  // prefixes override `diff.noprefix`, whose paths the parser misreads.
  const shown = await git(path, [
    'show',
    '--no-show-signature',
    '--no-color',
    '--no-ext-diff',
    '--src-prefix=a/',
    '--dst-prefix=b/',
    '--diff-merges=first-parent',
    '--ignore-all-space',
    '--ignore-blank-lines',
    '--format=%b%x00',
    hash
  ])

  if (!shown.ok) {
    return { status: 'failed', message: messageOf(shown) }
  }

  const split = shown.stdout.indexOf('\0')

  return {
    status: 'shown',
    body: shown.stdout.slice(0, split).trim(),
    patch: shown.stdout.slice(split + 1)
  }
}
