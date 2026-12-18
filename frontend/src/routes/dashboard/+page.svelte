<script lang="ts">
	import { goto } from '$app/navigation';
	import {
		AlertCircle,
		Ban,
		CheckCircle2,
		ExternalLink,
		Flame,
		ImagePlus,
		LogOut,
		MessageSquareWarning,
		Plus,
		QrCode,
		RefreshCw,
		Settings,
		Star,
		Store,
		Trash2,
		UtensilsCrossed,
		XCircle
	} from '@lucide/svelte';
	import {
		ApiError,
		clearOwnerToken,
		createOwnerCategory,
		createOwnerMenuItem,
		deleteOwnerCategory,
		deleteOwnerMenuItem,
		fetchOwnerAnalytics,
		fetchOwnerCafe,
		fetchOwnerCategories,
		fetchOwnerMenuItems,
		fetchOwnerReviews,
		logoutOwner,
		resolveMediaUrl,
		resolveOwnerReview,
		toggleOwnerSoldOut,
		updateOwnerCafe,
		uploadOwnerImage
	} from '#lib/api/client';
	import type {
		AnalyticsSummary,
		CafeProfile,
		Category,
		InternalReview,
		MenuItem
	} from '#lib/api/types';
	import QrGeneratorCard from '#lib/components/dashboard/QrGeneratorCard.svelte';
	import SoldOutSwitch from '#lib/components/dashboard/SoldOutSwitch.svelte';
	import Listbox, { type ListboxOption } from '#lib/components/ui/Listbox.svelte';
	import MeniscusTabBar, { type MeniscusTabItem } from '#lib/components/ui/MeniscusTabBar.svelte';
	import { formatIDR } from '#lib/utils/currency';
	import { computeOpenStatus } from '#lib/utils/open-status';

	type TabKey = 'menu' | 'qr' | 'reviews' | 'settings';
	type StockFilter = 'all' | 'sold-out';

	let activeTab = $state<TabKey>('menu');
	let stockFilter = $state<StockFilter>('all');

	let loadingInitial = $state(true);
	let loadError = $state('');
	let actionError = $state('');

	let cafe = $state<CafeProfile | null>(null);
	let categories = $state<Category[]>([]);
	let menuItems = $state<MenuItem[]>([]);
	let reviews = $state<InternalReview[]>([]);
	let analytics = $state<AnalyticsSummary>({
		days: 7,
		page_views: 0,
		gmaps_clicks: 0,
		review_redirects: 0,
		internal_reviews: 0
	});

	// Tambah kategori
	let newCategoryName = $state('');
	let addingCategory = $state(false);

	// Tambah menu baru
	let showAddMenu = $state(false);
	let newItemName = $state('');
	let newItemPrice = $state('25000');
	let newItemCategoryId = $state('');
	let newItemDesc = $state('');
	let newItemBestSeller = $state(false);
	let newItemImage = $state('/images/menu/iced-coffee.svg');
	let uploadingMenuImg = $state(false);
	let savingMenu = $state(false);

	// Pengaturan kafe
	let settingName = $state('');
	let settingDesc = $state('');
	let settingLogo = $state('');
	let settingWa = $state('');
	let settingMaps = $state('');
	let settingReview = $state('');
	let settingForceClosed = $state(false);
	let uploadingLogo = $state(false);
	let savingSettings = $state(false);
	let settingsSaved = $state(false);

	const imageChoices: ListboxOption[] = [
		{ label: 'Preset: Es Kopi Susu', value: '/images/menu/iced-coffee.svg' },
		{ label: 'Preset: Americano / Pour Over', value: '/images/menu/americano.svg' },
		{ label: 'Preset: Matcha Latte', value: '/images/menu/matcha.svg' },
		{ label: 'Preset: Dark Chocolate', value: '/images/menu/chocolate.svg' },
		{ label: 'Preset: Lychee Breeze', value: '/images/menu/lychee.svg' },
		{ label: 'Preset: Butter Croissant', value: '/images/menu/croissant.svg' },
		{ label: 'Preset: Brioche Toast', value: '/images/menu/toast.svg' }
	];

	function syncSettingsForm(c: CafeProfile) {
		settingName = c.name;
		settingDesc = c.description;
		settingLogo = c.logo_url;
		settingWa = c.whatsapp_number;
		settingMaps = c.google_maps_url;
		settingReview = c.google_review_url;
		settingForceClosed = c.is_force_closed;
	}

	async function loadDashboard() {
		loadingInitial = true;
		loadError = '';
		try {
			const [c, cats, items, revs, stats] = await Promise.all([
				fetchOwnerCafe(),
				fetchOwnerCategories(),
				fetchOwnerMenuItems(),
				fetchOwnerReviews(),
				fetchOwnerAnalytics(7)
			]);
			cafe = c;
			categories = cats;
			menuItems = items;
			reviews = revs;
			analytics = stats;
			syncSettingsForm(c);
			if (!newItemCategoryId && cats.length > 0) {
				newItemCategoryId = cats[0].id;
			}
		} catch (err) {
			if (err instanceof ApiError && err.status === 401) {
				clearOwnerToken();
				await goto('/login');
				return;
			}
			loadError =
				err instanceof ApiError ? err.message : 'Gagal memuat dashboard dari server.';
		} finally {
			loadingInitial = false;
		}
	}

	$effect(() => {
		loadDashboard();
	});

	let openStatus = $derived(cafe ? computeOpenStatus(cafe) : null);
	let soldOutCount = $derived(menuItems.filter((i) => i.is_sold_out).length);
	let availableCount = $derived(menuItems.length - soldOutCount);
	let unresolvedReviewsCount = $derived(reviews.filter((r) => !r.is_resolved).length);

	let visibleMenuItems = $derived(
		stockFilter === 'sold-out' ? menuItems.filter((item) => item.is_sold_out) : menuItems
	);

	let categoryOptions = $derived<ListboxOption[]>(
		categories.map((cat) => ({ value: cat.id, label: cat.name }))
	);

	let dashboardTabs = $derived<MeniscusTabItem[]>([
		{ id: 'menu', label: 'Stok', icon: UtensilsCrossed },
		{ id: 'qr', label: 'QR Code', icon: QrCode },
		{
			id: 'reviews',
			label: 'Ulasan',
			icon: MessageSquareWarning,
			badge: unresolvedReviewsCount
		},
		{ id: 'settings', label: 'Pengaturan', icon: Settings }
	]);

	async function handleToggleSoldOut(item: MenuItem) {
		actionError = '';
		const targetState = !item.is_sold_out;
		menuItems = menuItems.map((m) =>
			m.id === item.id ? { ...m, is_sold_out: targetState } : m
		);

		try {
			const res = await toggleOwnerSoldOut(item.id, targetState);
			if (cafe) {
				cafe = { ...cafe, menu_version: res.menu_version };
			}
		} catch (err) {
			// Rollback optimistic update on failure
			menuItems = menuItems.map((m) =>
				m.id === item.id ? { ...m, is_sold_out: item.is_sold_out } : m
			);
			actionError =
				err instanceof ApiError ? err.message : 'Gagal memperbarui status Sold Out.';
		}
	}

	async function handleMenuImageFile(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		actionError = '';
		uploadingMenuImg = true;
		try {
			const uploaded = await uploadOwnerImage(file, 'menu');
			newItemImage = uploaded.image_url;
		} catch (err) {
			actionError = err instanceof ApiError ? err.message : 'Gagal mengunggah gambar menu.';
		} finally {
			uploadingMenuImg = false;
			input.value = '';
		}
	}

	async function handleLogoImageFile(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		actionError = '';
		uploadingLogo = true;
		try {
			const uploaded = await uploadOwnerImage(file, 'logo');
			settingLogo = uploaded.image_url;
		} catch (err) {
			actionError = err instanceof ApiError ? err.message : 'Gagal mengunggah logo.';
		} finally {
			uploadingLogo = false;
			input.value = '';
		}
	}

	async function handleAddMenuItem(e: SubmitEvent) {
		e.preventDefault();
		const parsedPrice = Number.parseInt(newItemPrice, 10);
		if (!newItemName.trim() || Number.isNaN(parsedPrice) || parsedPrice < 0) return;

		actionError = '';
		savingMenu = true;
		try {
			const created = await createOwnerMenuItem({
				category_id: newItemCategoryId || null,
				name: newItemName.trim(),
				description: newItemDesc.trim(),
				price: parsedPrice,
				image_url: newItemImage,
				is_best_seller: newItemBestSeller,
				is_sold_out: false,
				sort_order: menuItems.length + 1
			});
			menuItems = [...menuItems, created];
			newItemName = '';
			newItemDesc = '';
			newItemPrice = '25000';
			newItemBestSeller = false;
			showAddMenu = false;
		} catch (err) {
			actionError = err instanceof ApiError ? err.message : 'Gagal menyimpan menu.';
		} finally {
			savingMenu = false;
		}
	}

	async function handleDeleteMenuItem(itemId: string) {
		actionError = '';
		try {
			await deleteOwnerMenuItem(itemId);
			menuItems = menuItems.filter((m) => m.id !== itemId);
		} catch (err) {
			actionError = err instanceof ApiError ? err.message : 'Gagal menghapus menu.';
		}
	}

	async function handleAddCategory(e: SubmitEvent) {
		e.preventDefault();
		const clean = newCategoryName.trim();
		if (!clean) return;

		actionError = '';
		addingCategory = true;
		try {
			const created = await createOwnerCategory({
				name: clean,
				sort_order: categories.length + 1
			});
			categories = [...categories, created];
			if (!newItemCategoryId) newItemCategoryId = created.id;
			newCategoryName = '';
		} catch (err) {
			actionError = err instanceof ApiError ? err.message : 'Gagal menambah kategori.';
		} finally {
			addingCategory = false;
		}
	}

	async function handleDeleteCategory(categoryId: string) {
		actionError = '';
		try {
			await deleteOwnerCategory(categoryId);
			categories = categories.filter((c) => c.id !== categoryId);
			menuItems = menuItems.map((m) =>
				m.category_id === categoryId ? { ...m, category_id: null } : m
			);
		} catch (err) {
			actionError = err instanceof ApiError ? err.message : 'Gagal menghapus kategori.';
		}
	}

	async function handleToggleReviewResolved(rev: InternalReview) {
		actionError = '';
		const nextResolved = !rev.is_resolved;
		try {
			await resolveOwnerReview(rev.id, nextResolved);
			reviews = reviews.map((r) =>
				r.id === rev.id ? { ...r, is_resolved: nextResolved } : r
			);
		} catch (err) {
			actionError = err instanceof ApiError ? err.message : 'Gagal memperbarui status ulasan.';
		}
	}

	async function handleSaveSettings(e: SubmitEvent) {
		e.preventDefault();
		if (!cafe) return;

		actionError = '';
		savingSettings = true;
		try {
			const updated = await updateOwnerCafe({
				name: settingName.trim() || cafe.name,
				description: settingDesc.trim(),
				logo_url: settingLogo.trim(),
				whatsapp_number: settingWa.trim(),
				google_maps_url: settingMaps.trim(),
				google_review_url: settingReview.trim(),
				is_force_closed: settingForceClosed
			});
			cafe = updated;
			syncSettingsForm(updated);
			settingsSaved = true;
			setTimeout(() => (settingsSaved = false), 2000);
		} catch (err) {
			actionError = err instanceof ApiError ? err.message : 'Gagal menyimpan pengaturan.';
		} finally {
			savingSettings = false;
		}
	}

	async function handleLogout() {
		await logoutOwner();
		await goto('/login');
	}
</script>

<svelte:head>
	<title>Dashboard Owner · {cafe ? cafe.name : 'MejaQR'}</title>
</svelte:head>

{#if loadingInitial}
	<main class="flex min-h-screen items-center justify-center px-4">
		<div class="w-full max-w-sm rounded-3xl border border-border-hairline bg-surface-card p-6 text-center shadow-card">
			<p class="text-sm font-bold text-ink-primary">Memuat dashboard kafe...</p>
			<p class="mt-1 text-xs text-ink-muted">Menghubungkan ke server API MejaQR</p>
		</div>
	</main>
{:else if loadError || !cafe}
	<main class="flex min-h-screen items-center justify-center px-4">
		<div class="w-full max-w-sm rounded-3xl border border-border-hairline bg-surface-card p-6 text-center shadow-card">
			<AlertCircle class="mx-auto h-8 w-8 text-action-destructive" />
			<h1 class="mt-3 text-lg font-extrabold text-ink-primary">Gagal Memuat Dashboard</h1>
			<p class="mt-1 text-xs text-ink-secondary">{loadError}</p>
			<div class="mt-5 flex flex-col gap-2">
				<button
					type="button"
					onclick={loadDashboard}
					class="motion-micro inline-flex min-h-11 items-center justify-center gap-2 rounded-full bg-action-primary px-4 py-2.5 text-xs font-extrabold text-ink-on-dark hover:bg-action-primary-hover"
				>
					<RefreshCw class="h-4 w-4" />
					<span>Coba Lagi</span>
				</button>
				<a
					href="/login"
					class="motion-micro inline-flex min-h-11 items-center justify-center rounded-full border border-border-hairline bg-surface-card px-4 py-2.5 text-xs font-bold text-ink-primary hover:bg-surface-subtle"
				>
					Ke Halaman Login
				</a>
			</div>
		</div>
	</main>
{:else}
	<div class="min-h-screen pb-32">
		<a
			href="#dashboard-main"
			class="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:rounded-xl focus:bg-action-accent focus:px-4 focus:py-2 focus:text-sm focus:font-bold focus:text-ink-on-dark"
		>
			Lewati ke konten dashboard
		</a>

		<!-- Espresso Command Header -->
		<header class="border-b border-border-hairline bg-surface-ink px-4 py-4 text-ink-on-dark">
			<div class="mx-auto flex max-w-xl items-center justify-between gap-3">
				<div class="min-w-0">
					<div class="flex flex-wrap items-center gap-2">
						<span
							class="rounded-md bg-action-accent-soft px-2 py-0.5 text-[10px] font-extrabold uppercase tracking-wider text-action-accent-ink"
						>
							Owner
						</span>
						{#if openStatus}
							<span
								class={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[11px] font-bold text-ink-on-dark ${
									openStatus.isOpen ? 'bg-status-open-bg' : 'bg-status-closed-bg'
								}`}
							>
								{#if openStatus.isOpen}
									<CheckCircle2 class="h-3 w-3" />
								{:else}
									<XCircle class="h-3 w-3" />
								{/if}
								<span>{openStatus.statusText}</span>
							</span>
						{/if}
					</div>
					<h1 class="mt-1.5 truncate text-2xl font-extrabold tracking-tight text-ink-on-dark">
						{cafe.name}
					</h1>
				</div>

				<div class="flex shrink-0 items-center gap-2">
					<a
						href={`/${cafe.slug}`}
						class="motion-micro inline-flex min-h-11 items-center gap-1.5 rounded-full bg-surface-card px-4 py-2 text-xs font-extrabold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97]"
					>
						<Store class="h-4 w-4" />
						<span>Lihat Menu</span>
						<ExternalLink class="h-3.5 w-3.5 text-ink-muted" />
					</a>

					<button
						type="button"
						aria-label="Keluar"
						onclick={handleLogout}
						class="motion-micro flex h-11 w-11 items-center justify-center rounded-full border border-border-hairline/25 bg-surface-ink-hover text-ink-on-dark hover:bg-surface-ink-active active:scale-95"
					>
						<LogOut class="h-4 w-4" />
					</button>
				</div>
			</div>
		</header>

		<main id="dashboard-main" class="mx-auto max-w-xl space-y-5 px-4 pt-5">
			{#if actionError}
				<div
					role="alert"
					class="flex items-start justify-between gap-2 rounded-2xl border border-status-closed-border bg-status-closed-soft p-3.5 text-xs font-semibold text-status-closed-ink"
				>
					<div class="flex items-start gap-2">
						<AlertCircle class="mt-0.5 h-4 w-4 shrink-0" />
						<span>{actionError}</span>
					</div>
					<button
						type="button"
						onclick={() => (actionError = '')}
						class="text-xs font-extrabold underline"
					>
						Tutup
					</button>
				</div>
			{/if}

			<!-- Asymmetric Overview -->
			<section aria-label="Ringkasan operasional" class="grid grid-cols-2 gap-3">
				<div
					class="col-span-2 flex items-center justify-between gap-4 rounded-2xl border border-border-hairline bg-surface-card p-4 shadow-card"
				>
					<div>
						<p class="text-xs font-bold uppercase tracking-wider text-ink-muted">
							Ketersediaan Menu
						</p>
						<p class="mt-1 text-3xl font-extrabold text-ink-primary tabular-nums">
							{availableCount} <span class="text-base font-bold text-ink-secondary">Tersedia</span>
						</p>
						<p class="mt-0.5 text-xs text-ink-secondary tabular-nums">
							{analytics.page_views} kunjungan katalog · {analytics.gmaps_clicks} klik Maps (7 hari)
						</p>
					</div>

					<button
						type="button"
						onclick={() => {
							activeTab = 'menu';
							stockFilter = soldOutCount > 0 ? 'sold-out' : 'all';
						}}
						class={`motion-micro flex min-h-12 shrink-0 flex-col items-end justify-center rounded-xl border px-3.5 py-2 text-right active:scale-[0.97] ${
							soldOutCount > 0
								? 'border-status-closed-border bg-status-closed-soft text-status-closed-ink'
								: 'border-status-open-border bg-status-open-soft text-status-open-ink'
						}`}
					>
						<span class="text-xl font-extrabold leading-none tabular-nums">{soldOutCount}</span>
						<span class="mt-1 text-[11px] font-bold">Sold Out</span>
					</button>
				</div>

				<button
					type="button"
					onclick={() => (activeTab = 'reviews')}
					class="motion-micro flex min-h-20 flex-col items-start justify-between rounded-2xl border border-border-hairline bg-surface-card p-3.5 text-left shadow-card hover:bg-surface-subtle active:scale-[0.98]"
				>
					<span class="text-xs font-semibold text-ink-muted">Masukan Baru</span>
					<span
						class={`text-2xl font-extrabold tabular-nums ${
							unresolvedReviewsCount > 0 ? 'text-action-accent' : 'text-ink-primary'
						}`}
					>
						{unresolvedReviewsCount}
					</span>
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'qr')}
					class="motion-micro flex min-h-20 flex-col items-start justify-between rounded-2xl border border-border-hairline bg-surface-card p-3.5 text-left shadow-card hover:bg-surface-subtle active:scale-[0.98]"
				>
					<span class="text-xs font-semibold text-ink-muted">QR Katalog Menu</span>
					<span class="inline-flex items-center gap-1.5 text-sm font-extrabold text-ink-primary">
						<QrCode class="h-4 w-4 text-action-accent" />
						<span>Buka QR</span>
					</span>
				</button>
			</section>

			<!-- TAB 1: MENU & SOLD OUT 1-KLIK -->
			{#if activeTab === 'menu'}
				<section aria-label="Kelola Stok dan Menu" class="space-y-4">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<div>
							<h2 class="text-lg font-extrabold text-ink-primary">Stok & Daftar Menu</h2>
							<p class="text-xs text-ink-secondary">
								Ketuk switch di kanan untuk tandai menu habis dalam 1 detik.
							</p>
						</div>

						<button
							type="button"
							aria-expanded={showAddMenu}
							onclick={() => (showAddMenu = !showAddMenu)}
							class="motion-micro inline-flex min-h-11 shrink-0 items-center gap-1.5 rounded-full bg-action-primary px-4 py-2.5 text-xs font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.97]"
						>
							<Plus class="h-4 w-4" />
							<span>{showAddMenu ? 'Tutup Form' : 'Tambah Menu'}</span>
						</button>
					</div>

					<!-- Filter Stok Cepat -->
					<div
						role="group"
						aria-label="Filter stok menu"
						class="grid grid-cols-2 gap-2 rounded-full border border-border-hairline bg-surface-subtle p-1"
					>
						<button
							type="button"
							aria-pressed={stockFilter === 'all'}
							onclick={() => (stockFilter = 'all')}
							class={`motion-micro min-h-10 rounded-full text-xs font-bold ${
								stockFilter === 'all'
									? 'bg-surface-card text-ink-primary shadow-card'
									: 'text-ink-secondary hover:text-ink-primary'
							}`}
						>
							Semua ({menuItems.length})
						</button>
						<button
							type="button"
							aria-pressed={stockFilter === 'sold-out'}
							onclick={() => (stockFilter = 'sold-out')}
							class={`motion-micro inline-flex min-h-10 items-center justify-center gap-1.5 rounded-full text-xs font-bold ${
								stockFilter === 'sold-out'
									? 'bg-surface-card text-status-closed-ink shadow-card'
									: 'text-ink-secondary hover:text-ink-primary'
							}`}
						>
							<Ban class="h-3.5 w-3.5" />
							<span>Sedang Habis ({soldOutCount})</span>
						</button>
					</div>

					<!-- Form Tambah Menu + Upload WebP -->
					{#if showAddMenu}
						<form
							onsubmit={handleAddMenuItem}
							class="animate-sheet-in space-y-3.5 rounded-2xl border border-border-hairline bg-surface-card p-5 shadow-raised"
						>
							<h3 class="text-sm font-extrabold text-ink-primary">Tambah Menu Baru</h3>

							<div class="grid grid-cols-1 items-start gap-3 sm:grid-cols-2">
								<div class="flex flex-col gap-1">
									<label for="new-menu-name" class="block text-xs font-bold text-ink-secondary">
										Nama Menu *
									</label>
									<input
										id="new-menu-name"
										type="text"
										required
										bind:value={newItemName}
										placeholder="Contoh: Kopi Susu Oat"
										class="motion-micro h-11 w-full min-w-0 rounded-2xl border border-border-hairline bg-surface-card px-3.5 text-sm font-semibold text-ink-primary shadow-card placeholder:text-ink-muted focus:border-action-primary"
									/>
								</div>

								<div class="flex flex-col gap-1">
									<label for="new-menu-price" class="block text-xs font-bold text-ink-secondary">
										Harga (IDR) *
									</label>
									<input
										id="new-menu-price"
										type="number"
										min="0"
										step="500"
										required
										bind:value={newItemPrice}
										class="motion-micro h-11 w-full min-w-0 rounded-2xl border border-border-hairline bg-surface-card px-3.5 text-sm font-semibold text-ink-primary shadow-card tabular-nums focus:border-action-primary"
									/>
								</div>
							</div>

							<div class="grid grid-cols-1 items-start gap-3 sm:grid-cols-2">
								<Listbox
									id="new-menu-cat"
									label="Kategori"
									options={categoryOptions}
									value={newItemCategoryId}
									onChange={(val) => (newItemCategoryId = val)}
								/>

								<Listbox
									id="new-menu-img"
									label="Atau pilih preset ikon"
									options={imageChoices}
									value={newItemImage}
									onChange={(val) => (newItemImage = val)}
								/>
							</div>

							<!-- Upload Foto (Otomatis WebP di Server Go) -->
							<div class="flex items-center gap-3 rounded-2xl border border-border-hairline bg-surface-page p-3">
								<img
									src={resolveMediaUrl(newItemImage, '/images/menu/iced-coffee.svg')}
									alt="Preview gambar menu"
									width="56"
									height="56"
									class="h-14 w-14 shrink-0 rounded-xl border border-border-hairline bg-surface-card object-cover"
								/>
								<div class="min-w-0 flex-1">
									<label
										for="upload-menu-file"
										class="motion-micro inline-flex min-h-10 cursor-pointer items-center gap-1.5 rounded-full border border-border-hairline bg-surface-card px-3.5 py-1.5 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle"
									>
										<ImagePlus class="h-4 w-4 text-action-accent" />
										<span>{uploadingMenuImg ? 'Mengompresi WebP...' : 'Upload Foto Menu'}</span>
									</label>
									<input
										id="upload-menu-file"
										type="file"
										accept="image/jpeg,image/png,image/webp"
										disabled={uploadingMenuImg}
										onchange={handleMenuImageFile}
										class="sr-only"
									/>
									<p class="mt-1 truncate text-[11px] text-ink-muted">
										JPG/PNG/WebP otomatis dikonversi ke .webp
									</p>
								</div>
							</div>

							<div class="flex flex-col gap-1">
								<label for="new-menu-desc" class="block text-xs font-bold text-ink-secondary">
									Deskripsi singkat
								</label>
								<input
									id="new-menu-desc"
									type="text"
									bind:value={newItemDesc}
									placeholder="Penjelasan rasa atau komposisi..."
									class="motion-micro h-11 w-full rounded-2xl border border-border-hairline bg-surface-card px-3.5 text-sm text-ink-primary shadow-card placeholder:text-ink-muted focus:border-action-primary"
								/>
							</div>

							<label class="inline-flex min-h-10 cursor-pointer items-center gap-2.5 text-xs font-bold text-ink-primary">
								<input
									type="checkbox"
									bind:checked={newItemBestSeller}
									class="h-5 w-5 rounded border-border-strong accent-action-accent"
								/>
								<span>Tandai sebagai Best Seller</span>
							</label>

							<button
								type="submit"
								disabled={savingMenu || uploadingMenuImg}
								aria-busy={savingMenu}
								class="motion-micro min-h-11 w-full rounded-full bg-action-primary py-3 text-sm font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98]"
							>
								{savingMenu ? 'Menyimpan...' : 'Simpan Menu'}
							</button>
						</form>
					{/if}

					<!-- Daftar Item dengan Switch Sold Out -->
					{#if visibleMenuItems.length === 0}
						<div
							class="flex min-h-44 flex-col items-center justify-center rounded-2xl border border-dashed border-border-strong bg-surface-card p-6 text-center"
						>
							<p class="text-sm font-extrabold text-ink-primary">
								{stockFilter === 'sold-out'
									? 'Semua menu sedang tersedia'
									: 'Belum ada item menu'}
							</p>
							<p class="mt-1 text-xs text-ink-secondary">
								{stockFilter === 'sold-out'
									? 'Tidak ada item yang berstatus Sold Out saat ini.'
									: 'Ketuk tombol Tambah Menu di atas untuk mulai mengisi katalog.'}
							</p>
						</div>
					{:else}
						<div class="space-y-2.5">
							{#each visibleMenuItems as item (item.id)}
								{@const categoryName =
									categories.find((c) => c.id === item.category_id)?.name ??
									'Tanpa Kategori'}
								<div
									class={`flex items-center justify-between gap-3 rounded-2xl border p-3.5 motion-micro ${
										item.is_sold_out
											? 'border-status-closed-border bg-status-closed-soft'
											: 'border-border-hairline bg-surface-card shadow-card'
									}`}
								>
									<div class="flex min-w-0 flex-1 items-center gap-3">
										<img
											src={resolveMediaUrl(item.image_url, '/images/menu/iced-coffee.svg')}
											alt={item.name}
											width="48"
											height="48"
											class={`h-12 w-12 shrink-0 rounded-xl border border-border-hairline object-cover ${
												item.is_sold_out ? 'opacity-45 grayscale' : ''
											}`}
										/>

										<div class="min-w-0 flex-1">
											<div class="flex items-center gap-1.5">
												<p
													class={`truncate text-sm font-extrabold ${
														item.is_sold_out ? 'text-status-closed-ink' : 'text-ink-primary'
													}`}
												>
													{item.name}
												</p>
												{#if item.is_best_seller}
													<Flame class="h-3.5 w-3.5 shrink-0 text-action-accent" />
												{/if}
											</div>
											<p class="mt-0.5 text-xs font-semibold text-ink-secondary tabular-nums">
												{formatIDR(item.price)} · {categoryName}
											</p>
										</div>
									</div>

									<div class="flex shrink-0 items-center gap-2">
										<SoldOutSwitch
											soldOut={item.is_sold_out}
											itemName={item.name}
											onToggle={() => handleToggleSoldOut(item)}
										/>

										<button
											type="button"
											aria-label={`Hapus ${item.name}`}
											onclick={() => handleDeleteMenuItem(item.id)}
											class="motion-micro flex h-11 w-11 items-center justify-center rounded-full text-action-destructive hover:bg-status-closed-soft active:scale-95"
										>
											<Trash2 class="h-4 w-4" />
										</button>
									</div>
								</div>
							{/each}
						</div>
					{/if}

					<!-- Manajemen Kategori -->
					<div class="rounded-2xl border border-border-hairline bg-surface-card p-4 shadow-card">
						<h3 class="text-sm font-extrabold text-ink-primary">Kategori Menu</h3>
						<div class="mt-3 flex flex-wrap gap-2">
							{#each categories as cat (cat.id)}
								<span
									class="inline-flex min-h-10 items-center gap-2 rounded-full border border-border-hairline bg-surface-page pr-1.5 pl-3.5 text-xs font-bold text-ink-primary"
								>
									<span>{cat.name}</span>
									<button
										type="button"
										aria-label={`Hapus kategori ${cat.name}`}
										onclick={() => handleDeleteCategory(cat.id)}
										class="motion-micro flex h-7 w-7 items-center justify-center rounded-full text-action-destructive hover:bg-status-closed-soft"
									>
										<Trash2 class="h-3.5 w-3.5" />
									</button>
								</span>
							{/each}
						</div>

						<form onsubmit={handleAddCategory} class="mt-3.5 flex gap-2">
							<input
								type="text"
								aria-label="Nama kategori baru"
								bind:value={newCategoryName}
								placeholder="Kategori baru (mis. Pastry)"
								class="motion-micro h-11 min-w-0 flex-1 rounded-full border border-border-hairline bg-surface-page px-4 text-xs font-semibold text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
							/>
							<button
								type="submit"
								disabled={addingCategory}
								class="motion-micro min-h-11 rounded-full bg-action-primary px-5 py-2 text-xs font-bold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.97]"
							>
								{addingCategory ? 'Menambah...' : 'Tambah'}
							</button>
						</form>
					</div>
				</section>
			{/if}

			<!-- TAB 2: QR CODE KATALOG -->
			{#if activeTab === 'qr'}
				<QrGeneratorCard slug={cafe.slug} cafeName={cafe.name} />
			{/if}

			<!-- TAB 3: ULASAN INTERNAL -->
			{#if activeTab === 'reviews'}
				<section aria-label="Masukan Internal Pelanggan" class="space-y-3.5">
					<div>
						<h2 class="text-lg font-extrabold text-ink-primary">Masukan Internal Pelanggan</h2>
						<p class="mt-0.5 max-w-[65ch] text-xs leading-relaxed text-ink-secondary">
							Ulasan bintang 1 sampai 3 masuk ke sini agar langsung ditangani tim internal kafe.
						</p>
					</div>

					{#if reviews.length === 0}
						<div
							class="flex min-h-52 flex-col items-center justify-center rounded-2xl border border-dashed border-border-strong bg-surface-card p-8 text-center"
						>
							<p class="text-sm font-extrabold text-ink-primary">Belum ada masukan internal</p>
							<p class="mt-1 text-xs text-ink-secondary">
								Masukan pelanggan yang memberi rating 1 sampai 3 bintang akan tampil di sini.
							</p>
						</div>
					{:else}
						<div class="space-y-3">
							{#each reviews as rev (rev.id)}
								<article
									class={`rounded-2xl border p-4 motion-micro ${
										rev.is_resolved
											? 'border-border-hairline bg-surface-soldout'
											: 'border-border-featured bg-surface-card shadow-card'
									}`}
								>
									<div class="flex items-start justify-between gap-2">
										<span
											class="inline-flex items-center gap-1 rounded-lg border border-status-warn-border bg-status-warn-soft px-2.5 py-1 text-xs font-extrabold text-status-warn-ink tabular-nums"
										>
											<Star class="h-3.5 w-3.5 fill-star-filled text-star-filled" />
											<span>{rev.rating}/5</span>
										</span>

										<button
											type="button"
											aria-pressed={rev.is_resolved}
											onclick={() => handleToggleReviewResolved(rev)}
											class={`motion-micro inline-flex min-h-10 items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-bold active:scale-[0.97] ${
												rev.is_resolved
													? 'border border-status-open-border bg-status-open-soft text-status-open-ink'
													: 'bg-action-primary text-ink-on-dark shadow-card hover:bg-action-primary-hover'
											}`}
										>
											<CheckCircle2 class="h-3.5 w-3.5" />
											<span>{rev.is_resolved ? 'Selesai' : 'Tandai Selesai'}</span>
										</button>
									</div>

									<p class="mt-3 max-w-[65ch] text-sm font-medium leading-relaxed text-ink-primary">
										"{rev.comment}"
									</p>

									<p class="mt-2 text-xs font-medium text-ink-muted">
										{rev.customer_name || 'Anonim'}
										{#if rev.customer_contact}
											· {rev.customer_contact}
										{/if}
									</p>
								</article>
							{/each}
						</div>
					{/if}
				</section>
			{/if}

			<!-- TAB 4: PROFIL & PENGATURAN KAFE -->
			{#if activeTab === 'settings'}
				<section aria-label="Pengaturan Profil Kafe" class="space-y-4">
					<form
						onsubmit={handleSaveSettings}
						class="space-y-4 rounded-2xl border border-border-hairline bg-surface-card p-4 shadow-card sm:p-5"
					>
						<h2 class="text-lg font-extrabold text-ink-primary">Pengaturan Profil Kafe</h2>

						<div class="flex items-center gap-3 rounded-2xl border border-border-hairline bg-surface-page p-3">
							<img
								src={resolveMediaUrl(settingLogo, '/images/kopi-senja-logo.svg')}
								alt="Logo kafe"
								width="56"
								height="56"
								class="h-14 w-14 shrink-0 rounded-2xl border border-border-hairline bg-surface-ink object-cover"
							/>
							<div class="min-w-0 flex-1">
								<label
									for="upload-logo-file"
									class="motion-micro inline-flex min-h-10 cursor-pointer items-center gap-1.5 rounded-full border border-border-hairline bg-surface-card px-3.5 py-1.5 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle"
								>
									<ImagePlus class="h-4 w-4 text-action-accent" />
									<span>{uploadingLogo ? 'Mengunggah Logo...' : 'Ganti Logo Kafe'}</span>
								</label>
								<input
									id="upload-logo-file"
									type="file"
									accept="image/jpeg,image/png,image/webp"
									disabled={uploadingLogo}
									onchange={handleLogoImageFile}
									class="sr-only"
								/>
							</div>
						</div>

						<div class="flex flex-col gap-1">
							<label for="set-name" class="block text-xs font-bold text-ink-secondary">
								Nama Kafe
							</label>
							<input
								id="set-name"
								type="text"
								bind:value={settingName}
								class="motion-micro h-11 w-full rounded-2xl border border-border-hairline bg-surface-page px-3.5 text-sm font-semibold text-ink-primary focus:border-action-primary"
							/>
						</div>

						<div class="flex flex-col gap-1">
							<label for="set-desc" class="block text-xs font-bold text-ink-secondary">
								Deskripsi Singkat
							</label>
							<input
								id="set-desc"
								type="text"
								bind:value={settingDesc}
								class="motion-micro h-11 w-full rounded-2xl border border-border-hairline bg-surface-page px-3.5 text-sm text-ink-primary focus:border-action-primary"
							/>
						</div>

						<div class="flex flex-col gap-1">
							<label for="set-wa" class="block text-xs font-bold text-ink-secondary">
								Nomor WhatsApp Kafe (opsional)
							</label>
							<input
								id="set-wa"
								type="text"
								bind:value={settingWa}
								class="motion-micro h-11 w-full rounded-2xl border border-border-hairline bg-surface-page px-3.5 text-sm font-semibold text-ink-primary tabular-nums focus:border-action-primary"
							/>
						</div>

						<div class="flex flex-col gap-1">
							<label for="set-maps" class="block text-xs font-bold text-ink-secondary">
								Link Google Maps Kafe
							</label>
							<input
								id="set-maps"
								type="url"
								bind:value={settingMaps}
								class="motion-micro h-11 w-full rounded-2xl border border-border-hairline bg-surface-page px-3.5 text-xs font-medium text-ink-primary focus:border-action-primary"
							/>
						</div>

						<div class="flex flex-col gap-1">
							<label for="set-review" class="block text-xs font-bold text-ink-secondary">
								Link Ulasan Google Maps (untuk rating 4 atau 5 bintang)
							</label>
							<input
								id="set-review"
								type="url"
								bind:value={settingReview}
								class="motion-micro h-11 w-full rounded-2xl border border-border-hairline bg-surface-page px-3.5 text-xs font-medium text-ink-primary focus:border-action-primary"
							/>
						</div>

						<label
							class="flex min-h-14 cursor-pointer items-center justify-between gap-3 rounded-2xl border border-border-hairline bg-surface-page p-3.5"
						>
							<div>
								<p class="text-xs font-extrabold text-ink-primary">
									Tutup Sementara (Force Close)
								</p>
								<p class="mt-0.5 text-[11px] text-ink-secondary">
									Paksa status toko menjadi "Tutup" di halaman publik.
								</p>
							</div>
							<input
								type="checkbox"
								bind:checked={settingForceClosed}
								class="h-5 w-5 shrink-0 accent-action-destructive"
							/>
						</label>

						<button
							type="submit"
							disabled={savingSettings}
							aria-busy={savingSettings}
							class="motion-micro min-h-12 w-full rounded-full bg-action-primary py-3 text-sm font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98]"
						>
							{savingSettings
								? 'Menyimpan...'
								: settingsSaved
									? 'Pengaturan Tersimpan'
									: 'Simpan Pengaturan'}
						</button>
					</form>
				</section>
			{/if}
		</main>

		<!-- Meniscus Liquid Bottom Navigation -->
		<MeniscusTabBar
			tabs={dashboardTabs}
			activeId={activeTab}
			ariaLabel="Navigasi Dashboard"
			onSelect={(id) => (activeTab = id as TabKey)}
		/>
	</div>
{/if}
