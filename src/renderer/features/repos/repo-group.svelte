<script lang="ts">
  import FolderIcon from '@lucide/svelte/icons/folder'
  import FolderOpenIcon from '@lucide/svelte/icons/folder-open'
  import { SvelteSet } from 'svelte/reactivity'
  import { nameOf } from '$client/paths'
  import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '$primitives/ui/collapsible'
  import {
    SidebarMenu,
    SidebarMenuBadge,
    SidebarMenuButton,
    SidebarMenuItem
  } from '$primitives/ui/sidebar'
  import SidebarEntry from '$source/sidebar-entry.svelte'
  import SidebarSection from '$source/sidebar-section.svelte'
  import { behind } from './repos.svelte'
  import type { Repos } from './repos.svelte'

  let {
    repos,
    selected,
    onselect
  }: {
    repos: Repos
    selected: string | undefined
    onselect: (id: string) => void
  } = $props()

  const expanded = new SvelteSet<string>()

  function setExpanded(dir: string, open: boolean): void {
    if (open) {
      expanded.add(dir)
    } else {
      expanded.delete(dir)
    }
  }
</script>

<SidebarSection label="Repositories">
  <SidebarMenu>
    {#each repos.folders as { dir, label, entries } (dir)}
      {@const open = expanded.has(dir)}
      <Collapsible bind:open={() => open, (value) => setExpanded(dir, value)}>
        {#snippet child({ props })}
          <SidebarMenuItem {...props}>
            <CollapsibleTrigger>
              {#snippet child({ props })}
                <SidebarMenuButton {...props}>
                  {#if open}
                    <FolderOpenIcon />
                  {:else}
                    <FolderIcon />
                  {/if}
                  <span class="flex-1 truncate-fade">{label}</span>
                  {#if !open}
                    {@const outdated = entries.filter(behind).length}
                    {#if outdated > 0}
                      <SidebarMenuBadge>{outdated} outdated</SidebarMenuBadge>
                    {/if}
                  {/if}
                </SidebarMenuButton>
              {/snippet}
            </CollapsibleTrigger>
            <CollapsibleContent hiddenUntilFound>
              <div class="pt-0.5 pb-2">
                <SidebarMenu>
                  {#each entries as entry (entry.id)}
                    {@const status = repos.statusOf(entry)}
                    <SidebarEntry
                      name={nameOf(entry.repo.path)}
                      {status}
                      selected={entry.id === selected}
                      onselect={() => onselect(entry.id)}
                    >
                      {#if status === 'check-failed' || status === 'upgrade-failed'}
                        <SidebarMenuBadge variant="destructive">failed</SidebarMenuBadge>
                      {:else if status === 'outdated' || status === 'diverged'}
                        <SidebarMenuBadge variant="info">
                          ↓{entry.repo.tracking.sync?.behind}
                        </SidebarMenuBadge>
                      {:else if entry.task?.status === 'pulled' && entry.task.added > 0}
                        <SidebarMenuBadge variant="success">+{entry.task.added}</SidebarMenuBadge>
                      {/if}
                    </SidebarEntry>
                  {/each}
                </SidebarMenu>
              </div>
            </CollapsibleContent>
          </SidebarMenuItem>
        {/snippet}
      </Collapsible>
    {/each}
  </SidebarMenu>
</SidebarSection>
