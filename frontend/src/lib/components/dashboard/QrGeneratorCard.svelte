<script lang="ts">
	import { browser } from '$app/env';
	import { Check, Copy, Download, ExternalLink } from '@lucide/svelte';
	import {
		downloadQrPng,
		downloadQrSvg,
		generateQrDataUrl
	} from '#lib/utils/qrcode';

	interface Props {
		slug: string;
		cafeName: string;
	}

	let { slug, cafeName }: Props = $props();

	let previewDataUrl = $state('');
	let copied = $state(false);
	let downloading = $state<'png' | 'svg' | null>(null);

	let origin = $derived(browser ? window.location.origin : 'https://mejaqr.id');
	let relativeUrl = $derived(`/${slug}`);
	let fullUrl = $derived(`${origin}${relativeUrl}`);
	let fileSlug = $derived(`${slug}-menu-qr`);

	$effect(() => {
		const target = fullUrl;
		if (!browser) return;
		let cancelled = false;
		generateQrDataUrl(target, { size: 480, margin: 2 })
			.then((dataUrl) => {
				if (!cancelled) previewDataUrl = dataUrl;
			})
			.catch(() => {
				if (!cancelled) previewDataUrl = '';
			});
		return () => {
			cancelled = true;
		};
	});

	async function copyLink() {
		if (!browser) return;
		try {
			await navigator.clipboard.writeText(fullUrl);
			copied = true;
			setTimeout(() => (copied = false), 1800);
		} catch {
			// Ignore clipboard permission errors
		}
	}

	async function handleDownloadPng() {
		downloading = 'png';
		try {
			await downloadQrPng(fullUrl, `${fileSlug}.png`, cafeName);
		} finally {
			downloading = null;
		}
	}

	async function handleDownloadSvg() {
		downloading = 'svg';
		try {
			await downloadQrSvg(fullUrl, `${fileSlug}.svg`);
		} finally {
			downloading = null;
		}
	}
</script>

<section aria-label="QR Code Katalog Menu" class="space-y-5 lg:grid lg:grid-cols-[1.05fr_1fr] lg:items-center lg:gap-10 lg:space-y-0">
	<!-- Printable Cafe Card -->
	<div class="order-2 flex flex-col items-center rounded-3xl bg-surface-card px-6 py-8 text-center shadow-card sm:px-8 sm:py-10 lg:order-1">
		<p class="text-[11px] font-bold uppercase tracking-[0.18em] text-ink-muted">
			Scan untuk lihat menu
		</p>

		<div class="mt-5 rounded-3xl bg-surface-page p-4">
			{#if previewDataUrl}
				<img
					src={previewDataUrl}
					alt={`QR Code Katalog ${cafeName}`}
					width="216"
					height="216"
					class="h-52 w-52 rounded-xl object-contain sm:h-54 sm:w-54"
				/>
			{:else}
				<div class="flex h-52 w-52 items-center justify-center text-xs text-ink-muted sm:h-54 sm:w-54">
					Menyiapkan QR...
				</div>
			{/if}
		</div>

		<p class="mt-5 text-lg font-extrabold tracking-tight text-ink-primary">{cafeName}</p>
		<p
			class="font-mono-token mt-2 max-w-full rounded-full bg-surface-page px-4 py-1.5 text-[11px] text-ink-secondary"
			style="overflow-wrap: anywhere;"
		>
			{fullUrl}
		</p>

		<div class="mt-6 flex w-full max-w-xs gap-2.5">
			<button
				type="button"
				onclick={copyLink}
				class="motion-micro inline-flex min-h-11 flex-1 items-center justify-center gap-1.5 rounded-full bg-surface-subtle px-4 py-2 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover active:scale-[0.98]"
			>
				{#if copied}
					<Check class="h-4 w-4 text-status-open-bg" />
					<span>Tersalin</span>
				{:else}
					<Copy class="h-4 w-4" />
					<span>Salin Link</span>
				{/if}
			</button>

			<a
				href={relativeUrl}
				class="motion-micro inline-flex min-h-11 flex-1 items-center justify-center gap-1.5 rounded-full bg-surface-subtle px-4 py-2 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover active:scale-[0.98]"
			>
				<ExternalLink class="h-4 w-4" />
				<span>Test Buka</span>
			</a>
		</div>

		<span class="sr-only" aria-live="polite">
			{copied ? 'Link QR berhasil disalin ke clipboard' : ''}
		</span>
	</div>

	<!-- Heading & Download Actions -->
	<div class="order-1 space-y-5 lg:order-2">
		<div>
			<h2 class="text-lg font-extrabold tracking-tight text-ink-primary lg:text-2xl">
				QR Code Katalog
			</h2>
			<p class="mt-1.5 max-w-[65ch] text-xs leading-relaxed text-ink-secondary lg:text-sm">
				Satu QR buat semua. Tempel di meja, kasir, atau taruh link-nya di bio Instagram.
			</p>
		</div>

		<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-1">
			<button
				type="button"
				disabled={downloading !== null}
				aria-busy={downloading === 'png'}
				onclick={handleDownloadPng}
				class="motion-micro inline-flex min-h-12 items-center justify-center gap-2 rounded-full bg-action-primary px-5 py-3 text-sm font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98] disabled:opacity-50"
			>
				<Download class="h-4 w-4" />
				<span>{downloading === 'png' ? 'Menyiapkan PNG...' : 'Unduh PNG (Cetak)'}</span>
			</button>

			<button
				type="button"
				disabled={downloading !== null}
				aria-busy={downloading === 'svg'}
				onclick={handleDownloadSvg}
				class="motion-micro inline-flex min-h-12 items-center justify-center gap-2 rounded-full bg-surface-card px-5 py-3 text-sm font-extrabold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98] disabled:opacity-50"
			>
				<Download class="h-4 w-4" />
				<span>{downloading === 'svg' ? 'Menyiapkan SVG...' : 'Unduh SVG (Vektor)'}</span>
			</button>
		</div>
	</div>
</section>
