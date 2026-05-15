<script lang="ts">
	/**
	 * For use as the first argument to `toast.*()` when the message is a Svelte component.
	 * `message` is rendered with `{@html}` — only pass trusted markup.
	 */
	let {
		message,
		closeToast: _closeToast
	}: {
		message: string;
		closeToast?: () => void;
	} = $props();
</script>

<div class="text-sm font-normal text-gray-500 dark:text-gray-400 [&_br]:block">
	{@html message}
</div>
