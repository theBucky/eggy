<script lang="ts">
  import ChevronRightIcon from '@lucide/svelte/icons/chevron-right'
  import type { Snippet } from 'svelte'
  import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '$primitives/ui/collapsible'
  import { SidebarGroupLabel } from '$primitives/ui/sidebar'

  let { label, children }: { label: string; children: Snippet } = $props()

  let open = $state(false)
</script>

<Collapsible bind:open>
  <div class="grid">
    <SidebarGroupLabel>
      {#snippet child({ props })}
        <CollapsibleTrigger {...props}>
          {label}
          <ChevronRightIcon
            class={[
              'transition-[rotate] duration-200 ease-sharp icon-tertiary',
              open &&
                'invisible rotate-90 group-hover/label:visible group-focus-visible/label:visible'
            ]}
          />
        </CollapsibleTrigger>
      {/snippet}
    </SidebarGroupLabel>
  </div>
  <CollapsibleContent hiddenUntilFound>
    <div class="pt-0.5">
      {@render children()}
    </div>
  </CollapsibleContent>
</Collapsible>
