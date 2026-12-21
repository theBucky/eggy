import { contextBridge, ipcRenderer } from 'electron'
import type { IpcRendererEvent } from 'electron'
import type { Api, Events } from '$shared/ipc'

type Ipc = {
  invoke: Api['invoke']
  on: <Channel extends keyof Events>(
    channel: Channel,
    listener: (event: IpcRendererEvent, ...args: Events[Channel]) => void
  ) => void
}

const ipc: Ipc = ipcRenderer

const api: Api = {
  invoke: (channel, ...args) => ipc.invoke(channel, ...args),
  on: (channel, listener) => ipc.on(channel, (_, ...args) => listener(...args))
}

contextBridge.exposeInMainWorld('api', api)
