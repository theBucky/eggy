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
	data-slot="card"
	class={cn(
		"flex min-h-0 flex-col overflow-clip rounded-3xl bg-card shadow-[inset_0_0_0_1px_var(--border)]",
		className
	)}
	{...restProps}
>
	{@render children?.()}
</div>
