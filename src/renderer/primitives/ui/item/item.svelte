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
			"relative flex w-full items-center gap-3 rounded-lg px-2.5 py-3 ring-ring transition-[background-color] duration-100 outline-none ring-inset",
			"[button]:hover:bg-hover [button]:focus-visible:ring-1 [button]:active:bg-accent [button]:aria-pressed:bg-accent",
			"has-[.stretched]:hover:bg-hover has-[.stretched:active]:bg-accent",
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
