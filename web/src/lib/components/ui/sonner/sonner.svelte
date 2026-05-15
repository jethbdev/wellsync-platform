<script lang="ts">
	import { Toaster as Sonner, type ToasterProps as SonnerProps } from 'svelte-sonner';
	import { mode } from 'mode-watcher';
	import { cn } from '$lib/utils.js';
	import Loader2Icon from '@lucide/svelte/icons/loader-2';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import OctagonXIcon from '@lucide/svelte/icons/octagon-x';
	import InfoIcon from '@lucide/svelte/icons/info';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';

	let {
		class: className,
		toastOptions: userToastOptions,
		expand = true,
		visibleToasts = 3,
		...restProps
	}: SonnerProps = $props();

	const toastOptions = $derived.by(() => {
		const u = userToastOptions ?? {};
		const uc = u.classes ?? {};
		return {
			...u,
			unstyled: true,
			classes: {
				...uc,
				toast: cn(
					'toast-tailadmin grid w-[var(--width)] grid-cols-[auto_1fr] gap-x-3 gap-y-0 rounded-xl border p-4 shadow-none',
					uc.toast
				),
				icon: cn('-mt-0.5 col-start-1 [&_svg]:block', uc.icon),
				content: cn('col-start-2 min-w-0', uc.content),
				title: cn(
					'mb-1 text-sm font-semibold text-white/90',
					uc.title
				),
				description: cn('text-sm text-gray-400', uc.description),
				actionButton: cn(
					'col-start-2 mt-3 h-auto rounded-none border-0 bg-transparent p-0 text-left text-sm font-medium text-gray-400 underline shadow-none ring-0 outline-none hover:bg-transparent hover:text-gray-400 focus-visible:ring-2 focus-visible:ring-ring',
					uc.actionButton
				),
				cancelButton: cn(
					'col-start-2 mt-2 h-auto rounded-md border border-gray-600 bg-transparent px-2 py-1 text-sm text-gray-300 shadow-none hover:bg-gray-800',
					uc.cancelButton
				),
				closeButton: cn(
					'absolute end-2 top-2 z-10 flex size-7 items-center justify-center rounded-full border border-gray-600 bg-gray-800 text-gray-400 shadow-none hover:bg-gray-700',
					uc.closeButton
				),
				loader: cn('text-gray-400', uc.loader),
				error: cn(
					'border-error-500/30 bg-error-500/15',
					uc.error
				),
				success: cn(
					'border-success-500/30 bg-success-500/15',
					uc.success
				),
				warning: cn(
					'border-warning-500/30 bg-warning-500/15',
					uc.warning
				),
				info: cn(
					'border-blue-light-500/30 bg-blue-light-500/15',
					uc.info
				),
				default: cn(
					'border-gray-700 bg-gray-dark/50',
					uc.default
				),
				loading: cn(
					'border-gray-600 bg-gray-800/90',
					uc.loading
				)
			}
		};
	});
</script>

<Sonner
	theme={mode.current}
	richColors={false}
	expand={expand}
	visibleToasts={visibleToasts}
	class={cn('toaster group', className)}
	toastOptions={toastOptions}
	style="--width: 356px; --border-radius: 0.75rem;"
	{...restProps}
>
	{#snippet loadingIcon()}
		<Loader2Icon class="size-6 animate-spin" stroke-width="2" />
	{/snippet}
	{#snippet successIcon()}
		<CircleCheckIcon class="size-6" stroke-width="2" />
	{/snippet}
	{#snippet errorIcon()}
		<OctagonXIcon class="size-6" stroke-width="2" />
	{/snippet}
	{#snippet infoIcon()}
		<InfoIcon class="size-6" stroke-width="2" />
	{/snippet}
	{#snippet warningIcon()}
		<TriangleAlertIcon class="size-6" stroke-width="2" />
	{/snippet}
</Sonner>

<style>
	:global([data-sonner-toast].toast-tailadmin [data-icon]) {
		grid-row: 1 / -1;
		align-self: start;
	}

	:global([data-sonner-toast][data-type='error'] [data-icon]) {
		color: var(--color-error-500);
	}

	:global([data-sonner-toast][data-type='success'] [data-icon]) {
		color: var(--color-success-500);
	}

	:global([data-sonner-toast][data-type='warning'] [data-icon]) {
		color: var(--color-warning-500);
	}

	:global([data-sonner-toast][data-type='info'] [data-icon]) {
		color: var(--color-blue-light-500);
	}

	:global([data-sonner-toast][data-type='loading'] [data-icon]) {
		color: var(--color-gray-500);
	}

	/* Full custom body via toast.custom(Component, …) — no [data-icon] row */
	:global([data-sonner-toast].toast-tailadmin:not(:has([data-icon])) > *:not([data-close-button])) {
		grid-column: 1 / -1;
	}
</style>
