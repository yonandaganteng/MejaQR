<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { RefreshCw, Search, SlidersHorizontal, X } from '@lucide/svelte';
	import { trackAnalyticsEvent } from '#lib/api/client';
	import CafeHeader from '#lib/components/public/CafeHeader.svelte';
	import CategoryPills, { type FilterKey } from '#lib/components/public/CategoryPills.svelte';
	import MenuItemCard from '#lib/components/public/MenuItemCard.svelte';
	import QuickReviewCard from '#lib/components/public/QuickReviewCard.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let activeFilter = $state<FilterKey>('all');
	let searchQuery = $state('');
	let trackedSlug = $state('');

	let cafe = $derived(data.status === 'ok' ? data.payload.cafe : null);
	let categories = $derived(data.status === 'ok' ? data.payload.categories : []);
	let menuItems = $derived(data.status === 'ok' ? data.payload.menu_items : []);

	$effect(() => {
		if (cafe && trackedSlug !== cafe.slug) {
			trackedSlug = cafe.slug;
			trackAnalyticsEvent(cafe.slug, { event_type: 'page_view' });
		}
	});

	let activeCategories = $derived(
		categories
			.filter((c) => c.is_active !== false)
			.toSorted((a, b) => a.sort_order - b.sort_order)
	);

	let filteredItems = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return menuItems
			.filter((item) => item.is_available !== false)
			.filter((item) => {
				if (activeFilter === 'best-seller') return item.is_best_seller;
				if (activeFilter !== 'all') return item.category_id === activeFilter;
				return true;
			})
			.filter((item) => {
				if (!q) return true;
				return (
					item.name.toLowerCase().includes(q) ||
					item.description.toLowerCase().includes(q)
				);
			})
			.toSorted((a, b) => {
				if (a.is_sold_out !== b.is_sold_out) return a.is_sold_out ? 1 : -1;
				return a.sort_order - b.sort_order;
			});
	});

	let sectionHeading = $derived(
		activeFilter === 'all'
			? 'Daftar Menu'
			: activeFilter === 'best-seller'
				? 'Menu Best Seller'
				: (activeCategories.find((c) => c.id === activeFilter)?.name ?? 'Menu')
	);
</script>

<svelte:head>
	<title>{cafe ? `${cafe.name} · Menu Digital` : 'Menu Digital · MejaQR'}</title>
	<meta
		name="description"
		content={cafe ? `Katalog menu digital ${cafe.name} via MejaQR.` : 'MejaQR Digital Menu'}
	/>
</svelte:head>

{#if data.status === 'not_found'}
	<main class="flex min-h-screen flex-col items-center justify-center px-6 text-center">
		<div class="w-full max-w-sm rounded-3xl border border-border-hairline bg-surface-card p-6 shadow-card">
			<h1 class="display-title text-ink-primary">Kafe tidak ditemukan</h1>
			<p class="mt-3 text-sm leading-relaxed text-ink-secondary">
				Halaman katalog <code class="font-mono-token font-bold text-ink-primary">/{data.slug}</code> belum tersedia atau sedang tidak aktif.
			</p>
			<div class="mt-6 flex flex-col gap-2.5">
				<a
					href="/"
					class="motion-micro flex min-h-11 items-center justify-center rounded-full bg-action-primary px-4 py-3 text-sm font-bold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98]"
				>
					Kembali ke Beranda
				</a>
				<a
					href="/login"
					class="motion-micro flex min-h-11 items-center justify-center rounded-full border border-border-hairline bg-surface-card px-4 py-3 text-sm font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98]"
				>
					Masuk Dashboard Owner
				</a>
			</div>
		</div>
	</main>
{:else if data.status === 'error' || !cafe}
	<main class="flex min-h-screen flex-col items-center justify-center px-6 text-center">
		<div class="w-full max-w-sm rounded-3xl border border-border-hairline bg-surface-card p-6 shadow-card">
			<h1 class="text-xl font-extrabold text-ink-primary">Gagal Memuat Katalog</h1>
			<p class="mt-2 text-sm leading-relaxed text-ink-secondary">
				{data.errorMessage}
			</p>
			<div class="mt-5 flex flex-col gap-2.5">
				<button
					type="button"
					onclick={() => invalidateAll()}
					class="motion-micro inline-flex min-h-11 items-center justify-center gap-2 rounded-full bg-action-primary px-4 py-3 text-sm font-bold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98]"
				>
					<RefreshCw class="h-4 w-4" />
					<span>Coba Muat Ulang</span>
				</button>
			</div>
		</div>
	</main>
{:else}
	<div class="min-h-screen pb-12">
		<a
			href="#menu-catalog"
			class="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:rounded-xl focus:bg-action-primary focus:px-4 focus:py-2 focus:text-sm focus:font-bold focus:text-ink-on-dark"
		>
			Lewati ke daftar menu
		</a>

		<CafeHeader
			{cafe}
			onGmapsClick={() => trackAnalyticsEvent(cafe.slug, { event_type: 'gmaps_click' })}
		/>

		<CategoryPills
			categories={activeCategories}
			{activeFilter}
			onSelect={(key) => (activeFilter = key)}
		/>

		<main id="menu-catalog" class="mx-auto max-w-lg space-y-6 px-4 pt-5">
			<!-- Pencarian Cepat -->
			<div class="relative">
				<Search
					class="pointer-events-none absolute top-1/2 left-4 h-4 w-4 -translate-y-1/2 text-ink-muted"
				/>
				<input
					type="search"
					aria-label="Cari menu"
					bind:value={searchQuery}
					placeholder="Cari kopi, matcha, croissant..."
					class="motion-micro h-11 w-full rounded-full border border-border-hairline bg-surface-card pr-11 pl-11 text-sm font-medium text-ink-primary shadow-card placeholder:text-ink-muted focus:border-action-primary"
				/>
				{#if searchQuery}
					<button
						type="button"
						aria-label="Hapus pencarian"
						onclick={() => (searchQuery = '')}
						class="motion-micro absolute top-1/2 right-1 flex h-9 w-9 -translate-y-1/2 items-center justify-center rounded-full text-ink-muted hover:bg-surface-subtle"
					>
						<X class="h-4 w-4" />
					</button>
				{/if}
			</div>

			<!-- Daftar Menu (Read-Only Katalog) -->
			<section aria-label="Daftar Menu" class="space-y-3.5">
				<div class="flex items-baseline justify-between gap-2">
					<h2 class="text-sm font-extrabold uppercase tracking-wider text-ink-secondary">
						{sectionHeading}
					</h2>
					<span class="text-xs font-bold text-ink-muted tabular-nums">
						{filteredItems.length} item
					</span>
				</div>

				{#if filteredItems.length === 0}
					<div
						class="flex min-h-56 flex-col items-center justify-center rounded-2xl border border-dashed border-border-strong bg-surface-card p-8 text-center shadow-card"
					>
						<p class="text-base font-extrabold text-ink-primary">Menu tidak ditemukan</p>
						<p class="mt-1 max-w-xs text-xs leading-relaxed text-ink-secondary">
							Tidak ada menu yang cocok dengan kata kunci atau filter kategori saat ini.
						</p>
						<button
							type="button"
							onclick={() => {
								searchQuery = '';
								activeFilter = 'all';
							}}
							class="motion-micro mt-4 min-h-11 rounded-full border border-border-hairline bg-surface-card px-5 py-2 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97]"
						>
							Tampilkan Semua Menu
						</button>
					</div>
				{:else}
					<div class="space-y-3">
						{#each filteredItems as item (item.id)}
							<MenuItemCard {item} />
						{/each}
					</div>
				{/if}
			</section>

			<!-- Quick Review -->
			<QuickReviewCard {cafe} />

			<!-- Intentional Footer -->
			<footer class="border-t border-border-hairline pt-5 pb-4 text-center">
				<p class="text-xs font-semibold text-ink-muted">
					Powered by <span class="font-extrabold text-ink-primary">MejaQR</span>
				</p>
				<div class="mt-3">
					<a
						href="/dashboard"
						class="motion-micro inline-flex min-h-10 items-center gap-1.5 rounded-full border border-border-hairline bg-surface-card px-4 py-1.5 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97]"
					>
						<SlidersHorizontal class="h-3.5 w-3.5" />
						<span>Dashboard Owner</span>
					</a>
				</div>
			</footer>
		</main>
	</div>
{/if}
