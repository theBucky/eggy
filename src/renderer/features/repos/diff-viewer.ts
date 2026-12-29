import { CodeView, registerCustomTheme } from '@pierre/diffs'
import type { CodeViewOptions, Hunk } from '@pierre/diffs'
import { WorkerPoolManager } from '@pierre/diffs/worker'
import HighlightWorker from '@pierre/diffs/worker/worker-portable.js?worker'

type Changes = { additions: number; deletions: number }

export const HEADER_HEIGHT = 36
const LINE_HEIGHT = 20

const name = 'app'

const scopes = {
  comment: ['comment', 'punctuation.definition.comment'],
  keyword: [
    'keyword',
    'storage',
    'constant.language',
    'keyword.operator.new',
    'keyword.operator.expression'
  ],
  string: ['string', 'punctuation.definition.string', 'markup.inline.raw'],
  function: ['entity.name.function', 'support.function'],
  number: ['constant.numeric', 'constant.character.escape'],
  property: [
    'entity.name.type',
    'support.type',
    'support.class',
    'support.type.property-name',
    'variable.other.constant',
    'variable.other.property',
    'variable.other.object.property',
    'meta.object-literal.key',
    'markup.heading'
  ],
  tag: ['entity.name.tag'],
  attribute: ['entity.other.attribute-name'],
  regex: ['string.regexp'],
  'language-variable': ['variable.language']
}

registerCustomTheme(name, async () => ({
  name,
  type: 'dark',
  colors: {
    'editor.foreground': 'var(--foreground)',
    'editor.background': 'var(--background)'
  },
  tokenColors: [
    ...Object.entries(scopes).map(([token, scope]) => ({
      scope,
      settings: { foreground: `var(--syntax-${token})` }
    })),
    { scope: 'keyword.operator', settings: { foreground: 'var(--foreground)' } }
  ]
}))

// A single theme name forces the declared dark scheme even in light mode.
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
        --diffs-font-family: var(--font-mono);
        --diffs-header-font-family: var(--font-mono);
        --diffs-font-size: 13px;
        --diffs-line-height: ${LINE_HEIGHT}px;
        --diffs-addition-color-override: var(--success);
        --diffs-deletion-color-override: var(--destructive);
        --diffs-bg-addition-override: var(--diff-added);
        --diffs-bg-addition-number-override: var(--diff-added);
        --diffs-bg-deletion-override: var(--diff-removed);
        --diffs-bg-deletion-number-override: var(--diff-removed);
        --diffs-bg-addition-emphasis-override: var(--diff-added-strong);
        --diffs-bg-deletion-emphasis-override: var(--diff-removed-strong);
        --diffs-fg-number-override: var(--muted-foreground);
        --diffs-fg-number-addition-override: var(--muted-foreground);
        --diffs-fg-number-deletion-override: var(--muted-foreground);
        --diffs-bg-separator-override: var(--muted);
      }
      [data-line-type^='change'] {
        --mix-light: 0%;
        --mix-dark: 0%;
      }
      [data-code] {
        container-type: inline-size;
      }
      [data-column-number] {
        min-width: 20px;
        padding-inline: 10px 12px;
        border-right: 0;
        font-size: 11px;
      }
      [data-line] {
        padding-inline: 0 12px;
      }
      [data-separator='metadata'] {
        height: ${LINE_HEIGHT}px;
      }
      [data-separator='metadata'] [data-separator-wrapper] {
        width: calc(100cqi - 100% - 12px);
        min-width: 0;
        background-color: transparent;
        padding-inline: 0;
        color: var(--muted-foreground);
        font-size: 11px;
        line-height: 16px;
        animation: truncate-fade 1ms both;
        animation-timeline: scroll(self x);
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
