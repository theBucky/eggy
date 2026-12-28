<script lang="ts">
	import { Select as SelectPrimitive } from "bits-ui";
	import CheckIcon from "@lucide/svelte/icons/check";
	import { cn, type WithoutChild } from "$primitives/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		value,
		label,
		children: childrenProp,
		...restProps
	}: WithoutChild<SelectPrimitive.ItemProps> = $props();
</script>

<SelectPrimitive.Item
	bind:ref
	{value}
	{label}
	data-slot="select-item"
	data-fluid-hover-item
	class={cn(
		"flex h-8 items-center gap-2 px-2 text-base outline-none data-disabled:pointer-events-none data-disabled:text-foreground-quaternary",
		className
	)}
	{...restProps}
>
	{#snippet children({ selected, highlighted })}
		<span class="flex-1 truncate">
			{#if childrenProp}
				{@render childrenProp({ selected, highlighted })}
			{:else}
				{label || value}
			{/if}
		</span>
		{#if selected}
			<CheckIcon class="size-3.5 shrink-0 icon-tertiary" />
		{/if}
	{/snippet}
</SelectPrimitive.Item>
