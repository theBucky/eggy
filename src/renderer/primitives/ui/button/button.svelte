<script lang="ts" module>
	import { type VariantProps, tv } from "tailwind-variants";
	import { cn, type WithElementRef } from "$primitives/utils.js";
	import type { HTMLAnchorAttributes, HTMLButtonAttributes } from "svelte/elements";

	export const buttonVariants = tv({
		base: "inline-flex shrink-0 items-center justify-center border border-transparent bg-origin-border text-base whitespace-nowrap transition-[color,background-color,scale] [transition-duration:100ms,100ms,50ms] outline-none select-none focus-visible:border-ring disabled:pointer-events-none disabled:bg-muted disabled:bg-none disabled:text-foreground-quaternary not-[[aria-haspopup]]:active:scale-98 motion-reduce:active:scale-100 [&_svg]:shrink-0",
		variants: {
			variant: {
				default: "bg-primary bg-linear-to-b from-sheen font-medium text-primary-foreground focus-visible:border-transparent focus-visible:outline-1 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid hover:bg-primary-hover hover:from-sheen-hover",
				secondary: "bg-secondary text-foreground hover:bg-secondary-hover",
				outline: "border-input text-foreground hover:bg-hover aria-expanded:bg-hover disabled:border-border disabled:bg-transparent",
				ghost: "text-foreground-secondary hover:bg-hover hover:text-foreground aria-expanded:text-foreground disabled:bg-transparent [&_svg]:text-foreground [&_svg]:opacity-66 hover:[&_svg]:opacity-100 disabled:[&_svg:not([data-slot=spinner])]:opacity-28",
				destructive: "bg-destructive-fill bg-linear-to-b from-sheen font-medium text-primary-foreground focus-visible:border-transparent focus-visible:outline-1 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid hover:bg-destructive-fill-hover hover:from-sheen-hover",
				"destructive-soft": "bg-destructive-soft text-destructive hover:bg-destructive/16",
			},
			size: {
				default: "h-7 gap-1 rounded-lg px-2 has-[>svg:last-child]:pr-1.5 [&_svg]:size-3.5",
				lg: "h-8 gap-1.5 rounded-control px-3 has-[>svg:last-child]:pr-2 [&_svg]:size-4",
				xl: "h-9 gap-1.5 rounded-xl px-3.5 [&_svg]:size-4",
				icon: "size-7 rounded-lg [&_svg]:size-4",
				"icon-sm": "size-6 rounded-md [&_svg]:size-3.5",
			},
		},
		compoundVariants: [
			{
				variant: "ghost",
				size: "icon-sm",
				class: "[&_svg]:opacity-52 hover:[&_svg]:opacity-66",
			},
		],
		defaultVariants: {
			variant: "default",
			size: "default",
		},
	});

	export type ButtonVariant = VariantProps<typeof buttonVariants>["variant"];
	export type ButtonSize = VariantProps<typeof buttonVariants>["size"];

	export type ButtonProps = WithElementRef<HTMLButtonAttributes> &
		WithElementRef<HTMLAnchorAttributes> & {
			variant?: ButtonVariant;
			size?: ButtonSize;
		};
</script>

<script lang="ts">
	let {
		class: className,
		variant = "default",
		size = "default",
		ref = $bindable(null),
		href = undefined,
		type = "button",
		disabled,
		children,
		...restProps
	}: ButtonProps = $props();
</script>

{#if href}
	<a
		bind:this={ref}
		data-slot="button"
		class={cn(buttonVariants({ variant, size }), className)}
		href={disabled ? undefined : href}
		aria-disabled={disabled}
		role={disabled ? "link" : undefined}
		tabindex={disabled ? -1 : undefined}
		{...restProps}
	>
		{@render children?.()}
	</a>
{:else}
	<button
		bind:this={ref}
		data-slot="button"
		class={cn(buttonVariants({ variant, size }), className)}
		{type}
		{disabled}
		{...restProps}
	>
		{@render children?.()}
	</button>
{/if}
