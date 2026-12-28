<script lang="ts">
	import { Collapsible as CollapsiblePrimitive } from "bits-ui";
	import { cn } from "$primitives/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: CollapsiblePrimitive.ContentProps = $props();
</script>

<!-- A growing grid row keeps open content sized by what is inside, where bits-ui's measured height
     goes stale once a nested folder opens. bits-ui zeroes the duration inline while it measures
     closing content, which would snap it shut. -->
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
