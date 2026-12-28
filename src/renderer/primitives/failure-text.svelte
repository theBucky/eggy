<script lang="ts">
  let { message }: { message: string } = $props()
</script>

<span class="block min-w-0 truncate text-destructive">{message}</span>
