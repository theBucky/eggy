import type { Events as AppEvents, Requests as AppRequests } from './apps'
import type { Events as OptimizeEvents, Requests as OptimizeRequests } from './optimize'
import type { Events as PackageEvents, Requests as PackageRequests } from './packages'
import type { Requests as RepoRequests } from './repos'
import type { Events as ShellEvents, Requests as ShellRequests } from './shell'

type Join<Left, Right extends Record<keyof Left & keyof Right, never>> = Left & Right

export type Requests = Join<
  Join<Join<Join<AppRequests, OptimizeRequests>, PackageRequests>, RepoRequests>,
  ShellRequests
>

export type Events = Join<Join<Join<AppEvents, OptimizeEvents>, PackageEvents>, ShellEvents>

export type Api = {
  invoke: <Channel extends keyof Requests>(
    channel: Channel,
    ...args: Parameters<Requests[Channel]>
  ) => Promise<ReturnType<Requests[Channel]>>
  on: <Channel extends keyof Events>(
    channel: Channel,
    listener: (...args: Events[Channel]) => void
  ) => void
}
