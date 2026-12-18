<script lang="ts">
	import { Ban, Check } from '@lucide/svelte';

	interface Props {
		soldOut: boolean;
		itemName: string;
		onToggle: () => void;
	}

	let { soldOut, itemName, onToggle }: Props = $props();
</script>

<button
	type="button"
	role="switch"
	aria-checked={soldOut}
	aria-label={`Status ${itemName}: ${soldOut ? 'Sold Out, ketuk untuk aktifkan' : 'Tersedia, ketuk untuk tandai habis'}`}
	onclick={onToggle}
	class={`motion-base relative inline-flex h-12 w-28 shrink-0 cursor-pointer items-center rounded-full border-2 p-1 active:scale-[0.96] ${
		soldOut
			? 'border-status-closed-bg bg-status-closed-bg'
			: 'border-status-open-bg bg-status-open-bg'
	}`}
>
	<span
		class={`motion-base pointer-events-none inline-flex h-9 w-9 items-center justify-center rounded-full bg-surface-card shadow-card ${
			soldOut ? 'translate-x-16 text-status-closed-bg' : 'translate-x-0 text-status-open-bg'
		}`}
	>
		{#if soldOut}
			<Ban class="h-4 w-4" />
		{:else}
			<Check class="h-4 w-4" />
		{/if}
	</span>
	<span
		class={`pointer-events-none absolute text-xs font-extrabold uppercase tracking-wide text-ink-on-dark ${
			soldOut ? 'left-3.5' : 'right-3.5'
		}`}
	>
		{soldOut ? 'Habis' : 'Ada'}
	</span>
</button>
