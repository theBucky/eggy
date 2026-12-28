<script lang="ts">
  import { tilde } from '$client/paths'
  import { Button } from '$primitives/ui/button'
  import { Field, FieldContent, FieldDescription, FieldTitle } from '$primitives/ui/field'
  import type { Repos } from './repos.svelte'

  let { repos }: { repos: Repos } = $props()
</script>

<Field>
  <FieldContent>
    <FieldTitle>Repository folder</FieldTitle>
    <FieldDescription>
      <span class="wrap-anywhere select-text">{tilde(repos.root)}</span>
    </FieldDescription>
  </FieldContent>
  <Button variant="outline" size="lg" disabled={repos.busy} onclick={() => repos.chooseRoot()}
    >Change</Button
  >
</Field>
