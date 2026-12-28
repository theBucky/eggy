<script lang="ts">
	import LoaderIcon from "@lucide/svelte/icons/loader";
	import { cn } from "$primitives/utils.js";
	import type { ComponentProps } from "svelte";

	let { class: className, ...restProps }: ComponentProps<typeof LoaderIcon> = $props();
</script>

<LoaderIcon
	role="status"
	aria-label="Loading"
	data-slot="spinner"
	class={cn("size-3.5 shrink-0 icon motion-safe:animate-spin", className)}
	{...restProps}
/>
