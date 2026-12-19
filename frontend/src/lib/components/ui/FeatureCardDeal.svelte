<script lang="ts">
	import type { Component } from 'svelte';
	import { QrCode, Smartphone, Sparkles, ToggleRight } from '@lucide/svelte';

	interface DealCardItem {
		id: string;
		indexLabel: string;
		title: string;
		description: string;
		icon: Component<{ class?: string }>;
		arcX: number; // rem offset while dealing in
		tiltZ: number; // deg rotation while dealing in
		start: number;
	}

	interface Props {
		id?: string;
	}

	let { id = 'fitur' }: Props = $props();

	const cards: DealCardItem[] = [
		{
			id: 'menu-instan',
			indexLabel: '01',
			title: 'Menu Instan',
			description: 'Tampilan foto rapi. Pelanggan cukup scan tanpa login atau install.',
			icon: Smartphone,
			arcX: -5.5,
			tiltZ: -10,
			start: 0.14
		},
		{
			id: 'stok-1-klik',
			indexLabel: '02',
			title: 'Stok 1-Klik',
			description: 'Menu habis di jam ramai? Geser sekali dari HP, langsung ter-update.',
			icon: ToggleRight,
			arcX: 5,
			tiltZ: 8,
			start: 0.24
		},
		{
			id: 'promo-wa',
			indexLabel: '03',
			title: 'Promo & WA',
			description: 'Pasang banner promo harian dan terima reservasi langsung ke WhatsApp.',
			icon: Sparkles,
			arcX: -4.5,
			tiltZ: -7,
			start: 0.34
		},
		{
			id: 'qr-cetak',
			indexLabel: '04',
			title: 'QR Sekali Cetak',
			description: 'Ganti harga atau tambah menu kapan saja tanpa perlu cetak ulang QR.',
			icon: QrCode,
			arcX: 5.5,
			tiltZ: 9,
			start: 0.44
		}
	];

	const CARD_SPAN = 0.34;

	let wrapperEl = $state<HTMLDivElement | null>(null);
	let enhancedMotion = $state(false);
	let progress = $state(0);
	let formProgress = $state(0);

	function clamp01(v: number): number {
		return v < 0 ? 0 : v > 1 ? 1 : v;
	}

	function smoothstep(edge0: number, edge1: number, x: number): number {
		const t = clamp01((x - edge0) / (edge1 - edge0));
		return t * t * (3 - 2 * t);
	}

	function easeOutCubic(t: number): number {
		return 1 - Math.pow(1 - t, 3);
	}

	// Gate sticky 3D scroll choreography strictly to md+ without reduced-motion
	$effect(() => {
		if (typeof window === 'undefined') return;

		const desktopMq = window.matchMedia('(min-width: 48rem)');
		const motionMq = window.matchMedia('(prefers-reduced-motion: reduce)');

		const sync = () => {
			enhancedMotion = desktopMq.matches && !motionMq.matches;
		};
		sync();

		desktopMq.addEventListener('change', sync);
		motionMq.addEventListener('change', sync);

		return () => {
			desktopMq.removeEventListener('change', sync);
			motionMq.removeEventListener('change', sync);
		};
	});

	// Lightweight requestAnimationFrame scroll tracker feeding --p and --form
	$effect(() => {
		if (!enhancedMotion || typeof window === 'undefined') {
			progress = 1;
			formProgress = 1;
			return;
		}

		const el = wrapperEl;
		if (!el) return;

		let rafId = 0;

		const measure = () => {
			rafId = 0;
			const rect = el.getBoundingClientRect();
			const scrollable = Math.max(1, el.offsetHeight - window.innerHeight);
			const rawP = clamp01(-rect.top / scrollable);
			progress = rawP;
			formProgress = smoothstep(0.1, 0.88, rawP);
		};

		const schedule = () => {
			if (!rafId) rafId = requestAnimationFrame(measure);
		};

		measure();
		window.addEventListener('scroll', schedule, { passive: true });
		window.addEventListener('resize', schedule, { passive: true });

		return () => {
			if (rafId) cancelAnimationFrame(rafId);
			window.removeEventListener('scroll', schedule);
			window.removeEventListener('resize', schedule);
		};
	});

	let headlineT = $derived(clamp01(progress / 0.28));
	let headlineStyle = $derived(
		`opacity: ${(1 - headlineT).toFixed(3)}; transform: translate3d(0, ${(-headlineT * 3.5).toFixed(3)}rem, 0); filter: blur(${(headlineT * 0.45).toFixed(3)}rem);`
	);
	let bloomStyle = $derived(`opacity: ${(0.18 + formProgress * 0.82).toFixed(3)};`);
	let landed = $derived(progress >= 0.78);

	function cardStyleFor(card: DealCardItem): string {
		const rawT = clamp01((progress - card.start) / CARD_SPAN);
		const t = easeOutCubic(rawT);
		const inv = 1 - t;
		const x = inv * card.arcX;
		const y = inv * 68;
		const rotZ = inv * card.tiltZ;
		const rotX = inv * 24;
		const scale = 0.86 + t * 0.14;
		const opacity = clamp01(rawT / 0.26);

		if (landed) {
			return `opacity: 1;`;
		}

		return `opacity: ${opacity.toFixed(3)}; transform: translate3d(${x.toFixed(3)}rem, ${y.toFixed(2)}vh, 0) rotateX(${rotX.toFixed(2)}deg) rotateZ(${rotZ.toFixed(2)}deg) scale(${scale.toFixed(3)});`;
	}
</script>

<section {id} aria-label="Fitur utama owner MejaQR" class="relative mt-16 w-full lg:mt-20">
	{#if enhancedMotion}
		<div
			bind:this={wrapperEl}
			class="relative h-[280svh] w-full bg-surface-ink"
			style={`--p: ${progress.toFixed(4)}; --form: ${formProgress.toFixed(4)};`}
		>
			<div class="sticky top-0 flex h-svh w-full flex-col items-center justify-center overflow-hidden bg-surface-ink px-6 lg:px-8">
				<!-- Warm Caramel / Golden Latte Radial Bloom -->
				<div
					aria-hidden="true"
					class="deal-caramel-bloom pointer-events-none absolute inset-0"
					style={bloomStyle}
				></div>

				<!-- Intro Headline fading/blurring upward on scroll -->
				<div
					class="pointer-events-none absolute inset-x-0 z-10 mx-auto max-w-3xl px-6 text-center"
					style={headlineStyle}
				>
					<h2 class="text-4xl font-extrabold leading-[1.08] tracking-tight text-ink-on-dark lg:text-5xl">
						Empat Hal, Beres Sekali Jalan.
					</h2>
					<p class="mt-4 text-lg font-medium text-ink-on-dark-muted lg:text-xl">
						Scroll untuk lihat caranya.
					</p>
				</div>

				<!-- 2x2 Dealt Card Grid -->
				<div
					class="relative z-20 grid w-full max-w-4xl grid-cols-2 gap-5 lg:gap-6"
					style="perspective: 75rem;"
				>
					{#each cards as card (card.id)}
						{@const Icon = card.icon}
						<article
							class={`deal-card-surface deal-card-cq aspect-[16/10] min-h-56 w-full rounded-3xl border border-border-featured/60 lg:min-h-64 ${
								landed ? 'is-landed' : ''
							}`}
							style={cardStyleFor(card)}
						>
							<div class="flex h-full flex-col justify-between p-[8%]">
								<div>
									<div class="flex items-center justify-between gap-2">
										<span class="inline-flex h-10 w-10 items-center justify-center rounded-2xl bg-surface-card text-action-primary shadow-card">
											<Icon class="h-5 w-5" />
										</span>
										<span class="font-mono-token text-xs font-extrabold text-ink-muted tabular-nums">
											{card.indexLabel}
										</span>
									</div>
									<h3 class="deal-card-title mt-4 font-extrabold leading-[1.1] tracking-tight text-ink-primary">
										{card.title}
									</h3>
								</div>

								<p class="deal-card-desc max-w-[34ch] font-medium leading-relaxed text-ink-secondary">
									{card.description}
								</p>
							</div>
						</article>
					{/each}
				</div>
			</div>

			<!-- Smooth Fade into Cream Surface -->
			<div aria-hidden="true" class="deal-fade-bottom pointer-events-none absolute inset-x-0 bottom-0 h-32"></div>
		</div>
	{:else}
		<!-- Accessible Static Fallback (Mobile < 768px & prefers-reduced-motion) -->
		<div class="relative overflow-hidden bg-surface-ink px-4 pt-16 pb-20 md:px-6 lg:px-8 lg:py-24">
			<div
				aria-hidden="true"
				class="deal-caramel-bloom pointer-events-none absolute inset-0 opacity-75"
			></div>

			<div class="relative z-10 mx-auto max-w-4xl">
				<div class="text-center">
					<h2 class="text-3xl font-extrabold leading-[1.1] tracking-tight text-ink-on-dark sm:text-4xl">
						Empat Hal, Beres Sekali Jalan.
					</h2>
					<p class="mt-3 text-sm font-medium text-ink-on-dark-muted sm:text-base">
						Ringkas dari meja tamu sampai HP owner.
					</p>
				</div>

				<div class="mt-10 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:gap-5">
					{#each cards as card (card.id)}
						{@const Icon = card.icon}
						<article class="deal-card-surface rounded-3xl border border-border-featured/60 p-6 sm:p-7">
							<div class="flex items-center justify-between gap-2">
								<span class="inline-flex h-10 w-10 items-center justify-center rounded-2xl bg-surface-card text-action-primary shadow-card">
									<Icon class="h-5 w-5" />
								</span>
								<span class="font-mono-token text-xs font-extrabold text-ink-muted tabular-nums">
									{card.indexLabel}
								</span>
							</div>

							<h3 class="mt-5 text-xl font-extrabold tracking-tight text-ink-primary">
								{card.title}
							</h3>
							<p class="mt-2 max-w-[38ch] text-sm leading-relaxed text-ink-secondary">
								{card.description}
							</p>
						</article>
					{/each}
				</div>
			</div>

			<div aria-hidden="true" class="deal-fade-bottom pointer-events-none absolute inset-x-0 bottom-0 h-20"></div>
		</div>
	{/if}

	<!-- Calm Closing Line on Cream Background -->
	<div class="bg-surface-page px-4 pt-8 pb-12 text-center md:px-6 lg:px-8 lg:pt-12 lg:pb-16">
		<p class="mx-auto max-w-[46ch] text-sm font-semibold text-ink-secondary sm:text-base">
			Semua beres dari satu HP. Tinggal fokus seduh kopi.
		</p>
	</div>
</section>
