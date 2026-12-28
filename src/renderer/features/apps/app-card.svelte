<script lang="ts">
  import type { App, Release } from '$client/mygo'
  import FailureText from '$primitives/failure-text.svelte'
  import { clauses, megabytes } from '$primitives/format'
  import ListCard from '$primitives/list-card.svelte'
  import {
    Item,
    ItemActions,
    ItemContent,
    ItemDescription,
    ItemMedia,
    ItemSeparator,
    ItemTitle
  } from '$primitives/ui/item'
  import StandingNote from '$source/standing-note.svelte'
  import { failureOf, labelOf, releaseOf } from './apps.svelte'
  import type { Apps, Entry } from './apps.svelte'
  import UpgradeButton from './upgrade-button.svelte'

  let { apps, onselect }: { apps: Apps; onselect: (id: string) => void } = $props()

  const rows = $derived(apps.entries.filter((entry) => releaseOf(entry) || failureOf(entry)))

  function metaOf(app: App, release: Release): string {
    const bump =
      app.version === release.version
        ? `${labelOf(app)} → ${labelOf(release)}`
        : `${app.version} → ${release.version}`

    return clauses(bump, release.size !== undefined && megabytes(release.size))
  }
</script>

<ListCard title="Applications">
  {#each rows as entry, index (entry.id)}
    {#if index > 0}<ItemSeparator decorative />{/if}
    {@render row(entry)}
  {:else}
    <StandingNote source={apps} empty="No applications." />
  {/each}
</ListCard>

{#snippet row(entry: Entry)}
  {@const { app } = entry}
  {@const release = releaseOf(entry)}
  {@const failed = failureOf(entry)}
  <Item size="xs" role="listitem">
    <ItemMedia variant="image"><img src={app.icon} alt="" /></ItemMedia>
    <ItemContent>
      <ItemTitle>
        <button type="button" class="stretched truncate" onclick={() => onselect(entry.id)}>
          {app.name}
        </button>
      </ItemTitle>
      <ItemDescription>
        {#if failed}
          <FailureText message={failed.message} />
        {:else if release}
          <span class="font-mono">{metaOf(app, release)}</span>
        {/if}
      </ItemDescription>
    </ItemContent>
    {#if release}
      <ItemActions class="relative"><UpgradeButton {apps} {entry} /></ItemActions>
    {/if}
  </Item>
{/snippet}
