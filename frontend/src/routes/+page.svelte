<script lang="ts">
	import {
		ArrowRight,
		Ban,
		CheckCircle2,
		Flame,
		MessageSquareHeart,
		QrCode,
		Smartphone,
		Sparkles,
		Star,
		Store,
		ToggleRight,
		Zap
	} from '@lucide/svelte';
	import SoldOutSwitch from '#lib/components/dashboard/SoldOutSwitch.svelte';

	let demoSoldOut = $state(false);

	const cafeMarks = [
		'Kopi Senja',
		'Ruang Seduh',
		'Kedai Sore',
		'Toko Kopi Pagi',
		'Halaman Barat'
	];

	const previewItems = [
		{
			name: 'Es Kopi Senja',
			price: 'Rp24.000',
			img: '/images/menu/iced-coffee.svg',
			best: true,
			soldOut: false
		},
		{
			name: 'Matcha Oat Latte',
			price: 'Rp32.000',
			img: '/images/menu/matcha.svg',
			best: false,
			soldOut: false
		},
		{
			name: 'Butter Croissant',
			price: 'Rp26.000',
			img: '/images/menu/croissant.svg',
			best: false,
			soldOut: true
		}
	];
</script>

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

	<!-- Navigation -->
	<header class="sticky top-0 z-30 border-b border-border-hairline/70 bg-surface-page/90 backdrop-blur-md">
		<div class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 md:px-6 lg:px-8">
			<a href="/" class="inline-flex items-center gap-2.5 text-ink-primary">
				<span class="flex h-9 w-9 items-center justify-center rounded-xl bg-action-primary text-ink-on-dark shadow-card">
					<QrCode class="h-4.5 w-4.5" />
				</span>
				<span class="text-base font-extrabold tracking-tight">MejaQR</span>
			</a>

			<nav aria-label="Navigasi halaman" class="hidden items-center gap-7 md:flex">
				<a href="#tentang" class="motion-micro text-sm font-semibold text-ink-secondary hover:text-ink-primary">
					Tentang
				</a>
				<a href="#kecepatan" class="motion-micro text-sm font-semibold text-ink-secondary hover:text-ink-primary">
					Kecepatan
				</a>
				<a href="#fitur" class="motion-micro text-sm font-semibold text-ink-secondary hover:text-ink-primary">
					Fitur
				</a>
				<a href="#pratinjau" class="motion-micro text-sm font-semibold text-ink-secondary hover:text-ink-primary">
					Pratinjau
				</a>
			</nav>

			<a
				href="/login"
				class="motion-micro inline-flex min-h-10 items-center justify-center rounded-full bg-surface-card px-5 py-2 text-xs font-extrabold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97]"
			>
				Masuk
			</a>
		</div>
	</header>

	<main id="main-content">
		<!-- Hero -->
		<section aria-label="Pengantar MejaQR" class="mx-auto max-w-6xl px-4 pt-16 pb-14 md:px-6 lg:px-8 lg:pt-24 lg:pb-20">
			<div class="mx-auto max-w-4xl text-center">
				<p class="inline-flex items-center gap-2 rounded-full bg-surface-featured px-4 py-1.5 text-xs font-bold text-action-accent-ink">
					<Store class="h-3.5 w-3.5 text-action-primary" />
					<span>Menu digital untuk kafe lokal</span>
				</p>

				<h1 class="mt-6 text-4xl font-extrabold leading-[1.06] tracking-tight text-ink-primary sm:text-5xl lg:text-6xl">
					Menu kafe rapi, siap discan dari meja.
				</h1>

				<p class="mx-auto mt-5 max-w-[54ch] text-base leading-relaxed text-ink-secondary sm:text-lg">
					Tanpa install aplikasi, tanpa login pelanggan. Ada menu yang habis? Tinggal geser sekali dari HP.
				</p>

				<div class="mt-9 flex flex-col items-center justify-center gap-3 sm:flex-row sm:gap-4">
					<a
						href="/login"
						class="motion-micro inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-action-primary px-7 py-3 text-sm font-extrabold text-ink-on-dark shadow-raised hover:bg-action-primary-hover active:scale-[0.98] sm:w-auto"
					>
						<span>Buat Menu Gratis</span>
						<ArrowRight class="h-4 w-4" />
					</a>

					<a
						href="/kopi-senja"
						class="motion-micro inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-surface-card px-7 py-3 text-sm font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98] sm:w-auto"
					>
						<span>Lihat Contoh Menu</span>
					</a>
				</div>
			</div>

			<!-- Local Cafe Placeholders -->
			<div class="mt-16 border-t border-border-hairline/80 pt-9 lg:mt-20">
				<p class="text-center text-xs font-semibold tracking-wide text-ink-muted">
					Dirancang untuk kafe dan kedai kopi lokal
				</p>
				<div class="mt-6 flex flex-wrap items-center justify-center gap-x-8 gap-y-4 sm:gap-x-12">
					{#each cafeMarks as mark (mark)}
						<span class="text-sm font-extrabold tracking-tight text-ink-secondary/75 sm:text-base">
							{mark}
						</span>
					{/each}
				</div>
			</div>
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

		<!-- Grid Fitur (Asymmetric Bento) -->
		<section id="fitur" aria-label="Fitur utama MejaQR" class="mx-auto max-w-6xl px-4 py-16 md:px-6 lg:px-8 lg:py-24">
			<div class="max-w-2xl">
				<p class="text-xs font-extrabold uppercase tracking-wider text-action-primary">
					Fitur utama
				</p>
				<h2 class="mt-3 text-3xl font-extrabold leading-[1.12] tracking-tight text-ink-primary sm:text-4xl">
					Pas buat kebutuhan kafe sehari-hari.
				</h2>
				<p class="mt-3 max-w-[60ch] text-base leading-relaxed text-ink-secondary">
					Tanpa menu ribet yang jarang dipakai. Fokus ke hal yang bikin tamu betah dan operasional rapi.
				</p>
			</div>

			<div class="mt-10 grid grid-cols-1 gap-4 md:grid-cols-2 lg:mt-12 lg:grid-cols-12 lg:gap-5">
				<article class="rounded-3xl bg-surface-featured p-7 shadow-card lg:col-span-7 lg:p-8">
					<span class="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-surface-card text-action-primary shadow-card">
						<Sparkles class="h-5 w-5" />
					</span>
					<h3 class="mt-5 text-xl font-extrabold tracking-tight text-ink-primary">Hero Promo</h3>
					<p class="mt-2 max-w-[52ch] text-sm leading-relaxed text-ink-secondary">
						Tampilkan promo musiman atau paket ngopi sore tepat di bagian atas katalog, lengkap dengan banner foto maupun teks hangat.
					</p>
				</article>

				<article class="rounded-3xl bg-surface-card p-7 shadow-card lg:col-span-5 lg:p-8">
					<span class="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-surface-subtle text-action-primary">
						<ArrowRight class="h-5 w-5" />
					</span>
					<h3 class="mt-5 text-xl font-extrabold tracking-tight text-ink-primary">Reservasi WA & IG</h3>
					<p class="mt-2 max-w-[46ch] text-sm leading-relaxed text-ink-secondary">
						Sediakan tombol reservasi langsung ke WhatsApp kafe, Google Maps, dan tautan Instagram dalam satu kepala halaman.
					</p>
				</article>

				<article class="rounded-3xl bg-surface-card p-7 shadow-card lg:col-span-5 lg:p-8">
					<span class="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-surface-subtle text-action-primary">
						<ToggleRight class="h-5 w-5" />
					</span>
					<h3 class="mt-5 text-xl font-extrabold tracking-tight text-ink-primary">Toggle Habis / Ada</h3>
					<p class="mt-2 max-w-[46ch] text-sm leading-relaxed text-ink-secondary">
						Bahan habis di tengah jam sibuk? Geser sekali dari HP, tamu langsung tahu mana yang siap dipesan.
					</p>
				</article>

				<article class="rounded-3xl bg-surface-featured p-7 shadow-card lg:col-span-7 lg:p-8">
					<span class="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-surface-card text-action-primary shadow-card">
						<QrCode class="h-5 w-5" />
					</span>
					<h3 class="mt-5 text-xl font-extrabold tracking-tight text-ink-primary">QR Siap Cetak</h3>
					<p class="mt-2 max-w-[52ch] text-sm leading-relaxed text-ink-secondary">
						Satu QR utama untuk meja, kasir, dan stiker kaca. Unduh langsung sebagai PNG siap cetak atau vektor SVG yang tajam di ukuran apa pun.
					</p>
				</article>

				<article class="rounded-3xl bg-surface-card p-7 shadow-card lg:col-span-6 lg:p-8">
					<span class="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-surface-subtle text-action-primary">
						<MessageSquareHeart class="h-5 w-5" />
					</span>
					<h3 class="mt-5 text-xl font-extrabold tracking-tight text-ink-primary">Filter Ulasan</h3>
					<p class="mt-2 max-w-[50ch] text-sm leading-relaxed text-ink-secondary">
						Rating 4 dan 5 bintang diarahkan ke Google Maps kafe. Masukan 1 sampai 3 bintang masuk privat supaya bisa langsung dibenahi.
					</p>
				</article>

				<article class="rounded-3xl bg-surface-card p-7 shadow-card lg:col-span-6 lg:p-8">
					<span class="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-surface-subtle text-action-primary">
						<Smartphone class="h-5 w-5" />
					</span>
					<h3 class="mt-5 text-xl font-extrabold tracking-tight text-ink-primary">Mobile-First</h3>
					<p class="mt-2 max-w-[50ch] text-sm leading-relaxed text-ink-secondary">
						Tipografi besar dan kontras nyaman dibaca satu tangan di bawah cahaya kafe maupun terik luar ruangan, tetap rapi di tablet dan desktop.
					</p>
				</article>
			</div>
		</section>

		<!-- Preview Tampilan / Tema Warm Latte -->
		<section id="pratinjau" aria-label="Pratinjau tampilan Warm Latte" class="mx-auto max-w-6xl px-4 py-12 md:px-6 lg:px-8 lg:py-20">
			<div class="grid grid-cols-1 items-center gap-12 lg:grid-cols-[1fr_1.05fr] lg:gap-16">
				<div>
					<p class="text-xs font-extrabold uppercase tracking-wider text-action-primary">
						Tema Warm Latte
					</p>
					<h2 class="mt-4 text-3xl font-extrabold leading-[1.12] tracking-tight text-ink-primary sm:text-4xl">
						Hangat dilihat, nyaman dipindai.
					</h2>
					<p class="mt-4 max-w-[56ch] text-base leading-relaxed text-ink-secondary">
						Perpaduan krem susu, oat milk, dan tinta espresso yang lembut bikin katalog menu terasa nyambung dengan suasana kafe artisan lokal.
					</p>

					<a
						href="/kopi-senja"
						class="motion-micro mt-7 inline-flex min-h-11 items-center gap-2 rounded-full bg-surface-card px-6 py-2.5 text-sm font-extrabold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98]"
					>
						<span>Buka /kopi-senja</span>
						<ArrowRight class="h-4 w-4 text-action-primary" />
					</a>
				</div>

				<!-- Lightweight Phone Mockup -->
				<div class="mx-auto w-full max-w-xs rounded-3xl bg-surface-ink p-2.5 shadow-floating">
					<div class="overflow-hidden rounded-2xl bg-surface-page">
						<!-- Mini Status Bar -->
						<div class="flex items-center justify-between bg-surface-ink px-3.5 py-2 text-xs text-ink-on-dark">
							<span class="inline-flex items-center gap-1 rounded-full bg-status-open-bg px-2 py-0.5 font-bold">
								Buka
							</span>
							<span class="text-ink-on-dark-muted tabular-nums">Tutup 22:00</span>
						</div>

						<!-- Mini Cafe Header -->
						<div class="bg-surface-card px-4 py-4">
							<p class="text-lg font-extrabold tracking-tight text-ink-primary">Kopi Senja</p>
							<p class="mt-1 inline-flex items-center gap-1 text-xs font-semibold text-ink-secondary tabular-nums">
								<Star class="h-3.5 w-3.5 fill-star-filled text-star-filled" />
								<span>4.9 · 08:00 - 22:00</span>
							</p>

							<div class="mt-3 flex gap-1.5">
								<span class="rounded-full bg-action-primary px-3 py-1 text-xs font-bold text-ink-on-dark">
									Semua
								</span>
								<span class="rounded-full bg-surface-featured px-3 py-1 text-xs font-bold text-action-accent-ink">
									Best Seller
								</span>
								<span class="rounded-full bg-surface-subtle px-3 py-1 text-xs font-bold text-ink-secondary">
									Kopi
								</span>
							</div>
						</div>

						<!-- Mini Menu Items -->
						<div class="space-y-2.5 p-3.5">
							{#each previewItems as item (item.name)}
								<div
									class={`flex items-center gap-3 rounded-2xl p-2.5 ${
										item.soldOut
											? 'bg-surface-soldout'
											: item.best
												? 'bg-surface-featured shadow-card'
												: 'bg-surface-card shadow-card'
									}`}
								>
									<img
										src={item.img}
										alt={item.name}
										width="44"
										height="44"
										loading="lazy"
										class={`h-11 w-11 shrink-0 rounded-xl object-cover ${
											item.soldOut ? 'opacity-45 grayscale' : ''
										}`}
									/>

									<div class="min-w-0 flex-1">
										<div class="flex items-center justify-between gap-1.5">
											<p
												class={`truncate text-xs font-bold ${
													item.soldOut ? 'text-ink-muted' : 'text-ink-primary'
												}`}
											>
												{item.name}
											</p>
											{#if item.soldOut}
												<span class="inline-flex shrink-0 items-center gap-0.5 rounded-full bg-status-closed-soft px-2 py-0.5 text-[10px] font-bold text-status-closed-ink">
													<Ban class="h-2.5 w-2.5" />
													<span>Habis</span>
												</span>
											{:else if item.best}
												<Flame class="h-3.5 w-3.5 shrink-0 text-action-accent" />
											{/if}
										</div>
										<p
											class={`mt-0.5 text-xs font-extrabold tabular-nums ${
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
				</div>
			</div>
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
						href="/kopi-senja"
						class="motion-micro inline-flex min-h-12 w-full items-center justify-center rounded-full bg-surface-card px-7 py-3 text-sm font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98] sm:w-auto"
					>
						Intip Kopi Senja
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
					<p class="inline-flex items-center gap-2 text-base font-extrabold tracking-tight text-ink-primary">
						<QrCode class="h-4 w-4 text-action-primary" />
						<span>MejaQR</span>
					</p>
					<p class="mt-1 text-xs text-ink-muted">Menu digital ringan untuk kafe lokal.</p>
				</div>

				<div class="flex flex-wrap items-center gap-x-6 gap-y-2 text-xs font-bold text-ink-secondary">
					<a href="/kopi-senja" class="motion-micro hover:text-ink-primary">Contoh Menu</a>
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
