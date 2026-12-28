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
		"flex w-full flex-col gap-px px-2",
		"*:relative *:not-first:before:absolute *:not-first:before:inset-x-2.5 *:not-first:before:-top-px *:not-first:before:h-px *:not-first:before:bg-divider *:not-first:before:transition-opacity *:not-first:before:duration-160 *:not-first:before:ease-glide",
		// The highlight of a row replaces the dividers on both of its sides.
		"[&>:is(:has(.stretched):hover,:has(>button:hover),:has([aria-pressed=true]))]:before:opacity-0",
		"[&>:is(:has(.stretched):hover,:has(>button:hover),:has([aria-pressed=true]))+*]:before:opacity-0",
		className
	)}
	{...restProps}
>
	{@render children?.()}
</div>
