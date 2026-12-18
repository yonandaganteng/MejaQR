<script lang="ts">
	import { browser } from '$app/env';
	import { Check, Copy, Download, ExternalLink, QrCode } from '@lucide/svelte';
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

<section aria-label="QR Code Katalog Menu" class="space-y-4">
	<div class="rounded-2xl border border-border-hairline bg-surface-card p-4 shadow-card sm:p-5">
		<div class="flex items-start gap-2.5">
			<div
				class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-surface-subtle text-ink-primary"
			>
				<QrCode class="h-5 w-5" />
			</div>
			<div>
				<h2 class="text-base font-extrabold text-ink-primary">QR Code Katalog Menu</h2>
				<p class="mt-0.5 max-w-[65ch] text-xs leading-relaxed text-ink-secondary">
					Satu QR Code utama yang mengarah langsung ke katalog menu digital kafe Anda. Siap dicetak untuk meja, kasir, atau bio media sosial.
				</p>
			</div>
		</div>

		<!-- Printable Card Preview -->
		<div
			class="mt-5 flex flex-col items-center rounded-2xl border border-border-hairline bg-surface-page p-5 text-center"
		>
			<div class="rounded-2xl border border-border-hairline bg-surface-card p-3 shadow-card">
				{#if previewDataUrl}
					<img
						src={previewDataUrl}
						alt={`QR Code Katalog ${cafeName}`}
						width="208"
						height="208"
						class="h-52 w-52 object-contain"
					/>
				{:else}
					<div class="flex h-52 w-52 items-center justify-center text-xs text-ink-muted">
						Membuat QR...
					</div>
				{/if}
			</div>

			<p class="mt-3.5 text-sm font-extrabold text-ink-primary">{cafeName}</p>
			<p
				class="font-mono-token mt-1.5 max-w-full rounded-lg border border-border-hairline bg-surface-card px-3 py-1.5 text-[11px] text-ink-secondary"
				style="overflow-wrap: anywhere;"
			>
				{fullUrl}
			</p>

			<div class="mt-3.5 flex w-full gap-2">
				<button
					type="button"
					onclick={copyLink}
					class="motion-micro inline-flex min-h-11 flex-1 items-center justify-center gap-1.5 rounded-full border border-border-hairline bg-surface-card px-3 py-2 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98]"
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
					class="motion-micro inline-flex min-h-11 flex-1 items-center justify-center gap-1.5 rounded-full border border-border-hairline bg-surface-card px-3 py-2 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98]"
				>
					<ExternalLink class="h-4 w-4" />
					<span>Test Buka</span>
				</a>
			</div>

			<span class="sr-only" aria-live="polite">
				{copied ? 'Link QR berhasil disalin ke clipboard' : ''}
			</span>
		</div>

		<!-- Download Actions -->
		<div class="mt-4 grid grid-cols-1 gap-2.5 sm:grid-cols-2">
			<button
				type="button"
				disabled={downloading !== null}
				aria-busy={downloading === 'png'}
				onclick={handleDownloadPng}
				class="motion-micro inline-flex min-h-12 items-center justify-center gap-2 rounded-full bg-action-primary px-4 py-3 text-sm font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98] disabled:opacity-50"
			>
				<Download class="h-4 w-4" />
				<span>{downloading === 'png' ? 'Menyiapkan PNG...' : 'Unduh PNG (Cetak)'}</span>
			</button>

			<button
				type="button"
				disabled={downloading !== null}
				aria-busy={downloading === 'svg'}
				onclick={handleDownloadSvg}
				class="motion-micro inline-flex min-h-12 items-center justify-center gap-2 rounded-full border border-border-hairline bg-surface-card px-4 py-3 text-sm font-extrabold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.98] disabled:opacity-50"
			>
				<Download class="h-4 w-4" />
				<span>{downloading === 'svg' ? 'Menyiapkan SVG...' : 'Unduh SVG (Vektor)'}</span>
			</button>
		</div>
	</div>
</section>
