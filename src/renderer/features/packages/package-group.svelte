<script lang="ts">
  import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '$primitives/ui/sidebar'
  import SidebarSection from '$source/sidebar-section.svelte'
  import StatusDot from '$source/status-dot.svelte'
  import type { Packages } from './packages.svelte'

  let {
    packages,
    selected,
    onselect
  }: { packages: Packages; selected: string | undefined; onselect: (id: string) => void } = $props()

  const shown = $derived(
    packages.entries.filter(
      ({ package: pkg, task }) => pkg.requested || pkg.state === 'outdated' || task !== undefined
    )
  )
</script>

<SidebarSection
  label="Packages"
  source={packages}
  checkLabel="Check for upgrades"
  upgradeVerb="Upgrade"
>
  <SidebarMenu>
    {#each shown as entry (entry.id)}
      <SidebarMenuItem>
        <SidebarMenuButton isActive={entry.id === selected} onclick={() => onselect(entry.id)}>
          <StatusDot status={packages.statusOf(entry)} />
          <span class="flex-1 truncate-fade">{entry.package.name}</span>
        </SidebarMenuButton>
      </SidebarMenuItem>
    {/each}
  </SidebarMenu>
</SidebarSection>
