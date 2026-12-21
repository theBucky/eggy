<script lang="ts">
  import { tilde } from '$client/paths'
  import { Button } from '$primitives/ui/button'
  import { Field, FieldContent, FieldDescription, FieldTitle } from '$primitives/ui/field'
  import type { Repos } from './repos.svelte'

  let { repos }: { repos: Repos } = $props()
</script>

<Field orientation="horizontal">
  <FieldContent>
    <FieldTitle>Repository folder</FieldTitle>
    <FieldDescription>
      <span class="font-mono select-text">{tilde(repos.root)}</span>
    </FieldDescription>
  </FieldContent>
  <Button disabled={repos.busy} onclick={() => repos.chooseRoot()}>Change</Button>
</Field>
