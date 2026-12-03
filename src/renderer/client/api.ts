import type { Api } from '$shared/ipc'

// Preload exposes this global through `contextBridge` before the renderer's first module runs.
declare const api: Api

export const { invoke, on } = api

export const { home, theme } = await invoke('launch')
