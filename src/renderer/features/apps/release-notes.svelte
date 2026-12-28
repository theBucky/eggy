<script lang="ts" module>
  import { renderToHtml } from '@pierre/words'
  import DOMPurify from 'dompurify'

  DOMPurify.addHook('afterSanitizeAttributes', (node) => {
    if (node.tagName === 'A') {
      node.setAttribute('target', '_blank')
    }
  })

  const decoder = new TextDecoder()

  function render(format: 'html' | 'markdown', text: string): string {
    const html = format === 'markdown' ? decoder.decode(renderToHtml(text, { cjk: true })) : text

    return DOMPurify.sanitize(html, {
      ALLOWED_TAGS: [
        'p',
        'br',
        'hr',
        'ul',
        'ol',
        'li',
        'blockquote',
        'pre',
        'code',
        'a',
        'h1',
        'h2',
        'h3',
        'h4',
        'h5',
        'h6',
        'strong',
        'b',
        'em',
        'i'
      ],
      ALLOWED_ATTR: ['href']
    })
  }
</script>

<script lang="ts">
  import IconExternalLink from '@tabler/icons-svelte/icons/external-link'
  import type { Notes } from '$client/mygo'
  import { horizontalScrollbar } from '$primitives/scrollbar'
  import { Button } from '$primitives/ui/button'

  let { notes }: { notes: Notes } = $props()

  function codeScrollbars(node: HTMLElement): () => void {
    const unmounts = Array.from(node.querySelectorAll('pre'), horizontalScrollbar)

    return () => {
      for (const unmount of unmounts) {
        unmount()
      }
    }
  }
</script>

{#if notes.format === 'link'}
  <Button href={notes.content} target="_blank">
    Open release notes
    <IconExternalLink data-icon="inline-end" />
  </Button>
{:else if notes.format === 'plain-text'}
  <p class="typeset text-base whitespace-pre-wrap select-text">{notes.content}</p>
{:else}
  {@const html = render(notes.format, notes.content)}
  {#key html}
    <div class="typeset text-base select-text" {@attach codeScrollbars}>
      {@html html}
    </div>
  {/key}
{/if}
