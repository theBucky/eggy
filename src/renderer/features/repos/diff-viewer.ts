import { CodeView, createCSSVariablesTheme, registerCustomTheme } from '@pierre/diffs'
import type { CodeViewOptions, Hunk } from '@pierre/diffs'
import { WorkerPoolManager } from '@pierre/diffs/worker'
import HighlightWorker from '@pierre/diffs/worker/worker-portable.js?worker'

type Changes = { additions: number; deletions: number }

export const HEADER_HEIGHT = 36
const LINE_HEIGHT = 20

const name = 'app'

registerCustomTheme(name, async () => createCSSVariablesTheme({ name, fontStyle: false }))

// A lone theme name pins the viewer to the scheme that theme declares, whereas a pair follows the
// system.
const theme = { light: name, dark: name }

const highlighter = new WorkerPoolManager(
  { workerFactory: () => new HighlightWorker(), poolSize: 2 },
  { theme }
)

export function createViewer(
  render: Pick<CodeViewOptions<undefined, undefined>, 'renderCodeViewHeader' | 'renderCustomHeader'>
): CodeView {
  return new CodeView(
    {
      theme,
      diffStyle: 'unified',
      diffIndicators: 'none',
      hunkSeparators: 'metadata',
      overflow: 'wrap',
      stickyHeaders: true,
      layout: { paddingTop: 0, paddingBottom: 0, gap: 0 },
      itemMetrics: {
        lineHeight: LINE_HEIGHT,
        diffHeaderHeight: HEADER_HEIGHT,
        hunkSeparatorHeight: LINE_HEIGHT
      },
      unsafeCSS: `
      :host {
        --diffs-foreground: light-dark(#141414eb, #d6d6dd);
        --diffs-background: var(--background);
        --diffs-token-comment: light-dark(#141414ad, #6e7781);
        --diffs-token-keyword: light-dark(#b3003f, #82d2ce);
        --diffs-token-string: light-dark(#8f84e0, #e394dc);
        --diffs-token-string-expression: var(--diffs-token-string);
        --diffs-token-function: light-dark(#db704b, #efb080);
        --diffs-token-constant: light-dark(#206595, #f8c762);
        --diffs-token-link: light-dark(#3c7cab, #87c3ff);
        --diffs-font-family: var(--font-mono);
        --diffs-header-font-family: var(--font-mono);
        --diffs-font-size: 12px;
        --diffs-line-height: ${LINE_HEIGHT}px;
        --diffs-addition-color-override: var(--added);
        --diffs-deletion-color-override: var(--removed);
        --diffs-bg-addition-override: var(--added-line);
        --diffs-bg-addition-number-override: var(--added-line);
        --diffs-bg-deletion-override: var(--removed-line);
        --diffs-bg-deletion-number-override: var(--removed-line);
        --diffs-fg-number-override: var(--placeholder);
        --diffs-bg-separator-override: var(--muted);
      }
      [data-line-type^='change'] {
        --mix-light: 0%;
        --mix-dark: 0%;
      }
      [data-column-number] {
        border-right-color: transparent;
      }
      [data-separator='metadata'] {
        height: ${LINE_HEIGHT}px;
      }
      [data-separator='metadata'] [data-separator-wrapper] {
        background-color: transparent;
        color: var(--muted-foreground);
        font-size: 12px;
        line-height: 16px;
      }
      [data-diffs-header][data-sticky] {
        top: -1px;
      }
    `,
      ...render
    },
    highlighter
  )
}

export function changesOf(hunks: Array<Hunk>): Changes {
  return {
    additions: hunks.reduce((sum, hunk) => sum + hunk.additionLines, 0),
    deletions: hunks.reduce((sum, hunk) => sum + hunk.deletionLines, 0)
  }
}
