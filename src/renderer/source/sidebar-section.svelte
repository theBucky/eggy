<script lang="ts">
  import IconChevronRight from '@tabler/icons-svelte/icons/chevron-right'
  import IconCloudDownload from '@tabler/icons-svelte/icons/cloud-download'
  import IconRefresh from '@tabler/icons-svelte/icons/refresh'
  import type { Snippet } from 'svelte'
  import ToolbarButton from '$primitives/toolbar-button.svelte'
  import Toolbar from '$primitives/toolbar.svelte'
  import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '$primitives/ui/collapsible'
  import { SidebarGroup, SidebarGroupLabel } from '$primitives/ui/sidebar'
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
    <SidebarGroup {...props}>
      <div class="flex items-center gap-1">
        <SidebarGroupLabel class="flex-1">
          {#snippet child({ props })}
            <CollapsibleTrigger {...props}>
              {label}
              <IconChevronRight
                class={cn(
                  'transition-transform duration-collapsible ease-out-expo',
                  open && 'rotate-90'
                )}
              />
            </CollapsibleTrigger>
          {/snippet}
        </SidebarGroupLabel>
        <Toolbar>
          <ToolbarButton
            label={checkLabel}
            icon={IconRefresh}
            busy={source.checking}
            disabled={source.busy}
            onclick={() => source.refresh()}
          />
          <ToolbarButton
            label="{upgradeVerb} {source.upgradable.length} outdated"
            icon={IconCloudDownload}
            busy={source.bulk === 'running'}
            disabled={source.bulk !== 'ready'}
            onclick={() => source.upgradeOutdated()}
          />
        </Toolbar>
      </div>
      <CollapsibleContent hiddenUntilFound>
        <div class="pt-1">
          {@render children()}
        </div>
      </CollapsibleContent>
    </SidebarGroup>
  {/snippet}
</Collapsible>
