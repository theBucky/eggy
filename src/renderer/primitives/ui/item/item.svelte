<script lang="ts">
	import { cn, type WithElementRef } from "$primitives/utils.js";
	import type { Snippet } from "svelte";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		child,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> & {
		child?: Snippet<[{ props: Record<string, unknown> }]>;
	} = $props();

	const mergedProps = $derived({
		class: cn(
			"relative isolate flex min-h-14 w-full items-center gap-3 px-3 py-2 outline-none before:absolute before:inset-1 before:-z-10 before:rounded-xl before:ring-ring before:transition-colors before:duration-100 before:ring-inset",
			"[button]:hover:before:bg-hover [button]:focus-visible:before:ring-1 [button]:active:before:bg-accent [button]:aria-pressed:before:bg-accent",
			"has-[.stretched]:hover:before:bg-hover has-[.stretched:active]:before:bg-accent",
			className
		),
		"data-slot": "item",
		...restProps,
	});
</script>

{#if child}
	{@render child({ props: mergedProps })}
{:else}
	<div bind:this={ref} {...mergedProps}>
		{@render mergedProps.children?.()}
	</div>
{/if}
