import { readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { app, BrowserWindow, nativeTheme, shell } from 'electron'
import type { Rectangle } from 'electron'
import { z } from 'zod'
import { installContextMenu } from './menu'
import { resizer } from './resizer'
import type { Resizer } from './resizer'

const SavedBounds = z.object({
  x: z.number(),
  y: z.number(),
  width: z.number(),
  height: z.number()
})

const path = join(app.getPath('userData'), 'window')

function savedBounds(): Rectangle | undefined {
  try {
    return SavedBounds.parse(JSON.parse(readFileSync(path, 'utf8')))
  } catch {
    return undefined
  }
}

function sidebarColor(): string {
  return nativeTheme.shouldUseDarkColors ? '#101010' : '#f5f5f5'
}

type MainWindow = { window: BrowserWindow; pane: Resizer }

export function createWindow(): MainWindow {
  const minWidth = 1150

  const window = new BrowserWindow({
    width: minWidth,
    height: 760,
    ...savedBounds(),
    minWidth,
    minHeight: 760,
    show: false,
    titleBarStyle: 'hidden',
    trafficLightPosition: { x: 18, y: 18 },
    backgroundColor: sidebarColor(),
    webPreferences: {
      preload: join(import.meta.dirname, '../preload/index.cjs'),
      spellcheck: false
    }
  })

  const pane = resizer(window, minWidth)

  installContextMenu(window)

  nativeTheme.on('updated', () => window.setBackgroundColor(sidebarColor()))

  window.once('ready-to-show', () => window.show())

  let quitting = false

  app.on('before-quit', () => {
    quitting = true
  })

  window.on('close', (event) => {
    if (!quitting) {
      event.preventDefault()
      window.hide()
    }

    writeFileSync(path, JSON.stringify(pane.collapsed(window.getNormalBounds())))
  })

  app.on('activate', () => window.show())

  window.webContents.setWindowOpenHandler(({ url }) => {
    if (['http:', 'https:'].includes(new URL(url).protocol)) {
      void shell.openExternal(url)
    }

    return { action: 'deny' }
  })

  if (!app.isPackaged && process.env.ELECTRON_RENDERER_URL) {
    void window.loadURL(process.env.ELECTRON_RENDERER_URL)
  } else {
    void window.loadFile(join(import.meta.dirname, '../renderer/index.html'))
  }

  return { window, pane }
}
