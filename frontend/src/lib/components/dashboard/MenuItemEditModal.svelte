<script lang="ts">
	import { Check, ImagePlus, Plus, X } from '@lucide/svelte';
	import {
		ApiError,
		createOwnerCategory,
		deleteUnusedOwnerMedia,
		extractMediaAssetId,
		resolveMediaUrl,
		updateOwnerMenuItem,
		uploadOwnerImage
	} from '#lib/api/client';
	import type { Category, MenuItem } from '#lib/api/types';
	import SoldOutSwitch from '#lib/components/dashboard/SoldOutSwitch.svelte';
	import Listbox, { type ListboxOption } from '#lib/components/ui/Listbox.svelte';

	interface Props {
		item: MenuItem | null;
		categories: Category[];
		imageChoices: ListboxOption[];
		maxUploadBytes: number;
		onClose: () => void;
		onSaved: (updated: MenuItem) => void;
		onCategoryCreated: (cat: Category) => void;
	}

	let {
		item,
		categories,
		imageChoices,
		maxUploadBytes,
		onClose,
		onSaved,
		onCategoryCreated
	}: Props = $props();

	let name = $state('');
	let price = $state('0');
	let categoryId = $state('');
	let description = $state('');
	let imageUrl = $state('/images/menu/iced-coffee.svg');
	let isBestSeller = $state(false);
	let isSoldOut = $state(false);

	let uploadingImg = $state(false);
	let saving = $state(false);
	let errorMsg = $state('');
	let pendingUploadedIds = $state<string[]>([]);

	// Shortcut tambah kategori cepat di dalam modal
	let showQuickCategory = $state(false);
	let quickCategoryName = $state('');
	let creatingCategory = $state(false);
	let quickCategoryError = $state('');

	let lastLoadedItemId = $state<string | null>(null);

	function cleanupPendingUploads(keepUrl = '') {
		const keepId = keepUrl ? extractMediaAssetId(keepUrl) : '';
		const toDelete = pendingUploadedIds.filter((id) => id && id !== keepId);
		pendingUploadedIds = keepId && pendingUploadedIds.includes(keepId) ? [keepId] : [];
		for (const id of toDelete) {
			void deleteUnusedOwnerMedia(id);
		}
	}

	function handleClose() {
		if (saving) return;
		cleanupPendingUploads('');
		onClose();
	}

	$effect(() => {
		const nextId = item?.id ?? null;
		if (nextId !== lastLoadedItemId) {
			lastLoadedItemId = nextId;
			if (item) {
				name = item.name;
				price = String(item.price);
				categoryId = item.category_id ?? '';
				description = item.description ?? '';
				imageUrl = item.image_url || '/images/menu/iced-coffee.svg';
				isBestSeller = item.is_best_seller;
				isSoldOut = item.is_sold_out;
				errorMsg = '';
				pendingUploadedIds = [];
				showQuickCategory = false;
				quickCategoryName = '';
				quickCategoryError = '';
			}
		}
	});

	let categoryOptions = $derived<ListboxOption[]>([
		{ value: '', label: 'Tanpa kategori' },
		...categories.map((cat) => ({ value: cat.id, label: cat.name }))
	]);

	function handleKeydown(e: KeyboardEvent) {
		if (!item) return;
		if (e.key === 'Escape' && !saving) {
			e.preventDefault();
			handleClose();
		}
	}

	async function handleImageFile(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		if (file.size > maxUploadBytes) {
			errorMsg = 'Ukuran gambar terlalu besar (maks 4 MB). Coba kompres atau pilih file lain ya.';
			input.value = '';
			return;
		}

		errorMsg = '';
		uploadingImg = true;
		try {
			const uploaded = await uploadOwnerImage(file, 'menu');
			const nextUrl = uploaded.url || uploaded.image_url;
			const nextId = uploaded.id || extractMediaAssetId(nextUrl);
			if (nextId) {
				pendingUploadedIds = [...pendingUploadedIds, nextId];
			}
			imageUrl = nextUrl;
			cleanupPendingUploads(nextUrl);
		} catch (err) {
			errorMsg = err instanceof ApiError ? err.message : 'Gagal mengunggah foto menu.';
		} finally {
			uploadingImg = false;
			input.value = '';
		}
	}

	async function handleQuickCreateCategory() {
		const clean = quickCategoryName.trim();
		if (!clean) {
			quickCategoryError = 'Nama kategori belum diisi.';
			return;
		}

		quickCategoryError = '';
		creatingCategory = true;
		try {
			const created = await createOwnerCategory({
				name: clean,
				sort_order: categories.length + 1
			});
			onCategoryCreated(created);
			categoryId = created.id;
			quickCategoryName = '';
			showQuickCategory = false;
		} catch (err) {
			quickCategoryError =
				err instanceof ApiError ? err.message : 'Gagal membuat kategori baru.';
		} finally {
			creatingCategory = false;
		}
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!item) return;

		const cleanName = name.trim();
		const parsedPrice = Number.parseInt(price, 10);
		if (!cleanName) {
			errorMsg = 'Nama menu tidak boleh kosong.';
			return;
		}
		if (Number.isNaN(parsedPrice) || parsedPrice < 0) {
			errorMsg = 'Harga harus berupa angka 0 atau lebih.';
			return;
		}

		errorMsg = '';
		saving = true;
		try {
			const updated = await updateOwnerMenuItem(item.id, {
				name: cleanName,
				price: parsedPrice,
				category_id: categoryId || null,
				description: description.trim(),
				image_url: imageUrl.trim(),
				is_best_seller: isBestSeller,
				is_sold_out: isSoldOut
			});
			cleanupPendingUploads(updated.image_url);
			pendingUploadedIds = [];
			onSaved(updated);
			onClose();
		} catch (err) {
			errorMsg = err instanceof ApiError ? err.message : 'Gagal menyimpan perubahan menu.';
		} finally {
			saving = false;
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if item}
	<div class="fixed inset-0 z-50 flex items-end justify-center sm:items-center sm:p-4">
		<button
			type="button"
			aria-label="Tutup edit menu"
			disabled={saving}
			onclick={handleClose}
			class="fixed inset-0 bg-surface-scrim"
		></button>

		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="edit-menu-title"
			class="animate-sheet-in relative z-10 flex max-h-[90svh] w-full max-w-xl flex-col overflow-hidden rounded-t-3xl bg-surface-card shadow-floating sm:rounded-3xl"
		>
			<div class="flex items-center justify-between gap-3 border-b border-border-hairline px-5 py-4 sm:px-6">
				<h2 id="edit-menu-title" class="text-base font-extrabold tracking-tight text-ink-primary sm:text-lg">
					Edit Menu
				</h2>
				<button
					type="button"
					aria-label="Tutup"
					disabled={saving}
					onclick={handleClose}
					class="motion-micro flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-surface-subtle text-ink-secondary hover:bg-surface-subtle-hover hover:text-ink-primary"
				>
					<X class="h-4 w-4" />
				</button>
			</div>

			<form onsubmit={handleSubmit} class="flex-1 space-y-5 overflow-y-auto px-5 py-5 sm:px-6">
				{#if errorMsg}
					<p
						role="alert"
						class="rounded-2xl bg-status-closed-soft px-4 py-3 text-xs font-semibold text-status-closed-ink"
					>
						{errorMsg}
					</p>
				{/if}

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div class="flex flex-col gap-1.5">
						<label for="edit-menu-name" class="block text-xs font-bold text-ink-secondary">
							Nama Menu *
						</label>
						<input
							id="edit-menu-name"
							type="text"
							required
							maxlength="120"
							bind:value={name}
							placeholder="Kopi Susu Oat"
							class="motion-micro h-11 w-full min-w-0 rounded-2xl border border-border-hairline bg-surface-page px-3.5 text-sm font-semibold text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
						/>
					</div>

					<div class="flex flex-col gap-1.5">
						<label for="edit-menu-price" class="block text-xs font-bold text-ink-secondary">
							Harga *
						</label>
						<input
							id="edit-menu-price"
							type="number"
							min="0"
							step="500"
							required
							bind:value={price}
							class="motion-micro h-11 w-full min-w-0 rounded-2xl border border-border-hairline bg-surface-page px-3.5 text-sm font-semibold text-ink-primary tabular-nums focus:border-action-primary"
						/>
					</div>
				</div>

				<div class="space-y-2">
					<div class="flex items-end justify-between gap-2">
						<div class="min-w-0 flex-1">
							<Listbox
								id="edit-menu-cat"
								label="Kategori"
								options={categoryOptions}
								value={categoryId}
								onChange={(val) => (categoryId = val)}
							/>
						</div>
						<button
							type="button"
							onclick={() => {
								showQuickCategory = !showQuickCategory;
								quickCategoryError = '';
							}}
							class="motion-micro inline-flex h-11 shrink-0 items-center gap-1 rounded-full bg-surface-subtle px-3.5 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover active:scale-[0.97]"
						>
							<Plus class="h-3.5 w-3.5 text-action-accent" />
							<span>Buat baru</span>
						</button>
					</div>

					{#if showQuickCategory}
						<div class="rounded-2xl bg-surface-page p-3">
							<div class="flex gap-2">
								<input
									type="text"
									aria-label="Nama kategori baru"
									maxlength="60"
									bind:value={quickCategoryName}
									placeholder="Contoh: Seasonal"
									onkeydown={(e) => {
										if (e.key === 'Enter') {
											e.preventDefault();
											handleQuickCreateCategory();
										}
										if (e.key === 'Escape') {
											e.preventDefault();
											e.stopPropagation();
											showQuickCategory = false;
										}
									}}
									class="motion-micro h-10 min-w-0 flex-1 rounded-full border border-border-hairline bg-surface-card px-3.5 text-xs font-semibold text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
								/>
								<button
									type="button"
									disabled={creatingCategory}
									onclick={handleQuickCreateCategory}
									class="motion-micro inline-flex h-10 shrink-0 items-center gap-1 rounded-full bg-action-primary px-4 text-xs font-bold text-ink-on-dark hover:bg-action-primary-hover active:scale-[0.97]"
								>
									<Check class="h-3.5 w-3.5" />
									<span>{creatingCategory ? '...' : 'Simpan'}</span>
								</button>
							</div>
							{#if quickCategoryError}
								<p class="mt-1.5 px-1 text-xs font-semibold text-status-closed-ink">
									{quickCategoryError}
								</p>
							{/if}
						</div>
					{/if}
				</div>

				<div class="flex flex-col gap-1.5">
					<label for="edit-menu-desc" class="block text-xs font-bold text-ink-secondary">
						Deskripsi
					</label>
					<textarea
						id="edit-menu-desc"
						rows="2"
						bind:value={description}
						placeholder="Ceritain rasa atau bahan singkatnya"
						class="motion-micro w-full rounded-2xl border border-border-hairline bg-surface-page px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
					></textarea>
				</div>

				<div class="grid grid-cols-1 items-start gap-4 sm:grid-cols-2">
					<Listbox
						id="edit-menu-img-preset"
						label="Ikon Preset"
						options={imageChoices}
						value={imageUrl}
						onChange={(val) => {
							imageUrl = val;
							cleanupPendingUploads(val);
						}}
					/>

					<div class="flex flex-col gap-1.5">
						<span class="block text-xs font-bold text-ink-secondary">Foto Menu</span>
						<div class="flex items-center gap-3">
							<img
								src={resolveMediaUrl(imageUrl, '/images/menu/iced-coffee.svg')}
								alt="Preview foto menu"
								width="44"
								height="44"
								class="h-11 w-11 shrink-0 rounded-xl bg-surface-page object-cover shadow-card"
							/>
							<label
								for="edit-upload-menu-file"
								class="motion-micro inline-flex h-11 cursor-pointer items-center gap-1.5 rounded-full bg-surface-subtle px-4 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover"
							>
								<ImagePlus class="h-4 w-4 text-action-accent" />
								<span>{uploadingImg ? 'Mengunggah...' : 'Ganti Foto'}</span>
							</label>
							<input
								id="edit-upload-menu-file"
								type="file"
								accept="image/jpeg,image/png,image/webp"
								disabled={uploadingImg}
								onchange={handleImageFile}
								class="sr-only"
							/>
						</div>
					</div>
				</div>

				<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl bg-surface-page px-4 py-3.5">
					<label class="inline-flex min-h-10 cursor-pointer items-center gap-2.5 text-xs font-bold text-ink-primary">
						<input
							type="checkbox"
							bind:checked={isBestSeller}
							class="h-5 w-5 rounded border-border-strong accent-action-accent"
						/>
						<span>Best Seller</span>
					</label>

					<div class="flex items-center gap-2.5">
						<span class="text-xs font-bold text-ink-secondary">Stok</span>
						<SoldOutSwitch
							soldOut={isSoldOut}
							itemName={name || item.name}
							onToggle={() => (isSoldOut = !isSoldOut)}
						/>
					</div>
				</div>

				<div class="flex items-center justify-end gap-2.5 pt-1 pb-[env(safe-area-inset-bottom)]">
					<button
						type="button"
						disabled={saving}
						onclick={handleClose}
						class="motion-micro min-h-12 rounded-full bg-surface-subtle px-5 py-3 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover active:scale-[0.98]"
					>
						Batal
					</button>
					<button
						type="submit"
						disabled={saving || uploadingImg}
						aria-busy={saving}
						class="motion-micro min-h-12 flex-1 rounded-full bg-action-primary px-6 py-3 text-sm font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98] sm:flex-none"
					>
						{saving ? 'Menyimpan...' : 'Simpan Perubahan'}
					</button>
				</div>
			</form>
		</div>
	</div>
{/if}
