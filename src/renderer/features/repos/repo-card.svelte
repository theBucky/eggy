<script lang="ts">
  import { nameOf, tilde } from '$client/paths'
  import FailureText from '$primitives/failure-text.svelte'
  import ListCard from '$primitives/list-card.svelte'
  import { Item, ItemActions, ItemContent, ItemDescription, ItemTitle } from '$primitives/ui/item'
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
  {#each rows as entry (entry.id)}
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
  <Item role="listitem">
    <ItemContent>
      <ItemTitle>
        <button type="button" class="stretched min-w-0" onclick={() => onselect(entry.id)}>
          <span class="block truncate-fade">{nameOf(repo.path)}</span>
        </button>
      </ItemTitle>
      <ItemDescription>
        <span class="flex gap-2">
          <span class="max-w-1/2 shrink-0 truncate-fade">{repo.branch}</span>
          {#if task?.status === 'failed'}
            <FailureText message={task.message} />
          {:else if offsets}
            <span class="text-info">{offsets}</span>
          {/if}
        </span>
      </ItemDescription>
    </ItemContent>
    {#if behind(entry) || pull}
      <ItemActions>
        <PullButton {repos} {entry} command={pull ?? (diverged(entry) ? 'rebase' : 'pull')} />
      </ItemActions>
    {/if}
  </Item>
{/snippet}
