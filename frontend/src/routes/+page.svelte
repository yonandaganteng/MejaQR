<script lang="ts">
	import {
		ArrowRight,
		CheckCircle2,
		QrCode,
		Smartphone,
		ToggleRight,
		Zap
	} from '@lucide/svelte';
	import SoldOutSwitch from '#lib/components/dashboard/SoldOutSwitch.svelte';
	import FeatureCardDeal from '#lib/components/ui/FeatureCardDeal.svelte';
	import HeroCafeStage from '#lib/components/ui/HeroCafeStage.svelte';
	import MejaQrLogo from '#lib/components/ui/MejaQrLogo.svelte';
	import PhoneShowcaseCarousel from '#lib/components/ui/PhoneShowcaseCarousel.svelte';

	let demoSoldOut = $state(false);
	let scrollY = $state(0);
	let reducedMotion = $state(false);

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

	let navFadeT = $derived(Math.min(1, Math.max(0, scrollY / 140)));
	let navOpacity = $derived(1 - navFadeT);
	let navOffsetRem = $derived(reducedMotion ? 0 : -navFadeT * 0.75);
	let navHidden = $derived(navOpacity <= 0.05);
	let navStyle = $derived(
		`opacity: ${navOpacity.toFixed(3)}; transform: translate3d(0, ${navOffsetRem.toFixed(3)}rem, 0); transition: ${
			reducedMotion
				? 'none'
				: 'opacity var(--duration-fast) var(--ease-out), transform var(--duration-fast) var(--ease-out)'
		};`
	);

	const cafeMarks = [
		'Kopi Senja',
		'Ruang Seduh',
		'Kedai Sore',
		'Toko Kopi Pagi',
		'Halaman Barat'
	];
</script>

<svelte:window bind:scrollY={scrollY} />

<svelte:head>
	<title>MejaQR · Menu Digital QR untuk Kafe Lokal</title>
	<meta
		name="description"
		content="Katalog menu digital QR yang ringan untuk kafe lokal. Tanpa aplikasi, tanpa login pelanggan, stok habis tinggal geser dari HP."
	/>
</svelte:head>

<div class="min-h-screen overflow-x-clip bg-surface-page text-ink-primary">
	<a
		href="#main-content"
		class="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:rounded-full focus:bg-action-primary focus:px-4 focus:py-2 focus:text-sm focus:font-bold focus:text-ink-on-dark"
	>
		Lewati ke konten
	</a>

	<!-- Transparent Fade-Out Navbar -->
	<header
		aria-hidden={navHidden ? 'true' : undefined}
		inert={navHidden}
		class={`fixed inset-x-0 top-0 z-50 border-b-0 bg-transparent shadow-none ${
			navHidden ? 'pointer-events-none' : ''
		}`}
		style={navStyle}
	>
		<div class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 md:px-6 lg:px-8">
			<a href="/" class="inline-flex shrink-0 items-center gap-2.5">
				<MejaQrLogo size="sm" onDark={true} showWordmark={false} />
				<span class="text-base font-extrabold tracking-tight text-ink-on-dark">
					MejaQR<span class="text-hero-accent">.</span>
				</span>
			</a>

			<nav aria-label="Navigasi halaman" class="flex items-center gap-4 sm:gap-6 lg:gap-7">
				<a href="#fitur" class="motion-micro hidden text-sm font-semibold text-hero-ink-muted hover:text-ink-on-dark md:inline">
					Fitur
				</a>
				<a href="#pratinjau" class="motion-micro hidden text-sm font-semibold text-hero-ink-muted hover:text-ink-on-dark md:inline">
					Preview
				</a>
				<a href="/haziqcoffee" class="motion-micro hidden text-sm font-semibold text-hero-ink-muted hover:text-ink-on-dark sm:inline">
					Contoh Menu
				</a>
				<a
					href="/login"
					class="motion-micro inline-flex min-h-10 items-center justify-center rounded-full border border-hero-border bg-hero-surface px-5 py-2 text-xs font-extrabold text-ink-on-dark hover:border-hero-accent hover:text-hero-accent active:scale-[0.97]"
				>
					Masuk
				</a>
			</nav>
		</div>
	</header>

	<main id="main-content">
		<!-- Dark Roasted Espresso Split Hero -->
		<section
			aria-label="Pengantar MejaQR"
			class="hero-grain relative overflow-hidden bg-hero-bg text-ink-on-dark"
		>
			<div class="mx-auto max-w-6xl px-4 pt-24 pb-16 md:px-6 md:pt-28 lg:px-8 lg:pt-28 lg:pb-24">
				<div class="grid grid-cols-1 items-center gap-10 lg:grid-cols-[0.42fr_0.58fr] lg:gap-12">
					<!-- Kolom Kiri (~42%) -->
					<div class="min-w-0">
						<p class="font-mono-token inline-flex items-center gap-2.5 text-[11px] font-bold uppercase tracking-[0.14em] text-hero-ink-muted">
							<span aria-hidden="true" class="inline-block h-px w-6 bg-hero-accent"></span>
							<span>Menu digital untuk kafe lokal</span>
						</p>

						<h1 class="mt-6 text-5xl font-bold leading-[0.98] tracking-tight text-ink-on-dark sm:text-6xl lg:text-[4.25rem]">
							<span class="block">Sajikan</span>
							<span class="block">Menu Lebih</span>
							<span class="block text-hero-accent">Tanpa Ribet.</span>
						</h1>

						<p class="mt-6 max-w-[42ch] text-base leading-relaxed text-hero-ink-muted">
							Ganti buku menu kertas jadi katalog QR yang hangat, cepat dibuka di HP, dan stoknya bisa diubah 1-klik dari kasir.
						</p>

						<div class="mt-8 flex flex-col gap-3 sm:flex-row sm:items-center">
							<a
								href="/login"
								class="motion-micro inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-hero-accent px-7 py-3 text-sm font-extrabold text-hero-bg shadow-raised hover:bg-hero-accent-hover active:scale-[0.98] sm:w-auto"
							>
								<span>Buat Menu Gratis</span>
								<ArrowRight class="h-4 w-4" />
							</a>

							<a
								href="/haziqcoffee"
								class="motion-micro inline-flex min-h-12 w-full items-center justify-center rounded-full border border-hero-border px-6 py-3 text-sm font-bold text-ink-on-dark hover:border-hero-accent/70 hover:bg-hero-surface active:scale-[0.98] sm:w-auto"
							>
								Lihat Contoh Menu
							</a>
						</div>

						<div class="mt-8 flex flex-wrap items-center gap-x-5 gap-y-2.5 text-xs font-medium text-hero-ink-muted">
							<span class="inline-flex items-center gap-1.5">
								<Smartphone class="h-3.5 w-3.5 text-hero-accent" />
								<span>Tanpa install aplikasi</span>
							</span>
							<span class="inline-flex items-center gap-1.5">
								<ToggleRight class="h-3.5 w-3.5 text-hero-accent" />
								<span>Update stok instan</span>
							</span>
							<span class="inline-flex items-center gap-1.5">
								<QrCode class="h-3.5 w-3.5 text-hero-accent" />
								<span>QR sekali cetak</span>
							</span>
						</div>
					</div>

					<!-- Kolom Kanan (~58%): Interactive Cafe Stage -->
					<div class="min-w-0">
						<HeroCafeStage />
					</div>
				</div>

				<!-- Local Cafe Placeholders -->
				<div class="mt-14 border-t border-hero-border pt-7 lg:mt-18">
					<div class="flex flex-col items-center justify-between gap-4 sm:flex-row">
						<p class="font-mono-token text-[11px] uppercase tracking-[0.12em] text-hero-ink-muted/80">
							Dirancang untuk kafe & kedai kopi lokal
						</p>
						<div class="flex flex-wrap items-center justify-center gap-x-7 gap-y-2 sm:justify-end">
							{#each cafeMarks as mark (mark)}
								<span class="text-xs font-bold tracking-tight text-hero-ink-muted/90 sm:text-sm">
									{mark}
								</span>
							{/each}
						</div>
					</div>
				</div>
			</div>

			<!-- Smooth Fade Transition back to Cream Landing Page -->
			<div aria-hidden="true" class="hero-fade-to-page pointer-events-none h-16 w-full sm:h-20"></div>
		</section>

		<!-- Value Proposition -->
		<section id="tentang" aria-label="Apa itu MejaQR" class="mx-auto max-w-6xl px-4 py-16 md:px-6 lg:px-8 lg:py-24">
			<div class="max-w-3xl">
				<p class="text-xs font-extrabold uppercase tracking-wider text-action-primary">
					Apa itu MejaQR?
				</p>
				<h2 class="mt-4 text-3xl font-extrabold leading-[1.12] tracking-tight text-ink-primary sm:text-4xl">
					Stop kirim PDF buram atau suruh tamu zoom Instagram.
				</h2>
				<p class="mt-5 max-w-[65ch] text-base leading-relaxed text-ink-secondary sm:text-lg">
					Cukup satu tautan ringan dan satu QR siap cetak. Tamu tinggal arahkan kamera HP ke meja atau bio Instagram, langsung lihat menu, harga terbaru, promo hari ini, serta status buka tutup kafe kamu.
				</p>
			</div>
		</section>

		<!-- Highlight Performa & Kecepatan -->
		<section id="kecepatan" aria-label="Kecepatan dan kemudahan" class="mx-auto max-w-6xl px-4 py-8 md:px-6 lg:px-8 lg:py-12">
			<div class="grid grid-cols-1 gap-10 rounded-3xl bg-surface-featured p-6 shadow-card sm:p-10 lg:grid-cols-[1.1fr_1fr] lg:items-center lg:gap-14 lg:p-14">
				<div>
					<p class="inline-flex items-center gap-1.5 text-xs font-extrabold uppercase tracking-wider text-action-primary">
						<Zap class="h-3.5 w-3.5" />
						<span>Cepat & ringan</span>
					</p>
					<h2 class="mt-4 text-3xl font-extrabold leading-[1.12] tracking-tight text-ink-primary sm:text-4xl">
						Kebuka instan di HP, update stok 1 klik.
					</h2>
					<p class="mt-4 max-w-[58ch] text-sm leading-relaxed text-ink-secondary sm:text-base">
						Halaman katalog dikemas ringan supaya tamu tidak menunggu meski sinyal kafe lagi penuh. Dari sisi kasir, status menu habis bisa diubah dalam hitungan detik.
					</p>

					<ul class="mt-6 space-y-2.5 text-sm font-semibold text-ink-primary">
						<li class="flex items-center gap-2.5">
							<CheckCircle2 class="h-4 w-4 shrink-0 text-status-open-bg" />
							<span>Foto otomatis dikompresi ke WebP</span>
						</li>
						<li class="flex items-center gap-2.5">
							<CheckCircle2 class="h-4 w-4 shrink-0 text-status-open-bg" />
							<span>Tanpa download file besar di HP tamu</span>
						</li>
					</ul>
				</div>

				<div class="space-y-5">
					<!-- Clean Performance Bars -->
					<div class="space-y-4 rounded-3xl bg-surface-card p-6 shadow-card">
						<p class="text-xs font-bold uppercase tracking-wider text-ink-muted">
							Pengalaman buka menu
						</p>

						<div class="space-y-2">
							<div class="flex items-baseline justify-between gap-2 text-xs font-bold">
								<span class="text-ink-primary">MejaQR</span>
								<span class="text-action-primary">Ringan & tajam</span>
							</div>
							<div class="h-3 w-full overflow-hidden rounded-full bg-surface-subtle">
								<div class="h-full w-full rounded-full bg-action-primary"></div>
							</div>
						</div>

						<div class="space-y-2">
							<div class="flex items-baseline justify-between gap-2 text-xs font-semibold">
								<span class="text-ink-secondary">PDF / Foto IG</span>
								<span class="text-ink-muted">Berat & susah di-zoom</span>
							</div>
							<div class="h-3 w-full overflow-hidden rounded-full bg-surface-subtle">
								<div class="h-full w-2/5 rounded-full bg-border-strong"></div>
							</div>
						</div>
					</div>

					<!-- Interactive 1-Click Stock Switch Demo -->
					<div class="flex items-center justify-between gap-4 rounded-3xl bg-surface-card p-5 shadow-card">
						<div class="min-w-0">
							<p class="truncate text-sm font-extrabold text-ink-primary">Es Kopi Senja</p>
							<p class="mt-0.5 text-xs text-ink-secondary">
								{demoSoldOut ? 'Ditandai habis di menu tamu' : 'Coba geser statusnya'}
							</p>
						</div>

						<SoldOutSwitch
							soldOut={demoSoldOut}
							itemName="Es Kopi Senja"
							onToggle={() => (demoSoldOut = !demoSoldOut)}
						/>
					</div>
				</div>
			</div>
		</section>

		<!-- Fitur Utama Owner (Scroll-Driven Card Deal) -->
		<FeatureCardDeal id="fitur" />

		<!-- Preview Tampilan / Phone Showcase Carousel -->
		<section id="pratinjau" aria-label="Pratinjau tampilan mobile MejaQR" class="mx-auto max-w-6xl px-4 py-12 md:px-6 lg:px-8 lg:py-20">
			<PhoneShowcaseCarousel
				eyebrow="Pratinjau Mobile"
				heading="Hangat dilihat, nyaman dipindai dari meja tamu sampai HP owner."
				ctaHref="/haziqcoffee"
				ctaLabel="Buka /haziqcoffee"
			/>
		</section>

		<!-- Final CTA -->
		<section aria-label="Mulai pakai MejaQR" class="mx-auto max-w-6xl px-4 pt-12 pb-20 md:px-6 lg:px-8 lg:pt-16 lg:pb-28">
			<div class="bg-latte-panel rounded-3xl px-6 py-14 text-center shadow-card sm:px-10 lg:py-20">
				<h2 class="mx-auto max-w-xl text-3xl font-extrabold leading-tight tracking-tight text-ink-primary sm:text-4xl">
					Mulai pakai MejaQR hari ini.
				</h2>
				<p class="mx-auto mt-4 max-w-[46ch] text-sm leading-relaxed text-ink-secondary sm:text-base">
					Daftar sebentar, masukkan menu andalanmu, lalu pasang QR-nya di meja kafe.
				</p>

				<div class="mt-8 flex flex-col items-center justify-center gap-3 sm:flex-row">
					<a
						href="/login"
						class="motion-micro inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-action-primary px-8 py-3 text-sm font-extrabold text-ink-on-dark shadow-raised hover:bg-action-primary-hover active:scale-[0.98] sm:w-auto"
					>
						<span>Masuk & Buat Menu</span>
						<ArrowRight class="h-4 w-4" />
					</a>

					<a
						href="/haziqcoffee"
						class="motion-micro inline-flex min-h-12 w-full items-center justify-center rounded-full bg-surface-card px-7 py-3 text-sm font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98] sm:w-auto"
					>
						Intip Haziq
					</a>
				</div>
			</div>
		</section>
	</main>

	<!-- Footer -->
	<footer class="border-t border-border-hairline bg-surface-page">
		<div class="mx-auto max-w-6xl px-4 py-10 md:px-6 lg:px-8">
			<div class="flex flex-col items-start justify-between gap-6 sm:flex-row sm:items-center">
				<div>
					<MejaQrLogo size="sm" />
					<p class="mt-1.5 text-xs text-ink-muted">Menu digital ringan untuk kafe lokal.</p>
				</div>

				<div class="flex flex-wrap items-center gap-x-6 gap-y-2 text-xs font-bold text-ink-secondary">
					<a href="/haziqcoffee" class="motion-micro hover:text-ink-primary">Contoh Menu</a>
					<a href="/login" class="motion-micro hover:text-ink-primary">Masuk</a>
					<a href="/dashboard" class="motion-micro hover:text-ink-primary">Dashboard</a>
				</div>
			</div>

			<p class="mt-8 border-t border-border-hairline/70 pt-6 text-xs font-semibold text-ink-muted">
				Powered by <span class="font-extrabold text-ink-primary">MejaQR</span>
			</p>
		</div>
	</footer>
</div>
