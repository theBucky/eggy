import { app, ipcMain } from 'electron'
import type { Handlers } from '$platform/ipc'
import type { Requests } from '$shared/ipc'
import { discardWaiting, handlers as appHandlers } from './apps'
import { handlers as optimizeHandlers } from './optimize'
import { handlers as packageHandlers } from './packages'
import { handlers as repoHandlers } from './repos'
import { openShell } from './shell'

void app.whenReady().then(() => {
  const { window, send, handlers: shellHandlers } = openShell()

  const handlers: Handlers<Requests> = {
    ...shellHandlers,
    ...appHandlers(send),
    ...optimizeHandlers(send),
    ...packageHandlers(send),
    ...repoHandlers(window)
  }

  for (const [channel, handler] of Object.entries(handlers)) {
    ipcMain.handle(channel, handler)
  }
})

app.on('will-quit', discardWaiting)
