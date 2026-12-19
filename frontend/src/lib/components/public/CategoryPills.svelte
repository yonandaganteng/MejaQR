<script lang="ts">
	import { Flame, LayoutGrid } from '@lucide/svelte';
	import type { Category } from '#lib/api/types';

	export type FilterKey = 'all' | 'best-seller' | string;

	interface Props {
		categories: Category[];
		activeFilter: FilterKey;
		onSelect: (key: FilterKey) => void;
	}

	let { categories, activeFilter, onSelect }: Props = $props();
</script>

<nav
	aria-label="Filter kategori menu"
	class="sticky top-0 z-20 border-b border-border-hairline/70 bg-surface-page/95 backdrop-blur-md"
>
	<div class="mx-auto flex max-w-6xl items-center gap-2 overflow-x-auto px-4 py-3 pr-8 no-scrollbar md:px-6 md:pr-6 lg:flex-wrap lg:overflow-x-visible lg:px-8">
		<button
			type="button"
			aria-pressed={activeFilter === 'all'}
			onclick={() => onSelect('all')}
			class={`motion-micro inline-flex min-h-10 shrink-0 items-center gap-1.5 rounded-full px-4 py-2 text-xs font-bold active:scale-[0.97] sm:text-sm ${
				activeFilter === 'all'
					? 'bg-action-primary text-ink-on-dark shadow-card'
					: 'bg-surface-featured text-ink-secondary hover:bg-surface-subtle-hover hover:text-ink-primary'
			}`}
		>
			<LayoutGrid class="h-3.5 w-3.5 sm:h-4 sm:w-4" />
			<span>Semua</span>
		</button>

		<button
			type="button"
			aria-pressed={activeFilter === 'best-seller'}
			onclick={() => onSelect('best-seller')}
			class={`motion-micro inline-flex min-h-10 shrink-0 items-center gap-1.5 rounded-full px-4 py-2 text-xs font-bold active:scale-[0.97] sm:text-sm ${
				activeFilter === 'best-seller'
					? 'bg-action-accent text-ink-on-dark shadow-card'
					: 'bg-surface-featured text-action-accent-ink hover:bg-surface-subtle-hover'
			}`}
		>
			<Flame class="h-3.5 w-3.5 sm:h-4 sm:w-4" />
			<span>Best Seller</span>
		</button>

		{#each categories as category (category.id)}
			<button
				type="button"
				aria-pressed={activeFilter === category.id}
				onclick={() => onSelect(category.id)}
				class={`motion-micro min-h-10 shrink-0 rounded-full px-4 py-2 text-xs font-bold active:scale-[0.97] sm:text-sm ${
					activeFilter === category.id
						? 'bg-action-primary text-ink-on-dark shadow-card'
						: 'bg-surface-featured text-ink-secondary hover:bg-surface-subtle-hover hover:text-ink-primary'
				}`}
			>
				{category.name}
			</button>
		{/each}
	</div>
</nav>
