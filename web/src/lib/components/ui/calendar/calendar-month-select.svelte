<script lang="ts">
	import { Calendar as CalendarPrimitive } from "bits-ui";
	import { cn, type WithoutChildrenOrChild } from "$lib/utils.js";
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';

	let {
		ref = $bindable(null),
		class: className,
		value,
		onchange,
		...restProps
	}: WithoutChildrenOrChild<CalendarPrimitive.MonthSelectProps> = $props();
</script>

<span
	class={cn(
		"has-focus:border-ring has-focus:ring-ring/50 relative flex rounded-md border border-border/60 bg-transparent shadow-xs has-focus:ring-[3px] dark:border-white/[0.07] dark:bg-[#1a2231]",
		className
	)}
>
	<CalendarPrimitive.MonthSelect
		bind:ref
		class="absolute inset-0 bg-transparent opacity-0 dark:bg-[#1a2231]"
		{...restProps}
	>
		{#snippet child({ props, monthItems, selectedMonthItem })}
			<select {...props} {value} {onchange}>
				{#each monthItems as monthItem (monthItem.value)}
					<option
						value={monthItem.value}
						selected={value !== undefined
							? monthItem.value === value
							: monthItem.value === selectedMonthItem.value}
					>
						{monthItem.label}
					</option>
				{/each}
			</select>
			<span
				class="[&>svg]:text-muted-foreground dark:text-[#cfd6e4] dark:[&>svg]:text-[#8f9bb3] flex h-(--cell-size) items-center gap-2 rounded-md ps-2.5 pe-1.5 text-base font-medium select-none [&>svg]:size-4"
				aria-hidden="true"
			>
				{monthItems.find((item) => item.value === value)?.label || selectedMonthItem.label}
				<ChevronDownIcon class={cn("size-5", className)} />
			</span>
		{/snippet}
	</CalendarPrimitive.MonthSelect>
</span>
