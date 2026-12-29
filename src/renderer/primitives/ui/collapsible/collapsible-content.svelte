<script lang="ts">
	import { Collapsible as CollapsiblePrimitive } from "bits-ui";
	import { cn, type WithoutChild } from "$primitives/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithoutChild<CollapsiblePrimitive.ContentProps> = $props();
</script>

<!-- bits-ui measures height before nested folders expand and sets the transition
     duration to zero inline while measuring on close. -->
<CollapsiblePrimitive.Content
	bind:ref
	data-slot="collapsible-content"
	class={cn(
		"grid grid-cols-1 grid-rows-[1fr] transition-[grid-template-rows,opacity] duration-200 ease-sharp motion-reduce:transition-none data-starting-style:grid-rows-[0fr] data-starting-style:opacity-0 data-ending-style:grid-rows-[0fr] data-ending-style:opacity-0 data-ending-style:duration-200!",
		className
	)}
	{...restProps}
>
	<div class="min-h-0 overflow-clip">{@render children?.()}</div>
</CollapsiblePrimitive.Content>
