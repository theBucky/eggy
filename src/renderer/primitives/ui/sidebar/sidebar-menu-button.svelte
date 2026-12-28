<script lang="ts">
	import { cn, type WithElementRef } from "$primitives/utils.js";
	import type { HTMLButtonAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		isActive = false,
		children,
		...restProps
	}: WithElementRef<HTMLButtonAttributes, HTMLButtonElement> & { isActive?: boolean } = $props();
</script>

<!-- An icon takes a 20px slot, of which padding leaves 16px to draw in. -->
<button
	bind:this={ref}
	type="button"
	data-slot="sidebar-menu-button"
	data-active={isActive}
	class={cn(
		"flex h-8 w-full items-center gap-2 rounded-lg px-2 text-left text-base text-foreground-secondary transition-colors duration-100 ring-ring outline-none ring-inset hover:bg-hover focus-visible:ring-1 active:bg-accent data-active:bg-accent data-active:text-foreground [&>svg]:size-5 [&>svg]:shrink-0 [&>svg]:p-0.5 [&>svg]:icon",
		className
	)}
	{...restProps}
>
	{@render children?.()}
</button>
