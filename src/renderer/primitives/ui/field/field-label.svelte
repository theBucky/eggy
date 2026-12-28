<script lang="ts">
	import { Label as LabelPrimitive } from "bits-ui";
	import { cn } from "$primitives/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: LabelPrimitive.RootProps = $props();
</script>

<LabelPrimitive.Root bind:ref data-slot="field-label" class={cn("w-fit", className)} {...restProps} />
