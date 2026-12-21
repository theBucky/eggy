import type { Failure } from './failure'

export type Commit = {
  hash: string
  subject: string
  author: string
  date: number
  url: string | undefined
}

export type History = {
  unpushed: Array<Commit>
  pushed: Array<Commit>
}

export type Sync = {
  ahead: number
  behind: number
}

export type Tracking = {
  remote: { url: string; page: string | undefined }
  sync: Sync | undefined
  history: History
}

export type Repo = Tracking & {
  path: string
  commonDir: string
  branch: string
  upstream: string
}

export type FetchOutcome = { status: 'fetched' } | Failure

export type FetchResult = { tracking: Tracking; outcome: FetchOutcome }

export type PullCommand = 'pull' | 'rebase'

export type PullOutcome = { status: 'current' } | { status: 'updated'; count: number } | Failure

export type PullResult = { tracking: Tracking; outcome: PullOutcome }

export type CommitReply = { status: 'shown'; body: string; patch: string } | Failure

export type Requests = {
  chooseRoot: (current: string) => string | undefined
  scanRepos: (root: string) => Array<Repo>
  fetchRepo: (path: string) => FetchResult
  pullRepo: (path: string, command: PullCommand) => PullResult
  showCommit: (path: string, hash: string) => CommitReply
}
