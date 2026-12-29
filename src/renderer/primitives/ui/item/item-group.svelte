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
		"*:not-first:after:pointer-events-none *:not-first:after:absolute *:not-first:after:inset-x-3 *:not-first:after:top-0 *:not-first:after:h-px *:not-first:after:bg-divider",
		// The highlight of a row replaces the dividers on both of its sides.
		"[&>:is(:has(.stretched,>button):hover,:has([aria-pressed=true]))]:after:hidden",
		"[&>:is(:has(.stretched,>button):hover,:has([aria-pressed=true]))+*]:after:hidden",
		className
	)}
	{...restProps}
>
	{@render children?.()}
</div>
