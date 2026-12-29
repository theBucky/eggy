<script lang="ts">
  import { SidebarMenu } from '$primitives/ui/sidebar'
  import SidebarEntry from '$source/sidebar-entry.svelte'
  import SidebarSection from '$source/sidebar-section.svelte'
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
      <SidebarEntry
        name={entry.package.name}
        status={packages.statusOf(entry)}
        selected={entry.id === selected}
        onselect={() => onselect(entry.id)}
      />
    {/each}
  </SidebarMenu>
</SidebarSection>
