<script lang="ts">
	import { Tabs as TabsPrimitive } from "bits-ui";
	import { cn } from "$lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: TabsPrimitive.TriggerProps = $props();
</script>

<TabsPrimitive.Trigger
	bind:ref
	data-slot="tabs-trigger"
	class={cn(
		"relative flex whitespace-nowrap border border-transparent text-base font-medium transition-colors",
		"focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-1 focus-visible:outline-ring",
		"disabled:pointer-events-none disabled:opacity-50",
		"[&_svg:not([class*='size-'])]:size-4 [&_svg]:pointer-events-none [&_svg]:shrink-0",
		"has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5",

		/* Segmented / pill toolbar (default list variant) */
		"group-data-[variant=default]/tabs-list:inline-flex group-data-[variant=default]/tabs-list:h-full group-data-[variant=default]/tabs-list:min-h-0 group-data-[variant=default]/tabs-list:shrink-0 group-data-[variant=default]/tabs-list:items-center group-data-[variant=default]/tabs-list:justify-center group-data-[orientation=vertical]/tabs:group-data-[variant=default]/tabs-list:h-auto group-data-[orientation=vertical]/tabs:group-data-[variant=default]/tabs-list:min-h-10",
		"group-data-[variant=default]/tabs-list:gap-2.5 group-data-[variant=default]/tabs-list:rounded-md group-data-[variant=default]/tabs-list:border-0 group-data-[variant=default]/tabs-list:px-3 group-data-[variant=default]/tabs-list:text-base",
		"group-data-[variant=default]/tabs-list:focus-visible:border-transparent group-data-[variant=default]/tabs-list:focus-visible:ring-2 group-data-[variant=default]/tabs-list:focus-visible:ring-ring/60 group-data-[variant=default]/tabs-list:focus-visible:ring-offset-0",
		"group-data-[variant=default]/tabs-list:text-muted-foreground",
		"group-data-[variant=default]/tabs-list:hover:text-foreground",
		"group-data-[variant=default]/tabs-list:data-active:bg-card group-data-[variant=default]/tabs-list:data-active:font-semibold group-data-[variant=default]/tabs-list:data-active:text-card-foreground group-data-[variant=default]/tabs-list:data-active:shadow-none",
		"group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:inline-flex group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:h-5 group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:min-w-5",
		"group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:items-center group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:justify-center group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:rounded-full",
		"group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:px-1.5 group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:text-[0.6875rem] group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:font-semibold group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:tabular-nums",
		"group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:bg-background/90 group-data-[variant=default]/tabs-list:[&_[data-tabs-badge]]:text-muted-foreground",
		"group-data-[variant=default]/tabs-list:data-active:[&_[data-tabs-badge]]:bg-primary/15 group-data-[variant=default]/tabs-list:data-active:[&_[data-tabs-badge]]:text-primary",
		"group-data-[variant=default]/tabs-list:after:hidden",

		/* Underline (line list variant) */
		"group-data-[variant=line]/tabs-list:flex-1 group-data-[variant=line]/tabs-list:h-10 group-data-[variant=line]/tabs-list:gap-2.5 group-data-[variant=line]/tabs-list:rounded-md group-data-[variant=line]/tabs-list:px-3 group-data-[orientation=vertical]/tabs:group-data-[variant=line]/tabs-list:h-auto group-data-[orientation=vertical]/tabs:group-data-[variant=line]/tabs-list:min-h-10",
		"group-data-[variant=line]/tabs-list:bg-transparent group-data-[variant=line]/tabs-list:data-active:bg-transparent",
		"group-data-[variant=line]/tabs-list:text-foreground/60 group-data-[variant=line]/tabs-list:hover:text-foreground",
		"group-data-[variant=line]/tabs-list:data-active:bg-background group-data-[variant=line]/tabs-list:data-active:text-foreground group-data-[variant=line]/tabs-list:data-active:shadow-none",
		"after:bg-foreground after:absolute after:opacity-0 after:transition-opacity group-data-[orientation=horizontal]/tabs:after:inset-x-0 group-data-[orientation=horizontal]/tabs:after:bottom-[-5px] group-data-[orientation=horizontal]/tabs:after:h-0.5 group-data-[orientation=vertical]/tabs:after:inset-y-0 group-data-[orientation=vertical]/tabs:after:-right-1 group-data-[orientation=vertical]/tabs:after:w-0.5 group-data-[variant=line]/tabs-list:data-active:after:opacity-100",

		"group-data-[orientation=vertical]/tabs:w-full group-data-[orientation=vertical]/tabs:justify-start",
		className
	)}
	{...restProps}
/>
