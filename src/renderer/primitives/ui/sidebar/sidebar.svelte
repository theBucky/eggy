<script lang="ts">
	import { cn, type WithElementRef } from "$primitives/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> = $props();

	let open = $state(true);

	function onkeydown(event: KeyboardEvent): void {
		if (event.key === "b" && (event.metaKey || event.ctrlKey)) {
			event.preventDefault();
			open = !open;
		}
	}
</script>

<svelte:window {onkeydown} />

<div
	bind:this={ref}
	data-slot="sidebar"
	inert={!open}
	class={cn(
		"flex h-full w-sidebar shrink-0 flex-col bg-sidebar shadow-[inset_-1px_0_0_var(--border)] transition-[margin] duration-200 ease-sharp motion-reduce:transition-none inert:-ml-65",
		className
	)}
	{...restProps}
>
	{@render children?.()}
</div>
