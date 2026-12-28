<script lang="ts" module>
	import { type VariantProps, tv } from "tailwind-variants";

	export const sidebarMenuBadgeVariants = tv({
		base: "shrink-0 text-sm tabular-nums",
		variants: {
			variant: {
				default: "text-muted-foreground",
				info: "text-info",
				success: "text-success",
				destructive: "text-destructive",
			},
		},
		defaultVariants: {
			variant: "default",
		},
	});

	export type SidebarMenuBadgeVariant = VariantProps<typeof sidebarMenuBadgeVariants>["variant"];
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
	}: WithElementRef<HTMLAttributes<HTMLSpanElement>> & {
		variant?: SidebarMenuBadgeVariant;
	} = $props();
</script>

<span
	bind:this={ref}
	data-slot="sidebar-menu-badge"
	class={cn(sidebarMenuBadgeVariants({ variant }), className)}
	{...restProps}
>
	{@render children?.()}
</span>
