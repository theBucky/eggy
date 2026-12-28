<script lang="ts">
  import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '$primitives/ui/sidebar'
  import SidebarSection from '$source/sidebar-section.svelte'
  import StatusDot from '$source/status-dot.svelte'
  import type { Apps } from './apps.svelte'

  let {
    apps,
    selected,
    onselect
  }: { apps: Apps; selected: string | undefined; onselect: (id: string) => void } = $props()
</script>

<SidebarSection
  label="Applications"
  source={apps}
  checkLabel="Check for upgrades"
  upgradeVerb="Upgrade"
>
  <SidebarMenu>
    {#each apps.entries as entry (entry.id)}
      {@const { app } = entry}
      <SidebarMenuItem>
        <SidebarMenuButton isActive={entry.id === selected} onclick={() => onselect(entry.id)}>
          <StatusDot status={apps.statusOf(entry)} />
          <img src={app.icon} alt="" class="size-5 shrink-0" />
          <span class="flex-1 truncate-fade">{app.name}</span>
        </SidebarMenuButton>
      </SidebarMenuItem>
    {/each}
  </SidebarMenu>
</SidebarSection>
