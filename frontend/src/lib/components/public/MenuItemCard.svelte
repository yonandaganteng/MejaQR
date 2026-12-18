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
	class={`flex gap-3.5 rounded-2xl border p-3.5 motion-micro ${
		item.is_sold_out
			? 'border-border-hairline bg-surface-soldout'
			: item.is_best_seller
				? 'border-border-featured bg-surface-featured shadow-card'
				: 'border-border-hairline bg-surface-card shadow-card'
	}`}
>
	<div
		class="relative h-24 w-24 shrink-0 overflow-hidden rounded-2xl border border-border-hairline bg-surface-subtle"
	>
		<img
			src={resolveMediaUrl(item.image_url, '/images/menu/iced-coffee.svg')}
			alt={item.name}
			width="96"
			height="96"
			loading="lazy"
			class={`h-full w-full object-cover ${item.is_sold_out ? 'opacity-40 grayscale' : ''}`}
		/>

		{#if item.is_sold_out}
			<div class="absolute inset-0 flex items-center justify-center bg-surface-scrim p-1">
				<span
					class="inline-flex items-center gap-1 rounded-full bg-status-closed-bg px-2.5 py-0.5 text-[11px] font-extrabold uppercase tracking-wider text-ink-on-dark"
				>
					<Ban class="h-3 w-3" />
					<span>Habis</span>
				</span>
			</div>
		{/if}
	</div>

	<div class="flex min-w-0 flex-1 flex-col justify-between gap-2">
		<div>
			<div class="flex flex-wrap items-start justify-between gap-2">
				<h3
					class={`text-base font-bold leading-snug ${
						item.is_sold_out ? 'text-ink-muted' : 'text-ink-primary'
					}`}
				>
					{item.name}
				</h3>

				{#if item.is_best_seller && !item.is_sold_out}
					<span
						class="inline-flex shrink-0 items-center gap-1 rounded-full border border-border-featured bg-action-accent-soft px-2.5 py-0.5 text-[11px] font-bold text-action-accent-ink"
					>
						<Flame class="h-3 w-3 text-action-accent" />
						<span>Best Seller</span>
					</span>
				{/if}
			</div>

			{#if item.description}
				<p class="mt-1 line-clamp-2 max-w-[65ch] text-xs leading-relaxed text-ink-secondary">
					{item.description}
				</p>
			{/if}
		</div>

		<div class="flex items-center justify-between gap-2 pt-1">
			<span
				class={`text-base font-extrabold tabular-nums ${
					item.is_sold_out ? 'text-ink-muted' : 'text-ink-primary'
				}`}
			>
				{formatIDR(item.price)}
			</span>

			{#if item.is_sold_out}
				<span
					class="inline-flex items-center gap-1 rounded-full border border-status-closed-border bg-status-closed-soft px-3 py-1 text-xs font-bold text-status-closed-ink"
				>
					<Ban class="h-3.5 w-3.5" />
					<span>Sold Out</span>
				</span>
			{/if}
		</div>
	</div>
</article>
