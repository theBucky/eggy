<script lang="ts">
  import { nameOf, tilde } from '$client/paths'
  import FailureText from '$primitives/failure-text.svelte'
  import ListCard from '$primitives/list-card.svelte'
  import { Badge } from '$primitives/ui/badge'
  import {
    Item,
    ItemActions,
    ItemContent,
    ItemDescription,
    ItemSeparator,
    ItemTitle
  } from '$primitives/ui/item'
  import StandingNote from '$source/standing-note.svelte'
  import PullButton from './pull-button.svelte'
  import { behind, diverged, offsetsOf, pendingPull } from './repos.svelte'
  import type { Entry, Repos } from './repos.svelte'

  let { repos, onselect }: { repos: Repos; onselect: (id: string) => void } = $props()

  const rows = $derived(
    repos.entries.filter(
      (entry) => behind(entry) || entry.task?.status === 'failed' || pendingPull(entry)
    )
  )
</script>

<ListCard title="Repositories">
  {#each rows as entry, index (entry.id)}
    {#if index > 0}<ItemSeparator decorative />{/if}
    {@render row(entry)}
  {:else}
    <StandingNote
      source={repos}
      empty={`Nothing under ${tilde(repos.root)} tracks an upstream branch.`}
    />
  {/each}
</ListCard>

{#snippet row(entry: Entry)}
  {@const { repo, task } = entry}
  {@const pull = pendingPull(entry)}
  {@const offsets = repo.tracking.sync && offsetsOf(repo.tracking.sync)}
  <Item size="xs" role="listitem">
    <ItemContent>
      <ItemTitle>
        <button type="button" class="stretched shrink-0" onclick={() => onselect(entry.id)}>
          {nameOf(repo.path)}
        </button>
        <Badge variant="secondary">{repo.branch}</Badge>
        {#if task?.status === 'failed'}
          <ItemDescription><FailureText message={task.message} /></ItemDescription>
        {:else if offsets}
          <Badge variant="info">{offsets}</Badge>
        {/if}
      </ItemTitle>
    </ItemContent>
    {#if behind(entry) || pull}
      <ItemActions class="relative">
        <PullButton {repos} {entry} command={pull ?? (diverged(entry) ? 'rebase' : 'pull')} />
      </ItemActions>
    {/if}
  </Item>
{/snippet}
