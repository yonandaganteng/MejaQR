<script lang="ts">
	import { Ban, Flame } from '@lucide/svelte';
	import { resolveMediaUrl } from '#lib/api/client';
	import type { MenuItem } from '#lib/api/types';
	import { formatIDR } from '#lib/utils/currency';

	interface Props {
		item: MenuItem;
	}

	let { item }: Props = $props();
</script>

<article
	class={`flex h-full flex-col rounded-2xl p-2.5 motion-micro sm:p-3 ${
		item.is_sold_out
			? 'bg-surface-soldout/80'
			: item.is_best_seller
				? 'bg-surface-featured shadow-card'
				: 'bg-surface-featured/75 hover:bg-surface-featured hover:shadow-card'
	}`}
>
	<div class="relative aspect-square w-full overflow-hidden rounded-xl bg-surface-card">
		<img
			src={resolveMediaUrl(item.image_url, '/images/menu/iced-coffee.svg')}
			alt={item.name}
			width="320"
			height="320"
			loading="lazy"
			class={`h-full w-full object-cover ${item.is_sold_out ? 'opacity-45 grayscale' : ''}`}
		/>

		<!-- Cukup 1 badge kecil opsional: Best Seller atau Habis -->
		{#if item.is_sold_out}
			<span
				class="absolute top-2 left-2 inline-flex items-center gap-1 rounded-full bg-status-closed-soft px-2.5 py-0.5 text-[11px] font-bold text-status-closed-ink shadow-card"
			>
				<Ban class="h-3 w-3" />
				<span>Habis</span>
			</span>
		{:else if item.is_best_seller}
			<span
				class="absolute top-2 left-2 inline-flex items-center gap-1 rounded-full bg-surface-card/95 px-2.5 py-0.5 text-[11px] font-bold text-action-accent-ink shadow-card"
			>
				<Flame class="h-3 w-3 text-action-accent" />
				<span>Best Seller</span>
			</span>
		{/if}
	</div>

	<div class="flex flex-1 flex-col px-0.5 pt-3 pb-1 text-left">
		<h3
			class={`text-sm font-extrabold leading-snug tracking-tight sm:text-base ${
				item.is_sold_out ? 'text-ink-muted' : 'text-ink-primary'
			}`}
		>
			{item.name}
		</h3>

		{#if item.description}
			<p class="mt-1 line-clamp-2 max-w-[65ch] text-xs leading-relaxed text-ink-secondary">
				{item.description}
			</p>
		{/if}

		<p
			class={`mt-auto pt-2.5 text-sm font-extrabold tabular-nums sm:text-base ${
				item.is_sold_out ? 'text-ink-muted' : 'text-ink-primary'
			}`}
		>
			{formatIDR(item.price)}
		</p>
	</div>
</article>
