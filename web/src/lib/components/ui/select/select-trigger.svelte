<script lang="ts">
	import { Select as SelectPrimitive } from "bits-ui";
	import { cn, type WithoutChild } from "$lib/utils.js";
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';

	let {
		ref = $bindable(null),
		class: className,
		children,
		size = "default",
		...restProps
	}: WithoutChild<SelectPrimitive.TriggerProps> & {
		size?: "sm" | "default";
	} = $props();
</script>

<SelectPrimitive.Trigger
	bind:ref
	data-slot="select-trigger"
	data-size={size}
	class={cn(
		"h-11 w-full appearance-none rounded-lg border border-input bg-background px-4 py-2.5 pr-11 text-sm text-foreground shadow-xs transition-[color,box-shadow] data-placeholder:text-muted-foreground focus-visible:border-brand-300 focus-visible:ring-brand-500/10 focus-visible:ring-3 aria-invalid:ring-destructive/20 aria-invalid:border-destructive data-[size=sm]:h-9 *:data-[slot=select-value]:flex *:data-[slot=select-value]:gap-2.5 [&_svg:not([class*='size-'])]:size-5 flex items-center justify-between whitespace-nowrap outline-none disabled:cursor-not-allowed disabled:opacity-50 *:data-[slot=select-value]:line-clamp-1 *:data-[slot=select-value]:flex *:data-[slot=select-value]:items-center [&_svg]:pointer-events-none [&_svg]:shrink-0",
		className
	)}
	{...restProps}
>
	{@render children?.()}
	<ChevronDownIcon class="text-muted-foreground size-5 pointer-events-none" />
</SelectPrimitive.Trigger>
