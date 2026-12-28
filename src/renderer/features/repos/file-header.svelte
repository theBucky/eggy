<script lang="ts">
  import type { FileDiffMetadata } from '@pierre/diffs'
  import ChevronRightIcon from '@lucide/svelte/icons/chevron-right'
  import { Collapsible, CollapsibleTrigger } from '$primitives/ui/collapsible'
  import { cn } from '$primitives/utils'
  import { changesOf, HEADER_HEIGHT } from './diff-viewer'

  let {
    fileDiff,
    open,
    ontoggle
  }: { fileDiff: FileDiffMetadata; open: boolean; ontoggle: (open: boolean) => void } = $props()

  const directory = $derived(fileDiff.name.slice(0, fileDiff.name.lastIndexOf('/') + 1))
  const { additions, deletions } = $derived(changesOf(fileDiff.hunks))
</script>

<Collapsible bind:open={() => open, ontoggle}>
  <CollapsibleTrigger
    class={[
      'flex w-full items-center justify-between gap-3 border-y pr-2 pl-5 font-sans text-sm text-muted-foreground transition-colors duration-100 outline-none select-none hover:bg-hover focus-visible:bg-muted active:bg-accent',
      !open && 'border-b-transparent'
    ]}
    style="height: {HEADER_HEIGHT}px"
  >
    <span class="flex min-w-0 items-center gap-2">
      <ChevronRightIcon
        class={cn(
          'size-3.5 shrink-0 transition-[rotate] duration-200 ease-sharp icon-tertiary',
          open && 'rotate-90'
        )}
      />
      <span class="truncate" dir="rtl">
        <bdi>
          {#if fileDiff.prevName}{fileDiff.prevName} →
          {/if}{directory}<span class="text-foreground"
            >{fileDiff.name.slice(directory.length)}</span
          >
        </bdi>
      </span>
    </span>
    <span class="flex gap-2 tabular-nums">
      {#if additions > 0}
        <span class="text-success">+{additions}</span>
      {/if}
      {#if deletions > 0}
        <span class="text-destructive">-{deletions}</span>
      {/if}
    </span>
  </CollapsibleTrigger>
</Collapsible>
