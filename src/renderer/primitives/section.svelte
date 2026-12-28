<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { Attachment } from 'svelte/attachments'
  import { verticalScrollbar } from './scrollbar'
  import { Card } from './ui/card'

  let {
    title,
    actions,
    children,
    ...attachments
  }: {
    title: string
    actions?: Snippet
    children: Snippet
    [attachment: symbol]: Attachment<HTMLElement>
  } = $props()
</script>

<section class="flex min-h-40 flex-col gap-3">
  <div class="flex h-4.5 shrink-0 items-center justify-between gap-4 pl-2">
    <h2 class="truncate text-sm text-foreground-secondary">{title}</h2>
    {@render actions?.()}
  </div>
  <Card>
    <div
      class="my-2 overflow-y-auto px-scrollbar py-1 overflow-fade-y"
      {@attach verticalScrollbar}
      {...attachments}
    >
      {@render children()}
    </div>
  </Card>
</section>
