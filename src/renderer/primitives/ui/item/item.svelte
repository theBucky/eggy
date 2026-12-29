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
			"relative flex min-h-14 w-full items-center gap-3 rounded-[inherit] p-3 ring-ring outline-none ring-inset",
			"[button]:not-aria-pressed:hover:bg-hover [button]:focus-visible:ring-1 [button]:aria-pressed:bg-accent",
			"has-[.stretched]:hover:bg-hover has-[.stretched:focus-visible]:ring-1",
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
