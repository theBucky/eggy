<script lang="ts">
  import { on } from 'svelte/events'
  import FailureAlert from '$primitives/failure-alert.svelte'
  import MetaLink from '$primitives/meta-link.svelte'
  import MetaList from '$primitives/meta-list.svelte'
  import MetaText from '$primitives/meta-text.svelte'
  import Page from '$primitives/page.svelte'
  import { verticalScrollbar } from '$primitives/scrollbar'
  import Section from '$primitives/section.svelte'
  import { Badge } from '$primitives/ui/badge'
  import DetailAction from '$source/detail-action.svelte'
  import type { StatusBadge } from '$source/status'
  import type { Entry, Packages } from './packages.svelte'

  let { packages, entry }: { packages: Packages; entry: Entry } = $props()

  const { package: pkg, task } = $derived(entry)
  const output = $derived(task === undefined || task.status === 'queued' ? undefined : task.output)

  const badge = $derived.by((): StatusBadge | undefined => {
    if (packages.checking) {
      return { label: 'Checking', variant: 'secondary' }
    }

    if (pkg.state === 'pinned') {
      return { label: 'Pinned', variant: 'secondary' }
    }

    if (pkg.state === 'outdated') {
      return { label: 'Upgrade available', variant: 'info' }
    }

    if (task?.status === 'upgraded') {
      return { label: 'Upgraded', variant: 'success' }
    }

    return packages.listing?.status === 'checked'
      ? { label: 'Up to date', variant: 'success' }
      : undefined
  })

  function follow(node: HTMLElement): () => void {
    let following = true

    const observer = new MutationObserver(() => {
      if (following) {
        node.scrollTop = node.scrollHeight
      }
    })

    const off = on(node, 'scroll', () => {
      following = node.scrollHeight - node.scrollTop - node.clientHeight < 1
    })

    observer.observe(node, { childList: true, subtree: true, characterData: true })

    return () => {
      observer.disconnect()
      off()
    }
  }
</script>

<Page title={pkg.name} subtitle={pkg.description ? description : undefined} {actions}>
  <MetaList>
    <MetaText term="Installed" value={pkg.version}>
      {#if badge}
        <Badge variant={badge.variant}>{badge.label}</Badge>
      {/if}
    </MetaText>
    {#if pkg.latest !== pkg.version}
      <MetaText term="Latest" value={pkg.latest} />
    {/if}
    {#if pkg.tap}
      <MetaText term="Tap" value={pkg.tap} />
    {/if}
    {#if pkg.homepage}
      <MetaLink term="Homepage" href={pkg.homepage}>{pkg.homepage}</MetaLink>
    {/if}
  </MetaList>

  {#if packages.listing?.status === 'failed'}
    <FailureAlert title="Check failed" message={packages.listing.message} />
  {/if}

  {#if task?.status === 'failed'}
    <FailureAlert title="Upgrade failed" message={task.message} />
  {/if}

  {#if output !== undefined}
    <Section title="Output" class="min-h-40">
      <div
        class="my-2 overflow-y-auto px-3 py-1 overflow-fade-y"
        {@attach verticalScrollbar}
        {@attach follow}
      >
        <div
          class="font-mono text-sm leading-5 break-all whitespace-pre-wrap text-foreground-secondary select-text"
        >
          {#each output.trimEnd().split('\n') as line, index (index)}
            <p class="min-h-lh">
              {#if line.startsWith('==> ')}
                <span class="text-info">==&gt;</span>
                <span class="text-foreground">{line.slice(4)}</span>
              {:else if line.startsWith('Error: ')}
                <span class="text-destructive">{line}</span>
              {:else}
                {line}
              {/if}
            </p>
          {/each}
        </div>
      </div>
    </Section>
  {/if}
</Page>

{#snippet description()}{pkg.description}{/snippet}

{#snippet actions()}
  <DetailAction source={packages} {entry} />
{/snippet}
