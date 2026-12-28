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
  import SidebarSection from '$source/sidebar-section.svelte'
  import StatusDot from '$source/status-dot.svelte'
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

<SidebarSection label="Repositories" source={repos} checkLabel="Refresh" upgradeVerb="Pull">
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
              <SidebarMenu class="pt-0.5 pb-2">
                {#each entries as entry (entry.id)}
                  {@const status = repos.statusOf(entry)}
                  <SidebarMenuItem>
                    <SidebarMenuButton
                      isActive={entry.id === selected}
                      onclick={() => onselect(entry.id)}
                    >
                      <StatusDot {status} />
                      <span class="flex-1 truncate-fade">{nameOf(entry.repo.path)}</span>
                      {#if status === 'failed'}
                        <SidebarMenuBadge variant="destructive">failed</SidebarMenuBadge>
                      {:else if status === 'outdated'}
                        <SidebarMenuBadge variant="info">
                          ↓{entry.repo.tracking.sync?.behind}
                        </SidebarMenuBadge>
                      {:else if entry.task?.status === 'pulled' && entry.task.added > 0}
                        <SidebarMenuBadge variant="success">+{entry.task.added}</SidebarMenuBadge>
                      {/if}
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                {/each}
              </SidebarMenu>
            </CollapsibleContent>
          </SidebarMenuItem>
        {/snippet}
      </Collapsible>
    {/each}
  </SidebarMenu>
</SidebarSection>
