<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Card } from './ui/card'
  import { cn } from './utils'

  let {
    title,
    actions,
    class: className,
    children
  }: {
    title: string
    actions?: Snippet
    class?: string
    children: Snippet
  } = $props()
</script>

<section class={cn('flex flex-col gap-3', className)}>
  <div class="flex h-4.5 shrink-0 items-center justify-between gap-4 pl-2">
    <h2 class="truncate text-sm text-foreground-secondary">{title}</h2>
    {@render actions?.()}
  </div>
  <Card>{@render children()}</Card>
</section>
