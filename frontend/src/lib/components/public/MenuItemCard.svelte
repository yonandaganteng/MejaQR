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
	class={`flex h-full gap-4 rounded-2xl p-4 motion-micro lg:gap-5 lg:p-5 ${
		item.is_sold_out
			? 'bg-surface-soldout'
			: item.is_best_seller
				? 'bg-surface-featured shadow-card'
				: 'bg-surface-card shadow-card'
	}`}
>
	<div
		class="h-24 w-24 shrink-0 overflow-hidden rounded-2xl bg-surface-subtle lg:h-28 lg:w-28"
	>
		<img
			src={resolveMediaUrl(item.image_url, '/images/menu/iced-coffee.svg')}
			alt={item.name}
			width="96"
			height="96"
			loading="lazy"
			class={`h-full w-full object-cover ${item.is_sold_out ? 'opacity-45 grayscale' : ''}`}
		/>
	</div>

	<div class="flex min-w-0 flex-1 flex-col justify-between gap-2.5">
		<div>
			<div class="flex flex-wrap items-start justify-between gap-2">
				<h3
					class={`text-base font-bold leading-snug ${
						item.is_sold_out ? 'text-ink-muted' : 'text-ink-primary'
					}`}
				>
					{item.name}
				</h3>

				<!-- Cukup 1 penanda penting per kartu: Best Seller atau Habis -->
				{#if item.is_sold_out}
					<span
						class="inline-flex shrink-0 items-center gap-1 rounded-full border border-status-closed-border bg-status-closed-soft px-2.5 py-0.5 text-[11px] font-bold text-status-closed-ink"
					>
						<Ban class="h-3 w-3" />
						<span>Habis</span>
					</span>
				{:else if item.is_best_seller}
					<span
						class="inline-flex shrink-0 items-center gap-1 rounded-full border border-border-featured bg-action-accent-soft px-2.5 py-0.5 text-[11px] font-bold text-action-accent-ink"
					>
						<Flame class="h-3 w-3 text-action-accent" />
						<span>Best Seller</span>
					</span>
				{/if}
			</div>

			{#if item.description}
				<p class="mt-1.5 line-clamp-2 max-w-[65ch] text-xs leading-relaxed text-ink-secondary">
					{item.description}
				</p>
			{/if}
		</div>

		<span
			class={`text-base font-extrabold tabular-nums ${
				item.is_sold_out ? 'text-ink-muted' : 'text-ink-primary'
			}`}
		>
			{formatIDR(item.price)}
		</span>
	</div>
</article>
