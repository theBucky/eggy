<script lang="ts">
	import { Switch as SwitchPrimitive } from "bits-ui";
	import { cn, type WithoutChildrenOrChild } from "$primitives/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		checked = $bindable(false),
		...restProps
	}: WithoutChildrenOrChild<SwitchPrimitive.RootProps> = $props();
</script>

<SwitchPrimitive.Root
	bind:ref
	bind:checked
	data-slot="switch"
	class={cn(
		"group/switch inline-flex h-5 w-8 shrink-0 items-center rounded-full bg-secondary p-0.5 transition-colors duration-100 outline-none focus-visible:outline-1 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid data-checked:bg-primary data-disabled:opacity-50",
		className
	)}
	{...restProps}
>
	<SwitchPrimitive.Thumb
		data-slot="switch-thumb"
		class="pointer-events-none block size-4 rounded-full bg-white shadow-thumb transition-[translate,scale] [transition-duration:200ms,50ms] ease-heavy group-active/switch:scale-98 data-checked:translate-x-3 motion-reduce:transition-none"
	/>
</SwitchPrimitive.Root>
