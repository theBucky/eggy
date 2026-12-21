import { screen, systemPreferences } from 'electron'
import type { BrowserWindow, Rectangle } from 'electron'
import { collapse, expand, expansionOf } from './expansion'
import type { Expansion } from './expansion'

systemPreferences.registerDefaults({ NSWindowResizeTime: 0.1 })

export type Resizer = {
  planExpansion: (width: number) => number
  planCollapse: () => number
  move: () => void
  collapsed: (bounds: Rectangle) => Rectangle
}

export function resizer(window: BrowserWindow, minWidth: number): Resizer {
  let expansion: (Expansion & { deferred: boolean }) | undefined
  let planned: Rectangle | undefined

  function plan(to: Rectangle): number {
    planned = to

    return (to.width - window.getBounds().width) / window.webContents.getZoomFactor()
  }

  function planExpansion(width: number): number {
    if (expansion !== undefined) {
      expansion.deferred = false

      return 0
    }

    const bounds = planned ?? window.getBounds()
    const area = screen.getDisplayMatching(bounds).workArea
    const wanted = expansionOf(bounds, area, Math.round(width * window.webContents.getZoomFactor()))

    if (wanted.width === 0) {
      return 0
    }

    expansion = { ...wanted, deferred: false }

    return plan(expand(bounds, wanted))
  }

  function collapsed(bounds: Rectangle): Rectangle {
    return expansion === undefined ? bounds : collapse(bounds, expansion, minWidth)
  }

  function planCollapse(): number {
    if (expansion === undefined) {
      return 0
    }

    if (window.isFullScreen()) {
      expansion.deferred = true

      return 0
    }

    const bounds = planned ?? window.getBounds()
    const to = collapsed(bounds)

    expansion = undefined

    if (to.width === bounds.width) {
      return 0
    }

    return plan(to)
  }

  // On macOS the animated bounds change blocks until the window reaches its destination.
  function move(): void {
    if (planned === undefined) {
      return
    }

    const to = planned

    planned = undefined
    window.setBounds(to, true)
  }

  window.on('leave-full-screen', () => {
    if (!expansion?.deferred) {
      return
    }

    planCollapse()
    move()
  })

  return { planExpansion, planCollapse, move, collapsed }
}
