<script lang="ts">
	interface Props {
		size?: 'xs' | 'sm' | 'md' | 'lg';
		onDark?: boolean;
		showWordmark?: boolean;
		class?: string;
	}

	let {
		size = 'sm',
		onDark = false,
		showWordmark,
		class: className = ''
	}: Props = $props();

	let resolvedWordmark = $derived(showWordmark ?? (size === 'xs' || size === 'sm'));

	let imgHeightClass = $derived(
		size === 'xs'
			? 'h-5'
			: size === 'sm'
				? 'h-8'
				: size === 'md'
					? 'h-14'
					: 'h-20 sm:h-24'
	);

	let wordmarkClass = $derived(
		size === 'xs'
			? 'text-xs font-extrabold tracking-tight'
			: size === 'sm'
				? 'text-base font-extrabold tracking-tight'
				: size === 'md'
					? 'text-xl font-extrabold tracking-tight'
					: 'text-2xl font-extrabold tracking-tight'
	);

	let badgePaddingClass = $derived(
		size === 'xs' ? 'rounded-lg p-0.5' : 'rounded-xl p-1.5'
	);
</script>

<span class={`inline-flex shrink-0 items-center gap-2 ${className}`}>
	{#if onDark}
		<span class={`inline-flex shrink-0 items-center justify-center bg-surface-card shadow-card ${badgePaddingClass}`}>
			<img
				src="/logo-mejaqr.png"
				alt="Logo MejaQR"
				width="640"
				height="493"
				class={`w-auto shrink-0 object-contain ${imgHeightClass}`}
			/>
		</span>
	{:else}
		<img
			src="/logo-mejaqr.png"
			alt="Logo MejaQR"
			width="640"
			height="493"
			class={`w-auto shrink-0 object-contain ${imgHeightClass}`}
		/>
	{/if}

	{#if resolvedWordmark}
		<span class={`${wordmarkClass} ${onDark ? 'text-ink-on-dark' : 'text-ink-primary'}`}>
			MejaQR
		</span>
	{/if}
</span>
