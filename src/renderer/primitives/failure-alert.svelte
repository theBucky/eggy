<script lang="ts">
  import CircleAlertIcon from '@lucide/svelte/icons/circle-alert'
  import { Alert, AlertDescription, AlertTitle } from './ui/alert'

  let { title, message }: { title: string; message: string } = $props()
</script>

<div class="shrink-0">
  <Alert variant="destructive">
    <CircleAlertIcon />
    <AlertTitle>{title}</AlertTitle>
    <AlertDescription>
      <p class="wrap-anywhere whitespace-pre-wrap select-text">{message}</p>
    </AlertDescription>
  </Alert>
</div>
