<script lang="ts">
  import FailureText from '$primitives/failure-text.svelte'
  import { clauses } from '$primitives/format'
  import ListCard from '$primitives/list-card.svelte'
  import ListNote from '$primitives/list-note.svelte'
  import { Item, ItemContent, ItemDescription } from '$primitives/ui/item'
  import RowStep from '$source/row-step.svelte'
  import RowTitle from '$source/row-title.svelte'
  import StandingNote from '$source/standing-note.svelte'
  import type { Entry, Packages } from './packages.svelte'

  let {
    packages,
    locked,
    onselect
  }: { packages: Packages; locked: boolean; onselect: (id: string) => void } = $props()
</script>

<ListCard title="Packages">
  {#each packages.rows as entry (entry.id)}
    {@render row(entry)}
  {/each}
  {#if packages.listing?.status === 'failed'}
    <ListNote><FailureText message={packages.listing.message} /></ListNote>
  {:else if packages.rows.length === 0}
    <StandingNote source={packages} empty="No packages." />
  {/if}
</ListCard>

{#snippet row(entry: Entry)}
  {@const { package: pkg, task } = entry}
  <Item role="listitem">
    <ItemContent>
      <RowTitle name={pkg.name} onselect={() => onselect(entry.id)} />
      <ItemDescription>
        {#if task?.status === 'failed'}
          <FailureText message={task.message} />
        {:else}
          {clauses(
            pkg.state === 'outdated' ? `${pkg.version} → ${pkg.latest}` : pkg.version,
            !pkg.requested && 'dependency'
          )}
        {/if}
      </ItemDescription>
    </ItemContent>
    <RowStep step={packages.stepOf(entry)} {locked} />
  </Item>
{/snippet}
