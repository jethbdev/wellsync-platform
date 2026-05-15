<script lang="ts">
	import BotIcon from '@lucide/svelte/icons/bot';
	import { toggleMode } from 'mode-watcher';
	import DotIcon from "@lucide/svelte/icons/dot";
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	let modePulse = $state(true);

	const flipMode = () => {
		modePulse = !modePulse;
		toggleMode();
		if (modePulse) {
			goto(resolve('/pulse'));
		} else {
			goto(resolve('/forge'));
		}
	};
</script>

<div class="flex flex-row items-center justify-between gap-1 px-5 py-0.5">
	<div class="flex items-center gap-1">
		<!-- <BotIcon class="h-5 w-5 text-foreground" /> -->
		<svg width="22" height="22" viewBox="0 0 13 13" fill="none">
			<circle cx="3.5" cy="3.5" r="2.2" fill="#5b9cf6" fill-opacity="0.9" />
			<circle cx="9.5" cy="3.5" r="1.4" fill="#2dd4a8" fill-opacity="0.8" />
			<circle cx="6.5" cy="9.5" r="1.8" fill="#7c6af7" fill-opacity="0.7" />
		</svg>
		<span class="text-xl font-semibold">Speck</span>
	</div>
	<DotIcon class="text-muted-foreground/80 size-5 shrink-0" aria-hidden="true" />
	<div
		class="relative flex h-9 w-[7.5rem] items-center cursor-pointer select-none overflow-hidden rounded-md border border-border bg-muted p-0.5 outline-none ring-0 focus:outline-none focus:ring-0 focus-visible:outline-none focus-visible:ring-0"
		role="button"
		tabindex="0"
		aria-label="Toggle Speck mode between Pulse and Forge"
		onclick={flipMode}
		onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && flipMode()}
	>
		<div
			class={`absolute inset-y-0 grid place-items-center text-[13px] font-bold uppercase tracking-[0.03em] ${
				modePulse ? 'left-0.5 right-10 text-primary' : 'left-10 right-0.5 text-primary'
			}`}
		>
			{modePulse ? 'Pulse' : 'Forge'}
		</div>
		<div
			class={`absolute z-[2] flex h-7.5 w-10 items-center justify-center rounded-[6px] bg-background transition-all duration-300 ease-out ${
				modePulse ? 'right-0.5' : 'left-0.5'
			}`}
			style="top: 50%; transform: translateY(-50%);"
		>
			<BotIcon class="h-3.5 w-3.5 text-foreground" />
		</div>
	</div>
</div>
