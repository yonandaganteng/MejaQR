<script lang="ts">
	import { ArrowRight, QrCode, SlidersHorizontal, Store } from '@lucide/svelte';
</script>

<svelte:head>
	<title>MejaQR · Katalog Menu Digital Kafe</title>
</svelte:head>

<main class="flex min-h-screen flex-col items-center justify-center px-4 py-12">
	<div class="w-full max-w-md rounded-3xl border border-border-hairline bg-surface-card p-7 shadow-raised">
		<div
			class="inline-flex items-center gap-2 rounded-full border border-status-warn-border bg-status-warn-soft px-3 py-1 text-xs font-extrabold text-status-warn-ink"
		>
			<QrCode class="h-3.5 w-3.5" />
			<span>MejaQR MVP v0.1</span>
		</div>

		<h1 class="display-title mt-4 text-ink-primary">
			Katalog Menu QR
		</h1>
		<p class="mt-2.5 max-w-[65ch] text-sm leading-relaxed text-ink-secondary">
			Katalog menu digital kafe yang ringan dan mudah dibaca pelanggan tanpa login, terhubung
			langsung ke backend Go dan PostgreSQL.
		</p>

		<div class="mt-6 space-y-3">
			<a
				href="/kopi-senja"
				class="motion-micro flex min-h-14 w-full items-center justify-between rounded-full bg-action-primary px-5 py-3.5 text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98]"
			>
				<div class="flex items-center gap-3">
					<Store class="h-5 w-5 text-action-accent-soft" />
					<div class="text-left">
						<p class="text-sm font-extrabold">Buka Katalog Kopi Senja</p>
						<p class="font-mono-token text-xs text-ink-on-dark-muted">/kopi-senja</p>
					</div>
				</div>
				<ArrowRight class="h-4 w-4" />
			</a>

			<a
				href="/login"
				class="motion-micro flex min-h-14 w-full items-center justify-between rounded-full border border-border-hairline bg-surface-card px-5 py-3.5 text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98]"
			>
				<div class="flex items-center gap-3">
					<SlidersHorizontal class="h-5 w-5 text-ink-primary" />
					<div class="text-left">
						<p class="text-sm font-extrabold">Masuk Dashboard Owner</p>
						<p class="text-xs text-ink-secondary">Kelola Menu, Sold Out & QR Katalog</p>
					</div>
				</div>
				<ArrowRight class="h-4 w-4 text-ink-muted" />
			</a>
		</div>

		<p class="mt-6 border-t border-border-hairline pt-4 text-center text-xs font-semibold text-ink-muted">
			Powered by <span class="font-extrabold text-ink-primary">MejaQR</span>
		</p>
	</div>
</main>
