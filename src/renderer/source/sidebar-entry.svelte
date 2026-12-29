<script lang="ts">
  import type { Snippet } from 'svelte'
  import { SidebarMenuButton, SidebarMenuItem } from '$primitives/ui/sidebar'
  import StatusDot from './status-dot.svelte'
  import type { Status } from './status'

  let {
    name,
    icon,
    status,
    selected,
    onselect,
    children
  }: {
    name: string
    icon?: string
    status: Status
    selected: boolean
    onselect: () => void
    children?: Snippet
  } = $props()
</script>

<SidebarMenuItem>
  <SidebarMenuButton isActive={selected} onclick={onselect}>
    <StatusDot {status} />
    {#if icon}
      <img src={icon} alt="" class="size-5 shrink-0" />
    {/if}
    <span class="flex-1 truncate-fade">{name}</span>
    {@render children?.()}
  </SidebarMenuButton>
</SidebarMenuItem>
