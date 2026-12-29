<script lang="ts">
  import { nameOf, tilde } from '$client/paths'
  import { plural } from '$primitives/english'
  import FailureText from '$primitives/failure-text.svelte'
  import ListCard from '$primitives/list-card.svelte'
  import { Item, ItemContent, ItemDescription, ItemTitle } from '$primitives/ui/item'
  import RowStep from '$source/row-step.svelte'
  import StandingNote from '$source/standing-note.svelte'
  import { offsetsOf } from './repos.svelte'
  import type { Entry, Repos } from './repos.svelte'

  let {
    repos,
    locked,
    onselect
  }: { repos: Repos; locked: boolean; onselect: (id: string) => void } = $props()
</script>

<ListCard title="Repositories">
  {#each repos.rows as entry (entry.id)}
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
          {:else if task?.status === 'pulled' && task.added > 0}
            {plural(task.added, 'commit', 'commits')} added
          {:else if offsets}
            <span class="text-info">{offsets}</span>
          {/if}
        </span>
      </ItemDescription>
    </ItemContent>
    <RowStep step={repos.stepOf(entry)} {locked} />
  </Item>
{/snippet}
