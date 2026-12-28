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
		"flex w-full flex-col gap-1 px-2",
		"*:relative *:not-first:after:absolute *:not-first:after:inset-x-2.5 *:not-first:after:-top-[2.5px] *:not-first:after:h-px *:not-first:after:bg-divider",
		// The highlight of a row replaces the dividers on both of its sides.
		"[&>:is(:has(.stretched):hover,:has(>button:hover),:has([aria-pressed=true]))]:after:hidden",
		"[&>:is(:has(.stretched):hover,:has(>button:hover),:has([aria-pressed=true]))+*]:after:hidden",
		className
	)}
	{...restProps}
>
	{@render children?.()}
</div>
