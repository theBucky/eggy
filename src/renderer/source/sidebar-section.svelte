<script lang="ts">
  import ChevronRightIcon from '@lucide/svelte/icons/chevron-right'
  import DownloadIcon from '@lucide/svelte/icons/download'
  import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw'
  import type { Snippet } from 'svelte'
  import FluidHover from '$primitives/fluid-hover.svelte'
  import ToolbarButton from '$primitives/toolbar-button.svelte'
  import Toolbar from '$primitives/toolbar.svelte'
  import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '$primitives/ui/collapsible'
  import { SidebarGroupLabel } from '$primitives/ui/sidebar'
  import { cn } from '$primitives/utils'
  import type { Source } from './source.svelte'

  let {
    label,
    source,
    checkLabel,
    upgradeVerb,
    children
  }: {
    label: string
    source: Source
    checkLabel: string
    upgradeVerb: string
    children: Snippet
  } = $props()

  let open = $state(false)
</script>

<Collapsible bind:open>
  {#snippet child({ props })}
    <div {...props}>
      <div class="flex items-center gap-1 pr-2">
        <SidebarGroupLabel class="flex-1">
          {#snippet child({ props })}
            <CollapsibleTrigger {...props}>
              {label}
              <ChevronRightIcon
                class={cn(
                  'transition-[rotate] duration-200 ease-sharp icon-tertiary',
                  open &&
                    'invisible rotate-90 group-hover/label:visible group-focus-visible/label:visible'
                )}
              />
            </CollapsibleTrigger>
          {/snippet}
        </SidebarGroupLabel>
        <Toolbar>
          <ToolbarButton
            label={checkLabel}
            icon={RefreshCwIcon}
            size="icon-sm"
            busy={source.checking}
            disabled={source.busy}
            onclick={() => source.refresh()}
          />
          <ToolbarButton
            label="{upgradeVerb} {source.upgradable.length} outdated"
            icon={DownloadIcon}
            size="icon-sm"
            busy={source.bulk === 'running'}
            disabled={source.bulk !== 'ready'}
            onclick={() => source.upgradeOutdated()}
          />
        </Toolbar>
      </div>
      <CollapsibleContent hiddenUntilFound>
        <FluidHover class="pt-0.5">
          {@render children()}
        </FluidHover>
      </CollapsibleContent>
    </div>
  {/snippet}
</Collapsible>
