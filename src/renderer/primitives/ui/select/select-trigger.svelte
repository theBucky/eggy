<script lang="ts">
	import { Select as SelectPrimitive } from "bits-ui";
	import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
	import { buttonVariants } from "$primitives/ui/button/index.js";
	import { cn, type WithoutChild } from "$primitives/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithoutChild<SelectPrimitive.TriggerProps> = $props();
</script>

<SelectPrimitive.Trigger
	bind:ref
	data-slot="select-trigger"
	class={cn(buttonVariants({ variant: "outline", size: "lg" }), className)}
	{...restProps}
>
	{@render children?.()}
	<ChevronDownIcon class="size-3.5! icon" />
</SelectPrimitive.Trigger>
