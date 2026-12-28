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
	data-slot="item-title"
	class={cn("flex w-full items-center gap-1 font-medium", className)}
	{...restProps}
>
	{@render children?.()}
</div>
