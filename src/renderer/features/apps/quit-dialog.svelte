<script lang="ts">
  import { list } from '$primitives/english'
  import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle
  } from '$primitives/ui/alert-dialog'
  import type { QuitPrompt } from './quit-prompt.svelte'

  let { prompt }: { prompt: QuitPrompt } = $props()

  const names = $derived(list.format(prompt.apps.map(({ name }) => name)))
</script>

<AlertDialog
  open={prompt.open}
  onOpenChange={(open) => {
    if (!open) {
      prompt.answer(false)
    }
  }}
>
  <AlertDialogContent>
    <AlertDialogHeader>
      <AlertDialogTitle>
        {prompt.apps.length === 1
          ? `${names} is running`
          : `${prompt.apps.length} apps are running`}
      </AlertDialogTitle>
    </AlertDialogHeader>
    <div class="flex flex-wrap gap-2 px-4 pb-3">
      {#each prompt.apps as app (app.path)}
        <img src={app.icon} alt="" class="size-8" />
      {/each}
    </div>
    <AlertDialogDescription>
      Upgrading force quits and reopens {names}, and unsaved changes are lost.
    </AlertDialogDescription>
    <AlertDialogFooter>
      <AlertDialogCancel>Cancel</AlertDialogCancel>
      <AlertDialogAction variant="destructive" onclick={() => prompt.answer(true)}>
        Quit and upgrade
      </AlertDialogAction>
    </AlertDialogFooter>
  </AlertDialogContent>
</AlertDialog>
