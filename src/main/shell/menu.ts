import { app, Menu } from 'electron'
import type { BrowserWindow, MenuItemConstructorOptions } from 'electron'
import type { MenuCommand } from '$shared/shell'

export function installMenu(run: (command: MenuCommand) => void): void {
  const developer: Array<MenuItemConstructorOptions> = [
    { type: 'separator' },
    { role: 'forceReload' },
    { role: 'toggleDevTools' }
  ]

  Menu.setApplicationMenu(
    Menu.buildFromTemplate([
      {
        role: 'appMenu',
        submenu: [
          { role: 'about' },
          { type: 'separator' },
          { label: 'Settings…', accelerator: 'Command+,', click: () => run('settings') },
          { type: 'separator' },
          { role: 'services' },
          { type: 'separator' },
          { role: 'hide' },
          { role: 'hideOthers' },
          { role: 'unhide' },
          { type: 'separator' },
          { role: 'quit' }
        ]
      },
      { role: 'fileMenu' },
      { role: 'editMenu' },
      {
        role: 'viewMenu',
        submenu: [
          { label: 'Check for Upgrades', accelerator: 'Command+R', click: () => run('refresh') },
          { type: 'separator' },
          { role: 'togglefullscreen' },
          ...(app.isPackaged ? [] : developer)
        ]
      },
      { role: 'windowMenu' }
    ])
  )
}

export function installContextMenu(window: BrowserWindow): void {
  const copy = Menu.buildFromTemplate([{ role: 'copy' }])

  window.webContents.on('context-menu', (_, { selectionText }) => {
    if (selectionText !== '') {
      copy.popup({ window })
    }
  })
}
