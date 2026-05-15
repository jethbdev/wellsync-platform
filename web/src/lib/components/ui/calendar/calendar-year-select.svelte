<script lang="ts">
	import { Calendar as CalendarPrimitive } from "bits-ui";
	import { cn, type WithoutChildrenOrChild } from "$lib/utils.js";
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';

	let {
		ref = $bindable(null),
		class: className,
		value,
		...restProps
	}: WithoutChildrenOrChild<CalendarPrimitive.YearSelectProps> = $props();
</script>

<span
	class={cn(
		"has-focus:border-ring has-focus:ring-ring/50 relative flex rounded-md border border-border/60 bg-transparent shadow-xs has-focus:ring-[3px] dark:border-white/[0.07] dark:bg-[#1a2231]",
		className
	)}
>
	<CalendarPrimitive.YearSelect
		bind:ref
		class="absolute inset-0 bg-transparent opacity-0 dark:bg-[#1a2231]"
		{...restProps}
	>
		{#snippet child({ props, yearItems, selectedYearItem })}
			<select {...props} {value}>
				{#each yearItems as yearItem (yearItem.value)}
					<option
						value={yearItem.value}
						selected={value !== undefined
							? yearItem.value === value
							: yearItem.value === selectedYearItem.value}
					>
						{yearItem.label}
					</option>
				{/each}
			</select>
			<span
				class="[&>svg]:text-muted-foreground dark:text-[#cfd6e4] dark:[&>svg]:text-[#8f9bb3] flex h-(--cell-size) items-center gap-2 rounded-md ps-2.5 pe-1.5 text-base font-medium select-none [&>svg]:size-4"
				aria-hidden="true"
			>
				{yearItems.find((item) => item.value === value)?.label || selectedYearItem.label}
				<ChevronDownIcon class={cn("size-5", className)} />
			</span>
		{/snippet}
	</CalendarPrimitive.YearSelect>
</span>
