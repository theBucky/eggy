<script lang="ts">
	import { cn, type WithElementRef } from "$primitives/utils.js";
	import type { Snippet } from "svelte";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		children,
		child,
		class: className,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLElement>> & {
		child?: Snippet<[{ props: Record<string, unknown> }]>;
	} = $props();

	const mergedProps = $derived({
		class: cn("flex h-7.5 items-center gap-1 rounded-lg pl-2.5 text-sm text-muted-foreground transition-colors duration-100 ring-ring outline-none ring-inset hover:text-foreground focus-visible:ring-1 [&>svg]:size-3 [&>svg]:shrink-0",
			className
		),
		"data-slot": "sidebar-group-label",
		...restProps,
	});
</script>

{#if child}
	{@render child({ props: mergedProps })}
{:else}
	<div bind:this={ref} {...mergedProps}>
		{@render children?.()}
	</div>
{/if}
