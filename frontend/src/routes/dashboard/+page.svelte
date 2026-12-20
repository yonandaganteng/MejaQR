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
		DayKey,
		InternalReview,
		MenuItem,
		OperatingHours
	} from '#lib/api/types';
	import QrGeneratorCard from '#lib/components/dashboard/QrGeneratorCard.svelte';
	import SoldOutSwitch from '#lib/components/dashboard/SoldOutSwitch.svelte';
	import Listbox, { type ListboxOption } from '#lib/components/ui/Listbox.svelte';
	import MejaQrLogo from '#lib/components/ui/MejaQrLogo.svelte';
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
	let settingInstagram = $state('');
	const DAY_KEYS: DayKey[] = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'];

	let settingMaps = $state('');
	let settingReview = $state('');
	let settingOpenTime = $state('08:00');
	let settingCloseTime = $state('22:00');
	let settingWifiSsid = $state('');
	let settingWifiPassword = $state('');
	let settingForceClosed = $state(false);
	let settingPromoActive = $state(false);
	let settingPromoTitle = $state('');
	let settingPromoDesc = $state('');
	let settingPromoImage = $state('');
	let uploadingLogo = $state(false);
	let uploadingPromo = $state(false);
	let savingSettings = $state(false);
	let settingsSaved = $state(false);
	let savingPromo = $state(false);
	let promoSaved = $state(false);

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
		settingInstagram = c.instagram_url;
		settingMaps = c.google_maps_url;
		settingReview = c.google_review_url;
		const firstOpenDay =
			DAY_KEYS.map((k) => c.operating_hours?.[k]).find(
				(d) => d && !d.closed && d.open && d.close
			) ?? c.operating_hours?.mon;
		settingOpenTime = firstOpenDay?.open || '08:00';
		settingCloseTime = firstOpenDay?.close || '22:00';
		settingWifiSsid = c.wifi_ssid ?? '';
		settingWifiPassword = c.wifi_password ?? '';
		settingForceClosed = c.is_force_closed;
		settingPromoActive = c.promo_active;
		settingPromoTitle = c.promo_title;
		settingPromoDesc = c.promo_description;
		settingPromoImage = c.promo_image_url;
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

	const MAX_UPLOAD_BYTES = 4 * 1024 * 1024;

	function validateImageFile(file: File, input: HTMLInputElement): boolean {
		if (file.size > MAX_UPLOAD_BYTES) {
			actionError = 'Ukuran gambar terlalu besar (maks 4 MB). Coba kompres atau pilih file lain ya.';
			input.value = '';
			return false;
		}
		return true;
	}

	async function handleMenuImageFile(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !validateImageFile(file, input)) return;

		actionError = '';
		uploadingMenuImg = true;
		try {
			const uploaded = await uploadOwnerImage(file, 'menu');
			newItemImage = uploaded.url || uploaded.image_url;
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
		if (!file || !validateImageFile(file, input)) return;

		actionError = '';
		uploadingLogo = true;
		try {
			const uploaded = await uploadOwnerImage(file, 'logo');
			settingLogo = uploaded.url || uploaded.image_url;
		} catch (err) {
			actionError = err instanceof ApiError ? err.message : 'Gagal mengunggah logo.';
		} finally {
			uploadingLogo = false;
			input.value = '';
		}
	}

	async function handlePromoImageFile(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !validateImageFile(file, input)) return;

		actionError = '';
		uploadingPromo = true;
		try {
			const uploaded = await uploadOwnerImage(file, 'promo');
			settingPromoImage = uploaded.url || uploaded.image_url;
		} catch (err) {
			actionError = err instanceof ApiError ? err.message : 'Gagal mengunggah banner promo.';
		} finally {
			uploadingPromo = false;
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
			const openTime = settingOpenTime.trim() || '08:00';
			const closeTime = settingCloseTime.trim() || '22:00';
			const nextOperatingHours = DAY_KEYS.reduce((acc, day) => {
				const prev = cafe?.operating_hours?.[day];
				acc[day] = {
					open: openTime,
					close: closeTime,
					closed: prev?.closed ?? false
				};
				return acc;
			}, {} as OperatingHours);

			const updated = await updateOwnerCafe({
				name: settingName.trim() || cafe.name,
				description: settingDesc.trim(),
				logo_url: settingLogo.trim(),
				google_maps_url: settingMaps.trim(),
				google_review_url: settingReview.trim(),
				operating_hours: nextOperatingHours,
				wifi_ssid: settingWifiSsid.trim(),
				wifi_password: settingWifiPassword.trim(),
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

	async function handleSavePromoAndReservation(e: SubmitEvent) {
		e.preventDefault();
		if (!cafe) return;

		actionError = '';
		savingPromo = true;
		try {
			const updated = await updateOwnerCafe({
				whatsapp_number: settingWa.trim(),
				instagram_url: settingInstagram.trim(),
				promo_active: settingPromoActive,
				promo_title: settingPromoTitle.trim(),
				promo_description: settingPromoDesc.trim(),
				promo_image_url: settingPromoImage.trim()
			});
			cafe = updated;
			syncSettingsForm(updated);
			promoSaved = true;
			setTimeout(() => (promoSaved = false), 2000);
		} catch (err) {
			actionError =
				err instanceof ApiError ? err.message : 'Gagal menyimpan promo dan reservasi.';
		} finally {
			savingPromo = false;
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
		<p class="text-sm font-bold text-ink-secondary">Memuat...</p>
	</main>
{:else if loadError || !cafe}
	<main class="flex min-h-screen items-center justify-center px-4">
		<div class="w-full max-w-sm rounded-3xl bg-surface-card p-8 text-center shadow-card">
			<AlertCircle class="mx-auto h-7 w-7 text-action-destructive" />
			<h1 class="mt-3 text-base font-extrabold text-ink-primary">Gagal memuat</h1>
			<p class="mt-1.5 text-xs text-ink-secondary">{loadError}</p>
			<div class="mt-6 flex flex-col gap-2">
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
					class="motion-micro inline-flex min-h-11 items-center justify-center rounded-full bg-surface-subtle px-4 py-2.5 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover"
				>
					Login
				</a>
			</div>
		</div>
	</main>
{:else}
	<div class="min-h-screen overflow-x-clip pb-36">
		<a
			href="#dashboard-main"
			class="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:rounded-full focus:bg-action-accent focus:px-4 focus:py-2 focus:text-sm focus:font-bold focus:text-ink-on-dark"
		>
			Lewati ke konten
		</a>

		<!-- Minimal Header: Nama Kafe + Status -->
		<header class="px-4 pt-6 pb-2 md:px-6 lg:px-8 lg:pt-10">
			<div class="mx-auto flex max-w-4xl items-center justify-between gap-3">
				<div class="flex min-w-0 flex-wrap items-center gap-2.5">
					<h1 class="truncate text-xl font-extrabold tracking-tight text-ink-primary sm:text-2xl lg:text-3xl">
						{cafe.name}
					</h1>
					{#if openStatus}
						<span
							class={`inline-flex shrink-0 items-center gap-1 rounded-full px-2.5 py-1 text-[11px] font-bold ${
								openStatus.isOpen
									? 'bg-status-open-soft text-status-open-ink'
									: 'bg-status-closed-soft text-status-closed-ink'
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

				<div class="flex shrink-0 items-center gap-2">
					<a
						href={`/${cafe.slug}`}
						aria-label="Lihat menu publik"
						class="motion-micro inline-flex min-h-11 items-center gap-1.5 rounded-full bg-surface-card px-3.5 py-2 text-xs font-extrabold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97] sm:px-4"
					>
						<Store class="h-4 w-4 text-action-accent" />
						<span class="hidden sm:inline">Lihat Menu</span>
						<ExternalLink class="h-3.5 w-3.5 text-ink-muted" />
					</a>

					<button
						type="button"
						aria-label="Keluar"
						onclick={handleLogout}
						class="motion-micro flex h-11 w-11 items-center justify-center rounded-full bg-surface-subtle text-ink-secondary hover:bg-surface-subtle-hover hover:text-ink-primary active:scale-95"
					>
						<LogOut class="h-4 w-4" />
					</button>
				</div>
			</div>
		</header>

		<main id="dashboard-main" class="mx-auto max-w-4xl space-y-10 px-4 pt-8 md:px-6 lg:space-y-12 lg:px-8 lg:pt-10">
			{#if actionError}
				<div
					role="alert"
					class="flex items-start justify-between gap-2 rounded-2xl bg-status-closed-soft p-4 text-xs font-semibold text-status-closed-ink"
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

			<!-- TAB 1: STOK & MENU -->
			{#if activeTab === 'menu'}
				<!-- Ringkasan Stok Singkat -->
				<section aria-label="Ringkasan stok">
					<div class="flex items-center justify-between gap-4 rounded-3xl bg-surface-featured px-6 py-5 sm:px-8 sm:py-6">
						<div class="flex items-baseline gap-2.5">
							<p class="text-4xl font-extrabold leading-none tracking-tight text-ink-primary tabular-nums sm:text-5xl">
								{availableCount}
							</p>
							<p class="text-sm font-bold text-ink-secondary">Ready</p>
						</div>

						<button
							type="button"
							onclick={() => (stockFilter = stockFilter === 'sold-out' ? 'all' : 'sold-out')}
							class={`motion-micro inline-flex min-h-10 items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-bold tabular-nums active:scale-[0.97] ${
								soldOutCount > 0
									? 'bg-status-closed-soft text-status-closed-ink'
									: 'bg-surface-card/70 text-ink-muted'
							}`}
						>
							{#if soldOutCount > 0}
								<Ban class="h-3.5 w-3.5" />
							{/if}
							<span>{soldOutCount} Habis</span>
						</button>
					</div>
				</section>

				<section aria-label="Stok menu" class="space-y-6">
					<div class="flex items-center justify-between gap-3">
						<h2 class="text-lg font-extrabold tracking-tight text-ink-primary">Stok Menu</h2>

						<button
							type="button"
							aria-expanded={showAddMenu}
							onclick={() => (showAddMenu = !showAddMenu)}
							class="motion-micro inline-flex min-h-11 shrink-0 items-center gap-1.5 rounded-full bg-action-primary px-4 py-2.5 text-xs font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.97]"
						>
							<Plus class="h-4 w-4" />
							<span>{showAddMenu ? 'Tutup' : 'Tambah'}</span>
						</button>
					</div>

					<!-- Filter Stok -->
					<div
						role="group"
						aria-label="Filter stok"
						class="grid w-full max-w-xs grid-cols-2 gap-1.5 rounded-full bg-surface-subtle p-1"
					>
						<button
							type="button"
							aria-pressed={stockFilter === 'all'}
							onclick={() => (stockFilter = 'all')}
							class={`motion-micro min-h-10 rounded-full text-xs font-bold tabular-nums ${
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
							class={`motion-micro min-h-10 rounded-full text-xs font-bold tabular-nums ${
								stockFilter === 'sold-out'
									? 'bg-surface-card text-status-closed-ink shadow-card'
									: 'text-ink-secondary hover:text-ink-primary'
							}`}
						>
							Habis ({soldOutCount})
						</button>
					</div>

					<!-- Form Tambah Menu -->
					{#if showAddMenu}
						<form
							onsubmit={handleAddMenuItem}
							class="animate-sheet-in max-w-2xl space-y-5 rounded-3xl bg-surface-card p-6 shadow-raised"
						>
							<h3 class="text-base font-extrabold text-ink-primary">Menu Baru</h3>

							<div class="grid grid-cols-1 items-start gap-4 sm:grid-cols-2">
								<div class="flex flex-col gap-1.5">
									<label for="new-menu-name" class="block text-xs font-bold text-ink-secondary">
										Nama *
									</label>
									<input
										id="new-menu-name"
										type="text"
										required
										bind:value={newItemName}
										placeholder="Kopi Susu Oat"
										class="motion-micro h-11 w-full min-w-0 rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm font-semibold text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
									/>
								</div>

								<div class="flex flex-col gap-1.5">
									<label for="new-menu-price" class="block text-xs font-bold text-ink-secondary">
										Harga *
									</label>
									<input
										id="new-menu-price"
										type="number"
										min="0"
										step="500"
										required
										bind:value={newItemPrice}
										class="motion-micro h-11 w-full min-w-0 rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm font-semibold text-ink-primary tabular-nums focus:border-action-primary"
									/>
								</div>
							</div>

							<div class="grid grid-cols-1 items-start gap-4 sm:grid-cols-2">
								<Listbox
									id="new-menu-cat"
									label="Kategori"
									options={categoryOptions}
									value={newItemCategoryId}
									onChange={(val) => (newItemCategoryId = val)}
								/>

								<Listbox
									id="new-menu-img"
									label="Ikon Preset"
									options={imageChoices}
									value={newItemImage}
									onChange={(val) => (newItemImage = val)}
								/>
							</div>

							<div class="flex items-center gap-3.5">
								<img
									src={resolveMediaUrl(newItemImage, '/images/menu/iced-coffee.svg')}
									alt="Preview menu"
									width="56"
									height="56"
									class="h-14 w-14 shrink-0 rounded-2xl bg-surface-page object-cover"
								/>
								<label
									for="upload-menu-file"
									class="motion-micro inline-flex min-h-10 cursor-pointer items-center gap-1.5 rounded-full bg-surface-subtle px-4 py-2 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover"
								>
									<ImagePlus class="h-4 w-4 text-action-accent" />
									<span>{uploadingMenuImg ? 'Mengunggah...' : 'Upload Foto'}</span>
								</label>
								<input
									id="upload-menu-file"
									type="file"
									accept="image/jpeg,image/png,image/webp"
									disabled={uploadingMenuImg}
									onchange={handleMenuImageFile}
									class="sr-only"
								/>
							</div>

							<div class="flex flex-col gap-1.5">
								<label for="new-menu-desc" class="block text-xs font-bold text-ink-secondary">
									Deskripsi
								</label>
								<input
									id="new-menu-desc"
									type="text"
									bind:value={newItemDesc}
									placeholder="Catatan singkat"
									class="motion-micro h-11 w-full rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
								/>
							</div>

							<label class="inline-flex min-h-10 cursor-pointer items-center gap-2.5 text-xs font-bold text-ink-primary">
								<input
									type="checkbox"
									bind:checked={newItemBestSeller}
									class="h-5 w-5 rounded border-border-strong accent-action-accent"
								/>
								<span>Best Seller</span>
							</label>

							<button
								type="submit"
								disabled={savingMenu || uploadingMenuImg}
								aria-busy={savingMenu}
								class="motion-micro min-h-12 w-full rounded-full bg-action-primary py-3 text-sm font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98]"
							>
								{savingMenu ? 'Menyimpan...' : 'Simpan'}
							</button>
						</form>
					{/if}

					<!-- Daftar Menu Bersih (1 kontainer, divide-y) -->
					{#if visibleMenuItems.length === 0}
						<div class="rounded-3xl bg-surface-card px-6 py-14 text-center shadow-card">
							<p class="text-sm font-bold text-ink-secondary">
								{stockFilter === 'sold-out' ? 'Semua menu ready' : 'Belum ada menu'}
							</p>
						</div>
					{:else}
						<div class="overflow-hidden rounded-3xl bg-surface-card shadow-card divide-y divide-border-hairline">
							{#each visibleMenuItems as item (item.id)}
								{@const categoryName =
									categories.find((c) => c.id === item.category_id)?.name ??
									'Umum'}
								<div
									class={`flex flex-col gap-3 px-4 py-4 motion-micro sm:flex-row sm:items-center sm:justify-between sm:gap-4 sm:px-6 ${
										item.is_sold_out ? 'bg-surface-soldout/70' : 'hover:bg-surface-page/50'
									}`}
								>
									<div class="flex min-w-0 flex-1 items-center gap-3.5">
										<img
											src={resolveMediaUrl(item.image_url, '/images/menu/iced-coffee.svg')}
											alt={item.name}
											width="48"
											height="48"
											class={`h-12 w-12 shrink-0 rounded-xl object-cover ${
												item.is_sold_out ? 'opacity-45 grayscale' : ''
											}`}
										/>

										<div class="min-w-0 flex-1">
											<div class="flex items-center gap-1.5">
												<p
													class={`truncate text-sm font-bold ${
														item.is_sold_out ? 'text-status-closed-ink' : 'text-ink-primary'
													}`}
												>
													{item.name}
												</p>
												{#if item.is_best_seller}
													<Flame class="h-3.5 w-3.5 shrink-0 text-action-accent" />
												{/if}
											</div>
											<p class="mt-0.5 text-xs font-medium text-ink-secondary tabular-nums">
												{formatIDR(item.price)}
												<span class="hidden sm:inline"> · {categoryName}</span>
											</p>
										</div>

										<button
											type="button"
											aria-label={`Hapus ${item.name}`}
											onclick={() => handleDeleteMenuItem(item.id)}
											class="motion-micro flex h-11 w-11 shrink-0 items-center justify-center rounded-full text-ink-muted hover:bg-status-closed-soft hover:text-action-destructive active:scale-95 sm:hidden"
										>
											<Trash2 class="h-4 w-4" />
										</button>
									</div>

									<div class="flex items-center justify-between gap-2.5 sm:shrink-0 sm:justify-end">
										<span class="truncate text-xs text-ink-muted sm:hidden">
											{categoryName}
										</span>

										<SoldOutSwitch
											soldOut={item.is_sold_out}
											itemName={item.name}
											onToggle={() => handleToggleSoldOut(item)}
										/>

										<button
											type="button"
											aria-label={`Hapus ${item.name}`}
											onclick={() => handleDeleteMenuItem(item.id)}
											class="motion-micro hidden h-11 w-11 items-center justify-center rounded-full text-ink-muted hover:bg-status-closed-soft hover:text-action-destructive active:scale-95 sm:flex"
										>
											<Trash2 class="h-4 w-4" />
										</button>
									</div>
								</div>
							{/each}
						</div>
					{/if}

					<!-- Kategori -->
					<div class="space-y-4 pt-4">
						<h3 class="text-sm font-extrabold text-ink-primary">Kategori</h3>

						<div class="flex flex-wrap gap-2">
							{#each categories as cat (cat.id)}
								<span
									class="inline-flex min-h-10 items-center gap-1.5 rounded-full bg-surface-card pr-1.5 pl-4 text-xs font-bold text-ink-primary shadow-card"
								>
									<span>{cat.name}</span>
									<button
										type="button"
										aria-label={`Hapus kategori ${cat.name}`}
										onclick={() => handleDeleteCategory(cat.id)}
										class="motion-micro flex h-7 w-7 items-center justify-center rounded-full text-ink-muted hover:bg-status-closed-soft hover:text-action-destructive"
									>
										<Trash2 class="h-3.5 w-3.5" />
									</button>
								</span>
							{/each}
						</div>

						<form onsubmit={handleAddCategory} class="flex max-w-md gap-2">
							<input
								type="text"
								aria-label="Kategori baru"
								bind:value={newCategoryName}
								placeholder="Kategori baru"
								class="motion-micro h-11 min-w-0 flex-1 rounded-full border border-border-hairline/80 bg-surface-card px-4 text-xs font-semibold text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
							/>
							<button
								type="submit"
								disabled={addingCategory}
								class="motion-micro min-h-11 rounded-full bg-action-primary px-5 py-2 text-xs font-bold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.97]"
							>
								{addingCategory ? '...' : 'Tambah'}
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
				<section aria-label="Ulasan tamu" class="space-y-6">
					<h2 class="text-lg font-extrabold tracking-tight text-ink-primary">Ulasan Tamu</h2>

					{#if reviews.length === 0}
						<div class="rounded-3xl bg-surface-card px-6 py-14 text-center shadow-card">
							<p class="text-sm font-bold text-ink-secondary">Belum ada ulasan</p>
						</div>
					{:else}
						<div class="overflow-hidden rounded-3xl bg-surface-card shadow-card divide-y divide-border-hairline">
							{#each reviews as rev (rev.id)}
								<article
									class={`p-5 motion-micro sm:p-6 ${rev.is_resolved ? 'bg-surface-soldout/60' : ''}`}
								>
									<div class="flex items-center justify-between gap-3">
										<span
											class="inline-flex items-center gap-1 rounded-full bg-status-warn-soft px-3 py-1 text-xs font-extrabold text-status-warn-ink tabular-nums"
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
													? 'bg-status-open-soft text-status-open-ink'
													: 'bg-action-primary text-ink-on-dark hover:bg-action-primary-hover'
											}`}
										>
											<CheckCircle2 class="h-3.5 w-3.5" />
											<span>{rev.is_resolved ? 'Selesai' : 'Tandai'}</span>
										</button>
									</div>

									<p class="mt-3.5 max-w-[65ch] text-sm font-medium leading-relaxed text-ink-primary">
										"{rev.comment}"
									</p>

									<p class="mt-2 text-xs text-ink-muted">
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

			<!-- TAB 4: PROFIL & PENGATURAN -->
			{#if activeTab === 'settings'}
				<section aria-label="Pengaturan" class="grid grid-cols-1 gap-8 lg:grid-cols-2 lg:items-start">
					<!-- Promo & Reservasi -->
					<form
						onsubmit={handleSavePromoAndReservation}
						class="space-y-5 rounded-3xl bg-surface-card p-6 shadow-card sm:p-7"
					>
						<div class="flex items-center justify-between gap-3">
							<h2 class="text-lg font-extrabold tracking-tight text-ink-primary">
								Promo & Reservasi
							</h2>

							<button
								type="button"
								role="switch"
								aria-checked={settingPromoActive}
								aria-label={settingPromoActive ? 'Nonaktifkan Promo' : 'Aktifkan Promo'}
								onclick={() => (settingPromoActive = !settingPromoActive)}
								class={`motion-base relative inline-flex h-11 w-20 shrink-0 cursor-pointer items-center rounded-full p-1.5 shadow-card active:scale-[0.96] ${
									settingPromoActive
										? 'bg-status-open-bg'
										: 'bg-surface-subtle'
								}`}
							>
								<span
									class={`motion-base pointer-events-none inline-block h-8 w-8 rounded-full bg-surface-card shadow-card ${
										settingPromoActive ? 'translate-x-9' : 'translate-x-0'
									}`}
								></span>
							</button>
						</div>

						<div class="flex flex-col gap-1.5">
							<label for="set-promo-title" class="block text-xs font-bold text-ink-secondary">
								Judul Promo
							</label>
							<input
								id="set-promo-title"
								type="text"
								bind:value={settingPromoTitle}
								placeholder="Buy 1 Get 1 Kopi Susu"
								class="motion-micro h-11 w-full rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm font-semibold text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
							/>
						</div>

						<div class="flex flex-col gap-1.5">
							<label for="set-promo-desc" class="block text-xs font-bold text-ink-secondary">
								Deskripsi
							</label>
							<textarea
								id="set-promo-desc"
								rows="2"
								bind:value={settingPromoDesc}
								placeholder="Berlaku Senin - Jumat, 14.00 - 17.00"
								class="motion-micro w-full rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
							></textarea>
						</div>

						<div class="space-y-3">
							<div class="flex flex-wrap items-center gap-2.5">
								<label
									for="upload-promo-file"
									class="motion-micro inline-flex min-h-10 cursor-pointer items-center gap-1.5 rounded-full bg-surface-subtle px-4 py-2 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover"
								>
									<ImagePlus class="h-4 w-4 text-action-accent" />
									<span>{uploadingPromo ? 'Mengunggah...' : 'Upload Banner'}</span>
								</label>
								<input
									id="upload-promo-file"
									type="file"
									accept="image/jpeg,image/png,image/webp"
									disabled={uploadingPromo}
									onchange={handlePromoImageFile}
									class="sr-only"
								/>

								{#if settingPromoImage}
									<button
										type="button"
										onclick={() => (settingPromoImage = '')}
										class="motion-micro inline-flex min-h-10 items-center gap-1 rounded-full px-3 py-1.5 text-xs font-bold text-action-destructive hover:bg-status-closed-soft"
									>
										<Trash2 class="h-3.5 w-3.5" />
										<span>Hapus</span>
									</button>
								{/if}
							</div>

							<p class="text-[11px] font-medium text-ink-muted">
								Rasio 16:9 · Rekomendasi 1200×675 px (maks 2 MB)
							</p>

							{#if settingPromoImage}
								<img
									src={resolveMediaUrl(settingPromoImage)}
									alt="Preview banner promo"
									width="320"
									height="180"
									class="aspect-video w-full max-w-56 rounded-xl object-cover shadow-card"
								/>
							{/if}
						</div>

						<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
							<div class="flex flex-col gap-1.5">
								<label for="set-wa" class="block text-xs font-bold text-ink-secondary">
									WhatsApp
								</label>
								<input
									id="set-wa"
									type="text"
									bind:value={settingWa}
									placeholder="6281234567890"
									class="motion-micro h-11 w-full rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm font-semibold text-ink-primary tabular-nums placeholder:text-ink-muted focus:border-action-primary"
								/>
							</div>

							<div class="flex flex-col gap-1.5">
								<label for="set-ig" class="block text-xs font-bold text-ink-secondary">
									Instagram
								</label>
								<input
									id="set-ig"
									type="text"
									bind:value={settingInstagram}
									placeholder="@kopisenja.id"
									class="motion-micro h-11 w-full rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm font-semibold text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
								/>
							</div>
						</div>

						<button
							type="submit"
							disabled={savingPromo || uploadingPromo}
							aria-busy={savingPromo}
							class="motion-micro min-h-12 w-full rounded-full bg-action-primary py-3 text-sm font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98]"
						>
							{savingPromo
								? 'Menyimpan...'
								: promoSaved
									? 'Tersimpan'
									: 'Simpan Promo'}
						</button>
					</form>

					<!-- Profil Kafe -->
					<form
						onsubmit={handleSaveSettings}
						class="space-y-5 rounded-3xl bg-surface-card p-6 shadow-card sm:p-7"
					>
						<h2 class="text-lg font-extrabold tracking-tight text-ink-primary">Profil Kafe</h2>

						<div class="flex items-center gap-3.5">
							<img
								src={resolveMediaUrl(settingLogo, '/images/kopi-senja-logo.svg')}
								alt="Logo kafe"
								width="56"
								height="56"
								class="h-14 w-14 shrink-0 rounded-2xl bg-surface-ink object-cover"
							/>
							<label
								for="upload-logo-file"
								class="motion-micro inline-flex min-h-10 cursor-pointer items-center gap-1.5 rounded-full bg-surface-subtle px-4 py-2 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover"
							>
								<ImagePlus class="h-4 w-4 text-action-accent" />
								<span>{uploadingLogo ? 'Mengunggah...' : 'Ganti Logo'}</span>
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

						<div class="flex flex-col gap-1.5">
							<label for="set-name" class="block text-xs font-bold text-ink-secondary">
								Nama Kafe
							</label>
							<input
								id="set-name"
								type="text"
								bind:value={settingName}
								class="motion-micro h-11 w-full rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm font-semibold text-ink-primary focus:border-action-primary"
							/>
						</div>

						<div class="flex flex-col gap-1.5">
							<label for="set-desc" class="block text-xs font-bold text-ink-secondary">
								Deskripsi
							</label>
							<input
								id="set-desc"
								type="text"
								bind:value={settingDesc}
								class="motion-micro h-11 w-full rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm text-ink-primary focus:border-action-primary"
							/>
						</div>

						<div class="flex flex-col gap-1.5">
							<label for="set-maps" class="block text-xs font-bold text-ink-secondary">
								Google Maps
							</label>
							<input
								id="set-maps"
								type="url"
								bind:value={settingMaps}
								class="motion-micro h-11 w-full rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-xs font-medium text-ink-primary focus:border-action-primary"
							/>
						</div>

						<div class="flex flex-col gap-1.5">
							<label for="set-review" class="block text-xs font-bold text-ink-secondary">
								Link Ulasan
							</label>
							<input
								id="set-review"
								type="url"
								bind:value={settingReview}
								class="motion-micro h-11 w-full rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-xs font-medium text-ink-primary focus:border-action-primary"
							/>
						</div>

						<div class="grid grid-cols-2 gap-3 sm:gap-4">
							<div class="flex flex-col gap-1.5">
								<label for="set-open-time" class="block text-xs font-bold text-ink-secondary">
									Jam Buka
								</label>
								<input
									id="set-open-time"
									type="time"
									required
									bind:value={settingOpenTime}
									class="motion-micro h-11 w-full min-w-0 rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm font-semibold text-ink-primary tabular-nums focus:border-action-primary"
								/>
							</div>

							<div class="flex flex-col gap-1.5">
								<label for="set-close-time" class="block text-xs font-bold text-ink-secondary">
									Jam Tutup
								</label>
								<input
									id="set-close-time"
									type="time"
									required
									bind:value={settingCloseTime}
									class="motion-micro h-11 w-full min-w-0 rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm font-semibold text-ink-primary tabular-nums focus:border-action-primary"
								/>
							</div>
						</div>

						<div class="grid grid-cols-2 gap-3 sm:gap-4">
							<div class="flex flex-col gap-1.5">
								<label for="set-wifi-ssid" class="block text-xs font-bold text-ink-secondary">
									Nama Wi-Fi (SSID)
								</label>
								<input
									id="set-wifi-ssid"
									type="text"
									bind:value={settingWifiSsid}
									placeholder="KopiSenja-Guest"
									class="motion-micro h-11 w-full min-w-0 rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm font-semibold text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
								/>
							</div>

							<div class="flex flex-col gap-1.5">
								<label for="set-wifi-pass" class="block text-xs font-bold text-ink-secondary">
									Password Wi-Fi
								</label>
								<input
									id="set-wifi-pass"
									type="text"
									bind:value={settingWifiPassword}
									placeholder="ngopisore123"
									class="motion-micro h-11 w-full min-w-0 rounded-2xl border border-border-hairline/80 bg-surface-page px-3.5 text-sm font-semibold text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
								/>
							</div>
						</div>

						<label
							class="flex min-h-12 cursor-pointer items-center justify-between gap-3 pt-1"
						>
							<span class="text-xs font-extrabold text-ink-primary">Tutup Sementara</span>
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
									? 'Tersimpan'
									: 'Simpan Profil'}
						</button>
					</form>
				</section>
			{/if}

			<footer class="pt-4 text-center">
				<p class="inline-flex items-center justify-center gap-1.5 text-xs font-semibold text-ink-muted">
					<span>Powered by</span>
					<MejaQrLogo size="xs" />
				</p>
			</footer>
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
