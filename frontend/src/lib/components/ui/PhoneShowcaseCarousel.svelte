<script lang="ts">
	import {
		ArrowRight,
		Ban,
		CalendarCheck,
		Check,
		ChevronLeft,
		ChevronRight,
		Copy,
		ExternalLink,
		Flame,
		MapPin,
		Search,
		Sparkles,
		Star,
		Wifi,
		X
	} from '@lucide/svelte';

	export interface PhoneShowcaseSlide {
		id: 'scan' | 'search' | 'review' | 'owner' | string;
		stepLabel: string;
		title: string;
		subtitle: string;
		imageSrc?: string;
		imageAlt?: string;
	}

	interface Props {
		slides?: PhoneShowcaseSlide[];
		eyebrow?: string;
		heading?: string;
		ctaHref?: string;
		ctaLabel?: string;
	}

	const defaultSlides: PhoneShowcaseSlide[] = [
		{
			id: 'scan',
			stepLabel: '01',
			title: 'Header & Promo Editorial',
			subtitle: 'Status Buka, tombol Reservasi, chip Wi-Fi salin 1-klik, dan kartu promo hangat.'
		},
		{
			id: 'search',
			stepLabel: '02',
			title: 'Grid Menu Photo-First',
			subtitle: 'Judul editorial, pill kategori, cari instan, dan kartu foto 2 kolom rapi.'
		},
		{
			id: 'review',
			stepLabel: '03',
			title: 'Reservasi & Ulasan Pintar',
			subtitle: 'Tautan reservasi WA/IG serta rating bintang yang mengarah ke tempat yang tepat.'
		},
		{
			id: 'owner',
			stepLabel: '04',
			title: 'Atur Stok dari HP Owner',
			subtitle: 'Geser status Ada atau Habis dalam satu ketukan dari meja kasir.'
		}
	];

	let {
		slides = defaultSlides,
		eyebrow = 'Pratinjau Mobile',
		heading = 'Satu tampilan hangat dari meja tamu sampai HP owner.',
		ctaHref = '/haziqcoffee',
		ctaLabel = 'Buka /haziqcoffee'
	}: Props = $props();

	let activeIndex = $state(0);
	let reducedMotion = $state(false);
	let isDragging = $state(false);
	let dragOffsetPx = $state(0);
	let viewportEl = $state<HTMLDivElement | null>(null);

	let pointerActive = false;
	let startX = 0;

	let safeActive = $derived(
		slides.length > 0 ? Math.min(Math.max(activeIndex, 0), slides.length - 1) : 0
	);
	let currentSlide = $derived(slides[safeActive] ?? defaultSlides[0]);

	function goTo(index: number) {
		if (slides.length === 0) return;
		activeIndex = (index + slides.length) % slides.length;
	}

	function goPrev() {
		goTo(safeActive - 1);
	}

	function goNext() {
		goTo(safeActive + 1);
	}

	function handleKeyDown(e: KeyboardEvent) {
		if (e.key === 'ArrowLeft') {
			e.preventDefault();
			goPrev();
		} else if (e.key === 'ArrowRight') {
			e.preventDefault();
			goNext();
		} else if (e.key === 'Home') {
			e.preventDefault();
			goTo(0);
		} else if (e.key === 'End') {
			e.preventDefault();
			goTo(slides.length - 1);
		}
	}

	$effect(() => {
		if (typeof window === 'undefined') return;
		const mq = window.matchMedia('(prefers-reduced-motion: reduce)');
		reducedMotion = mq.matches;
		const onChange = (ev: MediaQueryListEvent) => {
			reducedMotion = ev.matches;
		};
		mq.addEventListener('change', onChange);
		return () => mq.removeEventListener('change', onChange);
	});

	$effect(() => {
		const el = viewportEl;
		if (!el) return;

		const onPointerDown = (e: PointerEvent) => {
			if (e.button !== 0 && e.pointerType === 'mouse') return;
			pointerActive = true;
			isDragging = false;
			startX = e.clientX;
			dragOffsetPx = 0;
		};

		const onPointerMove = (e: PointerEvent) => {
			if (!pointerActive) return;
			const dx = e.clientX - startX;
			if (!isDragging && Math.abs(dx) > 6) {
				isDragging = true;
				el.setPointerCapture?.(e.pointerId);
			}
			if (isDragging) {
				const atEdge =
					(safeActive === 0 && dx > 0) || (safeActive === slides.length - 1 && dx < 0);
				dragOffsetPx = atEdge ? dx * 0.28 : dx;
			}
		};

		const finishDrag = (e: PointerEvent) => {
			if (!pointerActive) return;
			const wasDragging = isDragging;
			const finalDx = dragOffsetPx;
			pointerActive = false;
			isDragging = false;
			dragOffsetPx = 0;

			if (el.hasPointerCapture?.(e.pointerId)) {
				el.releasePointerCapture(e.pointerId);
			}

			if (wasDragging && Math.abs(finalDx) > 48) {
				if (finalDx < 0 && safeActive < slides.length - 1) {
					goNext();
				} else if (finalDx > 0 && safeActive > 0) {
					goPrev();
				}
			}
		};

		el.addEventListener('pointerdown', onPointerDown);
		el.addEventListener('pointermove', onPointerMove);
		el.addEventListener('pointerup', finishDrag);
		el.addEventListener('pointercancel', finishDrag);

		return () => {
			el.removeEventListener('pointerdown', onPointerDown);
			el.removeEventListener('pointermove', onPointerMove);
			el.removeEventListener('pointerup', finishDrag);
			el.removeEventListener('pointercancel', finishDrag);
		};
	});

	let trackStyle = $derived(
		`transform: translate3d(calc(${-safeActive * 100}% + ${dragOffsetPx}px), 0, 0); transition: ${
			isDragging || reducedMotion
				? 'none'
				: 'transform var(--duration-moderate) var(--ease-out)'
		};`
	);

	const miniMenu = [
		{
			name: 'Es Kopi Senja',
			price: 'Rp24.000',
			img: '/images/menu/iced-coffee.svg',
			best: true,
			soldOut: false
		},
		{
			name: 'Matcha Latte',
			price: 'Rp32.000',
			img: '/images/menu/matcha.svg',
			best: false,
			soldOut: false
		},
		{
			name: 'Croissant',
			price: 'Rp26.000',
			img: '/images/menu/croissant.svg',
			best: false,
			soldOut: true
		},
		{
			name: 'Dark Choco',
			price: 'Rp28.000',
			img: '/images/menu/chocolate.svg',
			best: false,
			soldOut: false
		}
	];

	const ownerRows = [
		{ name: 'Es Kopi Senja', price: 'Rp24.000', soldOut: false },
		{ name: 'Matcha Oat Latte', price: 'Rp32.000', soldOut: false },
		{ name: 'Butter Croissant', price: 'Rp26.000', soldOut: true }
	];
</script>

<div
	role="region"
	aria-roledescription="carousel"
	aria-label="Showcase tampilan mobile MejaQR"
	class="grid grid-cols-1 items-center gap-10 lg:grid-cols-[1.05fr_0.95fr] lg:gap-16"
>
	<!-- Kiri (Desktop): Header + 4 Interactive Steps -->
	<div class="order-1 lg:order-1">
		<p class="text-xs font-extrabold uppercase tracking-wider text-action-primary">
			{eyebrow}
		</p>
		<h2 class="mt-3 text-3xl font-extrabold leading-[1.12] tracking-tight text-ink-primary sm:text-4xl">
			{heading}
		</h2>

		<div
			role="tablist"
			aria-label="Pilih slide pratinjau"
			class="mt-8 hidden space-y-2.5 lg:block"
		>
			{#each slides as slide, idx (slide.id)}
				{@const selected = idx === safeActive}
				<button
					id={`showcase-tab-${slide.id}`}
					type="button"
					role="tab"
					aria-selected={selected}
					aria-controls={`showcase-panel-${slide.id}`}
					tabindex={selected ? 0 : -1}
					onclick={() => goTo(idx)}
					onkeydown={handleKeyDown}
					class={`motion-base flex w-full cursor-pointer items-start gap-4 rounded-2xl p-4 text-left ${
						selected
							? 'bg-surface-featured shadow-card'
							: 'bg-transparent hover:bg-surface-subtle/60'
					}`}
				>
					<span
						class={`font-mono-token mt-0.5 inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-xs font-extrabold tabular-nums ${
							selected
								? 'bg-action-primary text-ink-on-dark'
								: 'bg-surface-subtle text-ink-secondary'
						}`}
					>
						{slide.stepLabel}
					</span>
					<div class="min-w-0 flex-1">
						<p
							class={`text-sm font-extrabold tracking-tight ${
								selected ? 'text-ink-primary' : 'text-ink-secondary'
							}`}
						>
							{slide.title}
						</p>
						<p class="mt-1 max-w-[46ch] text-xs leading-relaxed text-ink-secondary">
							{slide.subtitle}
						</p>
					</div>
				</button>
			{/each}
		</div>

		{#if ctaHref && ctaLabel}
			<a
				href={ctaHref}
				class="motion-micro mt-7 hidden min-h-11 items-center gap-2 rounded-full bg-surface-card px-6 py-2.5 text-sm font-extrabold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98] lg:inline-flex"
			>
				<span>{ctaLabel}</span>
				<ArrowRight class="h-4 w-4 text-action-primary" />
			</a>
		{/if}
	</div>

	<!-- Kanan (Desktop) / Tengah (Mobile): Frame HP + Kontrol Carousel -->
	<div class="order-2 flex flex-col items-center lg:order-2">
		<!-- Minimalist Tactile Espresso Phone Bezel (~9:19) -->
		<div class="relative mx-auto aspect-[9/19] w-full max-w-[18.5rem] rounded-[2.5rem] bg-surface-ink p-2.5 shadow-floating sm:max-w-[19.5rem]">
			<!-- Inner Screen Viewport -->
			<div
				bind:this={viewportEl}
				class={`relative h-full w-full overflow-hidden rounded-[2rem] bg-surface-page select-none ${
					isDragging ? 'cursor-grabbing' : 'cursor-grab'
				}`}
				style="touch-action: pan-y;"
			>
				<!-- Dynamic Island -->
				<div
					aria-hidden="true"
					class="pointer-events-none absolute top-2.5 left-1/2 z-20 flex h-5 w-20 -translate-x-1/2 items-center justify-end rounded-full bg-surface-ink px-2"
				>
					<span class="h-2 w-2 rounded-full bg-surface-ink-hover"></span>
				</div>

				<!-- Sliding Track -->
				<div class="flex h-full w-full" style={trackStyle}>
					{#each slides as slide, idx (slide.id)}
						<div
							id={`showcase-panel-${slide.id}`}
							role="tabpanel"
							aria-labelledby={`showcase-tab-${slide.id}`}
							aria-hidden={idx !== safeActive}
							class="flex h-full w-full shrink-0 flex-col"
						>
							{#if slide.imageSrc}
								<img
									src={slide.imageSrc}
									alt={slide.imageAlt ?? slide.title}
									draggable="false"
									class="h-full w-full object-cover"
								/>
							{:else if slide.id === 'scan'}
								<!-- Slide 1: Header & Promo Editorial -->
								<div class="flex h-full flex-col bg-surface-page px-3.5 pt-10 pb-3.5">
									<!-- Top Editorial Bar -->
									<div class="flex items-center justify-between gap-2 border-b border-border-hairline/80 pb-2.5">
										<div class="flex min-w-0 items-center gap-1.5">
											<span class="inline-flex shrink-0 items-center rounded-full bg-status-open-soft px-2 py-0.5 text-[10px] font-bold text-status-open-ink">
												Buka
											</span>
											<span class="truncate text-[10px] font-semibold text-ink-secondary tabular-nums">
												08:00 - 22:00
											</span>
										</div>

										<span class="inline-flex shrink-0 items-center gap-1 rounded-full bg-action-primary px-2.5 py-1 text-[10px] font-extrabold text-ink-on-dark shadow-card">
											<CalendarCheck class="h-2.5 w-2.5" />
											<span>Reservasi</span>
										</span>
									</div>

									<!-- Brand Identity -->
									<div class="mt-3.5 flex items-center gap-2.5">
										<img
											src="/images/kopi-senja-logo.svg"
											alt="Logo Kopi Senja"
											width="44"
											height="44"
											draggable="false"
											class="h-11 w-11 shrink-0 rounded-xl bg-surface-ink object-cover shadow-card"
										/>
										<div class="min-w-0">
											<p class="truncate text-lg font-extrabold leading-tight tracking-tight text-ink-primary">
												Kopi Senja
											</p>
											<p class="mt-0.5 truncate text-[10px] text-ink-secondary">
												Seduh hangat setiap hari
											</p>
										</div>
									</div>

									<!-- Quiet Meta + Wi-Fi 1-klik Chip -->
									<div class="mt-3 flex flex-wrap items-center gap-1.5">
										<span class="inline-flex items-center gap-1 rounded-full bg-surface-featured px-2.5 py-1 text-[10px] font-bold text-ink-primary tabular-nums">
											<Star class="h-2.5 w-2.5 fill-star-filled text-star-filled" />
											<span>4.9</span>
										</span>
										<span class="inline-flex items-center gap-1 rounded-full bg-surface-card px-2.5 py-1 text-[10px] font-bold text-ink-primary shadow-card">
											<MapPin class="h-2.5 w-2.5 text-action-destructive" />
											<span>Maps</span>
										</span>
										<div class="inline-flex min-w-0 items-center gap-1.5 rounded-full bg-surface-featured px-2.5 py-0.5 text-[10px] text-ink-primary">
											<Wifi class="h-2.5 w-2.5 shrink-0 text-action-primary" />
											<span class="truncate font-bold">KopiSenja</span>
											<span class="inline-flex shrink-0 items-center gap-0.5 rounded-full bg-surface-card px-1.5 py-0.5 text-[9px] font-bold shadow-card">
												<Copy class="h-2 w-2" />
												<span>Salin</span>
											</span>
										</div>
									</div>

									<!-- Editorial Hero Promo Split -->
									<div class="bg-latte-panel mt-3.5 flex flex-1 flex-col overflow-hidden rounded-2xl shadow-card">
										<div class="p-3.5">
											<span class="inline-flex items-center gap-1 rounded-full bg-surface-card px-2 py-0.5 text-[9px] font-extrabold text-action-primary shadow-card">
												<Sparkles class="h-2.5 w-2.5" />
												<span>Promo Hari Ini</span>
											</span>
											<p class="mt-2 text-base font-extrabold leading-tight tracking-tight text-ink-primary">
												Buy 1 Get 1 Es Kopi
											</p>
											<p class="mt-1 text-[10px] leading-relaxed text-ink-secondary">
												Senin sampai Jumat, jam 14.00 sampai 17.00.
											</p>
										</div>

										<div class="mt-auto overflow-hidden bg-surface-subtle">
											<img
												src="/images/menu/iced-coffee.svg"
												alt="Promo Es Kopi"
												width="240"
												height="140"
												draggable="false"
												class="h-32 w-full object-cover"
											/>
										</div>
									</div>
								</div>
							{:else if slide.id === 'search'}
								<!-- Slide 2: Grid Menu Photo-First -->
								<div class="flex h-full flex-col bg-surface-page px-3.5 pt-10 pb-3.5">
									<!-- Category Pills -->
									<div class="flex gap-1.5 overflow-hidden border-b border-border-hairline/70 pb-2.5">
										<span class="shrink-0 rounded-full bg-action-primary px-2.5 py-1 text-[10px] font-bold text-ink-on-dark">
											Semua
										</span>
										<span class="inline-flex shrink-0 items-center gap-0.5 rounded-full bg-surface-featured px-2.5 py-1 text-[10px] font-bold text-action-accent-ink">
											<Flame class="h-2.5 w-2.5 text-action-accent" />
											<span>Best</span>
										</span>
										<span class="shrink-0 rounded-full bg-surface-featured px-2.5 py-1 text-[10px] font-bold text-ink-secondary">
											Kopi
										</span>
									</div>

									<!-- Editorial Heading -->
									<div class="mt-3 flex items-baseline justify-between gap-2">
										<p class="text-base font-extrabold leading-tight tracking-tight text-ink-primary">
											Menu{' '}
											<span class="font-serif font-normal italic text-ink-secondary">
												pilihan kami
											</span>
										</p>
										<span class="text-[10px] font-semibold text-ink-muted tabular-nums">
											4 item
										</span>
									</div>

									<!-- Compact Search Bar -->
									<div class="mt-2 flex h-8 items-center justify-between gap-2 rounded-full border border-border-hairline bg-surface-card px-3 text-[10px] shadow-card">
										<span class="inline-flex min-w-0 items-center gap-1.5 text-ink-muted">
											<Search class="h-3 w-3 shrink-0" />
											<span class="truncate font-medium">Cari menu...</span>
										</span>
										<X class="h-3 w-3 shrink-0 text-ink-muted" />
									</div>

									<!-- 2-Column Photo-First Vertical Grid -->
									<div class="mt-3 grid flex-1 grid-cols-2 gap-2">
										{#each miniMenu as item (item.name)}
											<div
												class={`flex flex-col rounded-xl p-1.5 ${
													item.soldOut
														? 'bg-surface-soldout/80'
														: item.best
															? 'bg-surface-featured shadow-card'
															: 'bg-surface-featured/75'
												}`}
											>
												<div class="relative aspect-square w-full overflow-hidden rounded-lg bg-surface-card">
													<img
														src={item.img}
														alt={item.name}
														width="120"
														height="120"
														draggable="false"
														class={`h-full w-full object-cover ${
															item.soldOut ? 'opacity-45 grayscale' : ''
														}`}
													/>
													{#if item.soldOut}
														<span class="absolute top-1 left-1 inline-flex items-center gap-0.5 rounded-full bg-status-closed-soft px-1.5 py-0.5 text-[8px] font-bold text-status-closed-ink shadow-card">
															<Ban class="h-2 w-2" />
															<span>Habis</span>
														</span>
													{:else if item.best}
														<span class="absolute top-1 left-1 inline-flex items-center gap-0.5 rounded-full bg-surface-card/95 px-1.5 py-0.5 text-[8px] font-bold text-action-accent-ink shadow-card">
															<Flame class="h-2 w-2 text-action-accent" />
															<span>Best</span>
														</span>
													{/if}
												</div>

												<div class="flex flex-1 flex-col px-0.5 pt-1.5 text-left">
													<p
														class={`truncate text-[10px] font-extrabold leading-tight ${
															item.soldOut ? 'text-ink-muted' : 'text-ink-primary'
														}`}
													>
														{item.name}
													</p>
													<p
														class={`mt-auto pt-0.5 text-[10px] font-extrabold tabular-nums ${
															item.soldOut ? 'text-ink-muted' : 'text-ink-primary'
														}`}
													>
														{item.price}
													</p>
												</div>
											</div>
										{/each}
									</div>
								</div>
							{:else if slide.id === 'review'}
								<!-- Slide 3: Reservasi & Ulasan Pintar -->
								<div class="flex h-full flex-col justify-between bg-surface-page px-4 pt-11 pb-5">
									<div class="space-y-4">
										<div class="rounded-2xl bg-surface-card p-3.5 shadow-card">
											<p class="text-[11px] font-bold text-ink-muted">Akses cepat</p>
											<div class="mt-2.5 flex flex-wrap gap-1.5">
												<span class="inline-flex items-center gap-1 rounded-full bg-action-primary px-3 py-1.5 text-[11px] font-extrabold text-ink-on-dark">
													<CalendarCheck class="h-3 w-3" />
													<span>Reservasi</span>
												</span>
												<span class="inline-flex items-center gap-1 rounded-full bg-surface-subtle px-3 py-1.5 text-[11px] font-bold text-ink-primary">
													<MapPin class="h-3 w-3 text-action-destructive" />
													<span>Maps</span>
												</span>
												<span class="inline-flex items-center rounded-full bg-surface-subtle px-3 py-1.5 text-[11px] font-bold text-ink-primary">
													Instagram
												</span>
											</div>
										</div>

										<div class="rounded-2xl bg-surface-card p-4 shadow-card">
											<p class="text-sm font-extrabold text-ink-primary">
												Gimana mampirnya hari ini?
											</p>
											<p class="mt-1 text-[11px] text-ink-secondary">
												Ketuk bintangnya, nggak sampai 10 detik.
											</p>

											<div class="mt-3.5 flex items-center justify-between gap-1">
												{#each [1, 2, 3, 4, 5] as star (star)}
													<span class="flex h-9 w-9 items-center justify-center rounded-full bg-surface-featured">
														<Star class="h-4.5 w-4.5 fill-star-filled text-star-filled" />
													</span>
												{/each}
											</div>

											<div class="mt-4 rounded-2xl bg-status-open-soft p-3">
												<p class="text-[11px] font-bold text-status-open-ink">
													Makasih buat 5 bintangnya!
												</p>
												<div class="mt-2.5 flex items-center justify-center gap-1.5 rounded-full bg-action-whatsapp py-2 text-[11px] font-extrabold text-ink-on-dark">
													<span>Ulas di Google Maps</span>
													<ExternalLink class="h-3 w-3" />
												</div>
											</div>
										</div>
									</div>

									<p class="text-center text-[10px] font-semibold text-ink-muted">
										Rating 1 sampai 3 masuk privat ke owner
									</p>
								</div>
							{:else if slide.id === 'owner'}
								<!-- Slide 4: Atur Stok dari HP Owner -->
								<div class="flex h-full flex-col justify-between bg-surface-page px-4 pt-11 pb-4">
									<div class="space-y-3.5">
										<div class="flex items-center justify-between gap-2">
											<p class="truncate text-base font-extrabold tracking-tight text-ink-primary">
												Kopi Senja
											</p>
											<span class="shrink-0 rounded-full bg-status-open-soft px-2.5 py-0.5 text-[10px] font-bold text-status-open-ink">
												Buka
											</span>
										</div>

										<div class="flex items-center justify-between rounded-2xl bg-surface-featured px-4 py-3">
											<div class="flex items-baseline gap-1.5">
												<span class="text-2xl font-extrabold leading-none text-ink-primary tabular-nums">
													11
												</span>
												<span class="text-[11px] font-bold text-ink-secondary">Ready</span>
											</div>
											<span class="rounded-full bg-status-closed-soft px-2.5 py-0.5 text-[10px] font-bold text-status-closed-ink tabular-nums">
												1 Habis
											</span>
										</div>

										<div class="divide-y divide-border-hairline overflow-hidden rounded-2xl bg-surface-card shadow-card">
											{#each ownerRows as row (row.name)}
												<div
													class={`flex items-center justify-between gap-2 px-3 py-3 ${
														row.soldOut ? 'bg-surface-soldout/70' : ''
													}`}
												>
													<div class="min-w-0">
														<p
															class={`truncate text-[11px] font-bold ${
																row.soldOut ? 'text-status-closed-ink' : 'text-ink-primary'
															}`}
														>
															{row.name}
														</p>
														<p class="text-[10px] font-medium text-ink-secondary tabular-nums">
															{row.price}
														</p>
													</div>

													<!-- Mini Ada/Habis pill -->
													<span
														class={`inline-flex h-6 w-14 shrink-0 items-center rounded-full p-0.5 text-[9px] font-extrabold uppercase text-ink-on-dark ${
															row.soldOut
																? 'justify-end bg-status-closed-bg'
																: 'justify-start bg-status-open-bg'
														}`}
													>
														<span class="flex h-5 w-5 items-center justify-center rounded-full bg-surface-card">
															{#if row.soldOut}
																<Ban class="h-2.5 w-2.5 text-status-closed-bg" />
															{:else}
																<Check class="h-2.5 w-2.5 text-status-open-bg" />
															{/if}
														</span>
													</span>
												</div>
											{/each}
										</div>
									</div>

									<!-- Subtle Meniscus Bar Hint -->
									<div class="mx-auto mt-3 flex w-full items-center justify-around rounded-full bg-surface-card px-3 py-2.5 shadow-card">
										<span class="rounded-full bg-action-primary px-3 py-1 text-[10px] font-extrabold text-ink-on-dark">
											Stok
										</span>
										<span class="text-[10px] font-semibold text-ink-muted">QR</span>
										<span class="text-[10px] font-semibold text-ink-muted">Ulasan</span>
										<span class="text-[10px] font-semibold text-ink-muted">Atur</span>
									</div>
								</div>
							{/if}
						</div>
					{/each}
				</div>
			</div>
		</div>

		<!-- Prev / Dots / Next Controls -->
		<div class="mt-6 flex items-center justify-center gap-3">
			<button
				type="button"
				aria-label="Slide sebelumnya"
				onclick={goPrev}
				class="motion-micro flex h-10 w-10 items-center justify-center rounded-full bg-surface-card text-ink-primary shadow-card hover:bg-surface-subtle active:scale-95"
			>
				<ChevronLeft class="h-4 w-4" />
			</button>

			<div role="group" aria-label="Indikator slide" class="flex items-center gap-2">
				{#each slides as slide, idx (slide.id)}
					<button
						type="button"
						aria-label={`Buka slide ${idx + 1}: ${slide.title}`}
						aria-current={idx === safeActive ? 'true' : undefined}
						onclick={() => goTo(idx)}
						class={`motion-base h-2.5 cursor-pointer rounded-full ${
							idx === safeActive
								? 'w-7 bg-action-primary'
								: 'w-2.5 bg-border-strong hover:bg-ink-muted'
						}`}
					></button>
				{/each}
			</div>

			<button
				type="button"
				aria-label="Slide berikutnya"
				onclick={goNext}
				class="motion-micro flex h-10 w-10 items-center justify-center rounded-full bg-surface-card text-ink-primary shadow-card hover:bg-surface-subtle active:scale-95"
			>
				<ChevronRight class="h-4 w-4" />
			</button>
		</div>

		<!-- Mobile Slide Caption + CTA -->
		<div class="mt-4 max-w-xs text-center lg:hidden" aria-live="polite">
			<p class="text-sm font-extrabold text-ink-primary">{currentSlide.title}</p>
			<p class="mt-1 text-xs leading-relaxed text-ink-secondary">{currentSlide.subtitle}</p>

			{#if ctaHref && ctaLabel}
				<a
					href={ctaHref}
					class="motion-micro mt-5 inline-flex min-h-11 items-center gap-2 rounded-full bg-surface-card px-5 py-2.5 text-xs font-extrabold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98]"
				>
					<span>{ctaLabel}</span>
					<ArrowRight class="h-3.5 w-3.5 text-action-primary" />
				</a>
			{/if}
		</div>
	</div>
</div>
