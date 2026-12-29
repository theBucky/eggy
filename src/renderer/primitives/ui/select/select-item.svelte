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
	class={cn(
		"relative isolate flex h-8 items-center gap-2 px-3.5 text-base outline-none before:absolute before:inset-x-1.5 before:inset-y-0 before:-z-10 before:rounded-lg data-highlighted:before:bg-accent data-disabled:pointer-events-none data-disabled:text-foreground-quaternary",
		className
	)}
	{...restProps}
>
	{#snippet children({ selected, highlighted })}
		<span class="flex-1 truncate-fade">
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
