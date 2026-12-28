<script lang="ts">
  import type { Snippet } from 'svelte'
  import { verticalScrollbar } from './scrollbar'

  let {
    title,
    icon,
    subtitle,
    actions,
    children
  }: {
    title: string
    icon?: string
    subtitle?: Snippet
    actions?: Snippet
    children: Snippet
  } = $props()
</script>

<div class="absolute inset-0 flex flex-col">
  <div class="h-8 shrink-0 [--app-region:drag]"></div>
  <div
    class="mb-2 flex min-h-0 flex-1 flex-col overflow-y-auto px-6 pb-6 overflow-fade-y *:mx-auto *:w-full *:max-w-settings"
    {@attach verticalScrollbar}
  >
    <div class="flex shrink-0 items-center gap-3 pt-2 pl-2 [--app-region:drag]">
      {#if icon}
        <img src={icon} alt="" class="-ml-1 size-10 shrink-0" />
      {/if}
      <div class="flex min-w-0 flex-1 flex-col gap-0.5">
        <div class="flex h-8 items-center justify-between gap-4">
          <h1 class="truncate text-lg font-medium">{title}</h1>
          {#if actions}
            <div class="flex shrink-0 gap-2">{@render actions()}</div>
          {/if}
        </div>
        {@render subtitle?.()}
      </div>
    </div>

    {@render children()}
  </div>
</div>
