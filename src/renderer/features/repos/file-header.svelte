<script lang="ts">
  import type { FileDiffMetadata } from '@pierre/diffs'
  import ChevronRightIcon from '@lucide/svelte/icons/chevron-right'
  import { nameOf } from '$client/paths'
  import { changesOf, HEADER_HEIGHT } from './diff-viewer'

  let {
    fileDiff,
    open,
    ontoggle
  }: { fileDiff: FileDiffMetadata; open: boolean; ontoggle: (open: boolean) => void } = $props()

  const { additions, deletions } = $derived(changesOf(fileDiff.hunks))
</script>

<button
  type="button"
  aria-expanded={open}
  onclick={() => ontoggle(!open)}
  class={[
    'flex w-full items-center justify-between gap-3 border-y pr-3 pl-5 font-sans text-sm text-muted-foreground outline-none select-none hover:bg-hover focus-visible:bg-muted',
    !open && 'border-b-transparent'
  ]}
  style="height: {HEADER_HEIGHT}px"
>
  <span class="flex min-w-0 items-center gap-2">
    <ChevronRightIcon
      class={[
        'size-3.5 shrink-0 transition-[rotate] duration-200 ease-sharp icon-tertiary',
        open && 'rotate-90'
      ]}
    />
    <span class="flex min-w-0">
      {#if fileDiff.prevName}
        {@render path(fileDiff.prevName)}
        <span class="mx-1 shrink-0">→</span>
      {/if}
      {@render path(fileDiff.name)}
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
</button>

{#snippet path(file: string)}
  {@const name = nameOf(file)}
  <span class="shrink-999999 truncate-fade">{file.slice(0, -name.length)}</span>
  <span class="truncate-fade last:text-foreground">{name}</span>
{/snippet}
