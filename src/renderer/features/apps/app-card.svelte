<script lang="ts">
  import type { App, Release } from '$client/mygo'
  import FailureText from '$primitives/failure-text.svelte'
  import { clauses, megabytes } from '$primitives/format'
  import ListCard from '$primitives/list-card.svelte'
  import { Item, ItemContent, ItemDescription, ItemMedia, ItemTitle } from '$primitives/ui/item'
  import RowStep from '$source/row-step.svelte'
  import StandingNote from '$source/standing-note.svelte'
  import { failureOf, labelOf, releaseOf } from './apps.svelte'
  import type { Apps, Entry } from './apps.svelte'

  let { apps, locked, onselect }: { apps: Apps; locked: boolean; onselect: (id: string) => void } =
    $props()

  function metaOf(app: App, release: Release): string {
    const bump =
      app.version === release.version
        ? `${labelOf(app)} → ${labelOf(release)}`
        : `${app.version} → ${release.version}`

    return clauses(bump, release.size !== undefined && megabytes(release.size))
  }
</script>

<ListCard title="Applications">
  {#each apps.rows as entry (entry.id)}
    {@render row(entry)}
  {:else}
    <StandingNote source={apps} empty="No applications." />
  {/each}
</ListCard>

{#snippet row(entry: Entry)}
  {@const { app } = entry}
  {@const release = releaseOf(entry)}
  {@const failed = failureOf(entry)}
  <Item role="listitem">
    <ItemMedia><img src={app.icon} alt="" /></ItemMedia>
    <ItemContent>
      <ItemTitle>
        <button type="button" class="stretched min-w-0" onclick={() => onselect(entry.id)}>
          <span class="block truncate-fade">{app.name}</span>
        </button>
      </ItemTitle>
      <ItemDescription>
        {#if failed}
          <FailureText message={failed.message} />
        {:else if release}
          {metaOf(app, release)}
        {:else}
          {labelOf(app)}
        {/if}
      </ItemDescription>
    </ItemContent>
    <RowStep step={apps.stepOf(entry)} {locked} />
  </Item>
{/snippet}
