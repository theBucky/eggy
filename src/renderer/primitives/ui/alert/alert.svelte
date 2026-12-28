<script lang="ts" module>
	import { type VariantProps, tv } from "tailwind-variants";

	export const alertVariants = tv({
		base: "grid w-full grid-cols-[auto_1fr] gap-x-2 rounded-xl p-3 text-base [&>svg]:mt-0.5 [&>svg]:size-4",
		variants: {
			variant: {
				default: "bg-info-soft shadow-[inset_0_0_0_1px_var(--info-soft)] [&>svg]:text-icon-accent",
				destructive: "bg-destructive-soft shadow-[inset_0_0_0_1px_var(--destructive-soft)] [&>svg]:text-icon-danger",
			},
		},
		defaultVariants: {
			variant: "default",
		},
	});

	export type AlertVariant = VariantProps<typeof alertVariants>["variant"];
</script>

<script lang="ts">
	import { cn, type WithElementRef } from "$primitives/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		variant = "default",
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> & {
		variant?: AlertVariant;
	} = $props();
</script>

<div
	bind:this={ref}
	data-slot="alert"
	role="alert"
	class={cn(alertVariants({ variant }), className)}
	{...restProps}
>
	{@render children?.()}
</div>
