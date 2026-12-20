<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { RefreshCw, Search, SlidersHorizontal, X } from '@lucide/svelte';
	import { trackAnalyticsEvent } from '#lib/api/client';
	import CafeHeader from '#lib/components/public/CafeHeader.svelte';
	import CategoryPills, { type FilterKey } from '#lib/components/public/CategoryPills.svelte';
	import HeroPromoCard from '#lib/components/public/HeroPromoCard.svelte';
	import MenuItemCard from '#lib/components/public/MenuItemCard.svelte';
	import QuickReviewCard from '#lib/components/public/QuickReviewCard.svelte';
	import MejaQrLogo from '#lib/components/ui/MejaQrLogo.svelte';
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
		[...categories]
			.filter((c) => c.is_active !== false)
			.sort((a, b) => a.sort_order - b.sort_order)
	);

	let filteredItems = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return [...menuItems]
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
			.sort((a, b) => {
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
			<h1 class="display-title text-ink-primary">Kafe nggak ketemu</h1>
			<p class="mt-3 text-sm leading-relaxed text-ink-secondary">
				Link <code class="font-mono-token font-bold text-ink-primary">/{data.slug}</code> belum terdaftar atau lagi nonaktif.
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
	<div class="min-h-screen overflow-x-clip pb-16">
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

		<HeroPromoCard {cafe} />

		<CategoryPills
			categories={activeCategories}
			{activeFilter}
			onSelect={(key) => (activeFilter = key)}
		/>

		<main
			id="menu-catalog"
			class="mx-auto max-w-6xl space-y-10 px-4 pt-7 md:px-6 lg:space-y-14 lg:px-8 lg:pt-10"
		>
			<!-- Daftar Menu (Editorial Photo-First Grid) -->
			<section aria-label="Daftar Menu" class="space-y-6">
				<div class="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
					<div>
						<h2 class="text-2xl font-extrabold leading-tight tracking-tight text-ink-primary sm:text-3xl">
							{#if activeFilter === 'all'}
								<span>Menu</span>{' '}
								<span class="font-serif font-normal italic text-ink-secondary">
									pilihan kami
								</span>
							{:else if activeFilter === 'best-seller'}
								<span>Best Seller</span>{' '}
								<span class="font-serif font-normal italic text-ink-secondary">
									favorit tamu
								</span>
							{:else}
								<span>{sectionHeading}</span>{' '}
								<span class="font-serif font-normal italic text-ink-secondary">
									pilihan kami
								</span>
							{/if}
						</h2>
						<p class="mt-1 text-xs font-semibold text-ink-muted tabular-nums">
							{filteredItems.length} item
						</p>
					</div>

					<!-- Pencarian Cepat -->
					<div class="relative w-full md:max-w-xs">
						<Search
							class="pointer-events-none absolute top-1/2 left-4 h-4 w-4 -translate-y-1/2 text-ink-muted"
						/>
						<input
							type="search"
							aria-label="Cari menu"
							bind:value={searchQuery}
							placeholder="Cari menu..."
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
				</div>

				{#if filteredItems.length === 0}
					<div
						class="flex min-h-56 flex-col items-center justify-center rounded-3xl bg-surface-featured/70 p-8 text-center"
					>
						<p class="text-base font-extrabold text-ink-primary">
							{searchQuery.trim()
								? 'Menu nggak ketemu. Coba kata lain ya.'
								: 'Belum ada menu di kategori ini.'}
						</p>
						<button
							type="button"
							onclick={() => {
								searchQuery = '';
								activeFilter = 'all';
							}}
							class="motion-micro mt-4 min-h-11 rounded-full bg-surface-card px-5 py-2 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97]"
						>
							Lihat Semua Menu
						</button>
					</div>
				{:else}
					<div class="grid grid-cols-2 gap-3 sm:gap-4 md:grid-cols-3 lg:grid-cols-4 lg:gap-5">
						{#each filteredItems as item (item.id)}
							<MenuItemCard {item} />
						{/each}
					</div>
				{/if}
			</section>

			<!-- Quick Review -->
			<div class="mx-auto max-w-2xl">
				<QuickReviewCard {cafe} />
			</div>

			<!-- Intentional Footer -->
			<footer class="border-t border-border-hairline pt-6 pb-4 text-center">
				<p class="inline-flex items-center justify-center gap-1.5 text-xs font-semibold text-ink-muted">
					<span>Powered by</span>
					<MejaQrLogo size="xs" />
				</p>
				<div class="mt-3">
					<a
						href="/dashboard"
						class="motion-micro inline-flex min-h-10 items-center gap-1.5 rounded-full bg-surface-card px-4 py-1.5 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97]"
					>
						<SlidersHorizontal class="h-3.5 w-3.5" />
						<span>Dashboard Owner</span>
					</a>
				</div>
			</footer>
		</main>
	</div>
{/if}
