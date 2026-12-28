<script lang="ts">
	import { cn, type WithElementRef } from "$primitives/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> = $props();
</script>

<div
	bind:this={ref}
	role="group"
	data-slot="field"
	class={cn("flex min-h-14 w-full items-center gap-5 p-3", className)}
	{...restProps}
>
	{@render children?.()}
</div>
