<script lang="ts">
	import { cn, type WithElementRef } from "$lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> = $props();
</script>

<div
	bind:this={ref}
	data-slot="card-footer"
	class={cn("rounded-b-xl px-7 group-data-[size=sm]/card:px-5 [.border-t]:pt-7 group-data-[size=sm]/card:[.border-t]:pt-5 flex items-center", className)}
	{...restProps}
>
	{@render children?.()}
</div>
