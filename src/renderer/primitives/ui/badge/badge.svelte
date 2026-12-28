<script lang="ts" module>
	import { type VariantProps, tv } from "tailwind-variants";

	export const badgeVariants = tv({
		base: "inline-flex h-5.5 shrink-0 items-center rounded-sm px-1 text-sm whitespace-nowrap",
		variants: {
			variant: {
				secondary: "bg-secondary text-foreground-secondary",
				info: "bg-info-soft text-info",
				success: "bg-success-soft text-success",
				destructive: "bg-destructive-soft text-destructive",
			},
		},
		defaultVariants: {
			variant: "secondary",
		},
	});

	export type BadgeVariant = VariantProps<typeof badgeVariants>["variant"];
</script>

<script lang="ts">
	import { cn, type WithElementRef } from "$primitives/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		variant = "secondary",
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLSpanElement>> & {
		variant?: BadgeVariant;
	} = $props();
</script>

<span
	bind:this={ref}
	data-slot="badge"
	class={cn(badgeVariants({ variant }), className)}
	{...restProps}
>
	{@render children?.()}
</span>
