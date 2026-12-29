<script lang="ts">
  import { SidebarMenu } from '$primitives/ui/sidebar'
  import SidebarEntry from '$source/sidebar-entry.svelte'
  import SidebarSection from '$source/sidebar-section.svelte'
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
      <SidebarEntry
        name={entry.app.name}
        icon={entry.app.icon}
        status={apps.statusOf(entry)}
        selected={entry.id === selected}
        onselect={() => onselect(entry.id)}
      />
    {/each}
  </SidebarMenu>
</SidebarSection>
