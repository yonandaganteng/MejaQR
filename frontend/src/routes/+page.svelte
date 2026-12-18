<script lang="ts">
	import { ArrowRight, QrCode, SlidersHorizontal, Store } from '@lucide/svelte';
</script>

<svelte:head>
	<title>MejaQR · Katalog Menu Digital Kafe</title>
</svelte:head>

<main class="flex min-h-screen flex-col justify-center overflow-x-clip px-4 py-10 md:px-6 lg:px-8">
	<div
		class="mx-auto grid w-full max-w-4xl grid-cols-1 gap-8 rounded-3xl bg-surface-card p-6 shadow-raised sm:p-8 lg:grid-cols-[1.15fr_1fr] lg:items-center lg:gap-12 lg:p-12"
	>
		<div>
			<div
				class="inline-flex items-center gap-2 rounded-full bg-status-warn-soft px-3.5 py-1 text-xs font-extrabold text-status-warn-ink"
			>
				<QrCode class="h-3.5 w-3.5" />
				<span>MejaQR MVP v0.1</span>
			</div>

			<h1 class="display-title mt-5 text-ink-primary lg:text-5xl">
				Katalog Menu QR
			</h1>
			<p class="mt-3 max-w-[65ch] text-sm leading-relaxed text-ink-secondary lg:text-base">
				Menu digital kafe yang enteng dibuka dari HP tanpa perlu login pelanggan.
			</p>
		</div>

		<div class="space-y-3">
			<a
				href="/kopi-senja"
				class="motion-micro flex min-h-14 w-full items-center justify-between gap-3 rounded-full bg-action-primary px-5 py-3.5 text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98]"
			>
				<div class="flex min-w-0 items-center gap-3">
					<Store class="h-5 w-5 shrink-0 text-action-accent-soft" />
					<div class="min-w-0 text-left">
						<p class="truncate text-sm font-extrabold">Buka Katalog Kopi Senja</p>
						<p class="font-mono-token truncate text-xs text-ink-on-dark-muted">/kopi-senja</p>
					</div>
				</div>
				<ArrowRight class="h-4 w-4 shrink-0" />
			</a>

			<a
				href="/login"
				class="motion-micro flex min-h-14 w-full items-center justify-between gap-3 rounded-full bg-surface-subtle px-5 py-3.5 text-ink-primary hover:bg-surface-subtle-hover active:scale-[0.98]"
			>
				<div class="flex min-w-0 items-center gap-3">
					<SlidersHorizontal class="h-5 w-5 shrink-0 text-ink-primary" />
					<div class="min-w-0 text-left">
						<p class="truncate text-sm font-extrabold">Masuk Dashboard Owner</p>
						<p class="truncate text-xs text-ink-secondary">Kelola Menu, Sold Out & QR Katalog</p>
					</div>
				</div>
				<ArrowRight class="h-4 w-4 shrink-0 text-ink-muted" />
			</a>

			<p class="pt-3 text-center text-xs font-semibold text-ink-muted lg:text-left">
				Powered by <span class="font-extrabold text-ink-primary">MejaQR</span>
			</p>
		</div>
	</div>
</main>
