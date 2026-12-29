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
	role="list"
	data-slot="item-group"
	class={cn(
		"flex w-full flex-col",
		"*:relative *:first:rounded-t-3xl *:last:rounded-b-3xl",
		"*:not-last:after:pointer-events-none *:not-last:after:absolute *:not-last:after:inset-x-3 *:not-last:after:bottom-0 *:not-last:after:h-px *:not-last:after:bg-divider",
		className
	)}
	{...restProps}
>
	{@render children?.()}
</div>
