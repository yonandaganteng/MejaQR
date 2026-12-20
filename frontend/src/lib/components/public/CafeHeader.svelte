<script lang="ts">
	import {
		CalendarCheck,
		Check,
		CheckCircle2,
		Clock,
		Copy,
		ExternalLink,
		MapPin,
		Star,
		Wifi,
		XCircle
	} from '@lucide/svelte';
	import { resolveMediaUrl } from '#lib/api/client';
	import type { CafeProfile } from '#lib/api/types';
	import { computeOpenStatus } from '#lib/utils/open-status';
	import {
		buildReservationWhatsappUrl,
		normalizeInstagramUrl,
		safeExternalUrl
	} from '#lib/utils/social';

	interface Props {
		cafe: CafeProfile;
		onGmapsClick?: () => void;
	}

	let { cafe, onGmapsClick }: Props = $props();

	let now = $state(new Date());

	$effect(() => {
		const timer = setInterval(() => {
			now = new Date();
		}, 30_000);
		return () => clearInterval(timer);
	});

	let openStatus = $derived(computeOpenStatus(cafe, now));
	let reservationUrl = $derived(buildReservationWhatsappUrl(cafe.whatsapp_number, cafe.name));
	let googleMapsUrl = $derived(safeExternalUrl(cafe.google_maps_url));
	let instagramUrl = $derived(normalizeInstagramUrl(cafe.instagram_url));
	let wifiSsid = $derived((cafe.wifi_ssid ?? '').trim());
	let wifiPassword = $derived((cafe.wifi_password ?? '').trim());
	let wifiCopied = $state<'idle' | 'copied' | 'failed'>('idle');

	function fallbackCopyText(text: string): boolean {
		if (typeof document === 'undefined') return false;
		const ta = document.createElement('textarea');
		ta.value = text;
		ta.setAttribute('readonly', '');
		ta.style.position = 'fixed';
		ta.style.opacity = '0';
		document.body.appendChild(ta);
		ta.select();
		try {
			return document.execCommand('copy');
		} catch {
			return false;
		} finally {
			document.body.removeChild(ta);
		}
	}

	async function copyWifiPassword() {
		if (!wifiPassword || typeof window === 'undefined') return;
		let ok = false;
		if (navigator.clipboard?.writeText) {
			try {
				await navigator.clipboard.writeText(wifiPassword);
				ok = true;
			} catch {
				ok = fallbackCopyText(wifiPassword);
			}
		} else {
			ok = fallbackCopyText(wifiPassword);
		}
		wifiCopied = ok ? 'copied' : 'failed';
		setTimeout(() => (wifiCopied = 'idle'), 1800);
	}
</script>

<header class="bg-surface-page">
	<div class="mx-auto max-w-6xl px-4 pt-4 pb-6 md:px-6 md:pt-6 lg:px-8 lg:pb-8">
		<!-- Top Editorial Bar: Status & Hours left, Reservasi pill right -->
		<div class="flex items-center justify-between gap-3 border-b border-border-hairline/80 pb-4">
			<div class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1">
				<span
					class={`inline-flex shrink-0 items-center gap-1.5 rounded-full px-3 py-1 text-xs font-bold ${
						openStatus.isOpen
							? 'bg-status-open-soft text-status-open-ink'
							: 'bg-status-closed-soft text-status-closed-ink'
					}`}
				>
					{#if openStatus.isOpen}
						<CheckCircle2 class="h-3.5 w-3.5" />
					{:else}
						<XCircle class="h-3.5 w-3.5" />
					{/if}
					<span>{openStatus.statusText}</span>
				</span>

				<span class="inline-flex items-center gap-1 text-xs font-semibold text-ink-secondary tabular-nums">
					<Clock class="h-3.5 w-3.5 shrink-0 text-ink-muted" />
					<span class="truncate">{openStatus.todayHours}</span>
				</span>
			</div>

			{#if reservationUrl || instagramUrl}
				<div class="flex shrink-0 items-center gap-2">
					{#if reservationUrl}
						<a
							href={reservationUrl}
							target="_blank"
							rel="noopener noreferrer"
							class="motion-micro inline-flex min-h-10 items-center gap-1.5 rounded-full bg-action-primary px-4 py-2 text-xs font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.97]"
						>
							<CalendarCheck class="h-3.5 w-3.5" />
							<span>Reservasi</span>
						</a>
					{:else if instagramUrl}
						<a
							href={instagramUrl}
							target="_blank"
							rel="noopener noreferrer"
							class="motion-micro inline-flex min-h-10 items-center gap-1.5 rounded-full bg-action-primary px-4 py-2 text-xs font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.97]"
						>
							<span>Reservasi</span>
						</a>
					{/if}
				</div>
			{/if}
		</div>

		<!-- Editorial Brand Identity -->
		<div class="mt-6 flex flex-col gap-5 lg:mt-8 lg:flex-row lg:items-end lg:justify-between lg:gap-8">
			<div class="flex items-start gap-4 md:items-center md:gap-5">
				<img
					src={resolveMediaUrl(cafe.logo_url, '/images/kopi-senja-logo.svg')}
					alt={`Logo ${cafe.name}`}
					width="80"
					height="80"
					class="h-16 w-16 shrink-0 rounded-2xl bg-surface-ink object-cover shadow-card md:h-20 md:w-20"
				/>

				<div class="min-w-0 flex-1">
					<h1 class="text-3xl font-extrabold leading-[1.06] tracking-tight text-ink-primary sm:text-4xl lg:text-5xl">
						{cafe.name}
					</h1>
					{#if cafe.description}
						<p class="mt-2 max-w-[60ch] text-sm leading-relaxed text-ink-secondary">
							{cafe.description}
						</p>
					{/if}
				</div>
			</div>

			<!-- Quiet Meta: Rating, Maps, Instagram, Wi-Fi -->
			<div class="flex min-w-0 flex-wrap items-center gap-2 lg:max-w-lg lg:justify-end">
				<span class="inline-flex min-h-9 items-center gap-1.5 rounded-full bg-surface-featured px-3.5 py-1.5 text-xs font-bold text-ink-primary tabular-nums">
					<Star class="h-3.5 w-3.5 fill-star-filled text-star-filled" />
					<span>{cafe.google_rating.toFixed(1)}</span>
					<span class="font-medium text-ink-muted">({cafe.google_review_count})</span>
				</span>

				{#if googleMapsUrl}
					<a
						href={googleMapsUrl}
						target="_blank"
						rel="noopener noreferrer"
						onclick={() => onGmapsClick?.()}
						class="motion-micro inline-flex min-h-9 items-center gap-1.5 rounded-full bg-surface-card px-3.5 py-1.5 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97]"
					>
						<MapPin class="h-3.5 w-3.5 text-action-destructive" />
						<span>Maps</span>
						<ExternalLink class="h-3 w-3 text-ink-muted" />
					</a>
				{/if}

				{#if instagramUrl}
					<a
						href={instagramUrl}
						target="_blank"
						rel="noopener noreferrer"
						class="motion-micro inline-flex min-h-9 items-center gap-1.5 rounded-full bg-surface-card px-3.5 py-1.5 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97]"
					>
						<svg
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
							aria-hidden="true"
							class="h-3.5 w-3.5 text-action-primary"
						>
							<rect width="20" height="20" x="2" y="2" rx="5" ry="5" />
							<path d="M16 11.37A4 4 0 1 1 12.63 8 4 4 0 0 1 16 11.37z" />
							<line x1="17.5" x2="17.51" y1="6.5" y2="6.5" />
						</svg>
						<span>Instagram</span>
					</a>
				{/if}

				{#if wifiSsid}
					<div class="inline-flex min-h-9 min-w-0 max-w-full items-center gap-2 rounded-full bg-surface-featured px-3.5 py-1 text-xs text-ink-primary">
						<Wifi class="h-3.5 w-3.5 shrink-0 text-action-primary" />
						<span class="truncate font-bold">{wifiSsid}</span>
						{#if wifiPassword}
							<span class="shrink-0 text-ink-muted">·</span>
							<span class="font-mono-token truncate text-ink-secondary">{wifiPassword}</span>
							<button
								type="button"
								onclick={copyWifiPassword}
								class="motion-micro ml-0.5 inline-flex min-h-7 shrink-0 items-center gap-1 rounded-full bg-surface-card px-2.5 py-0.5 text-[11px] font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.96]"
							>
								{#if wifiCopied === 'copied'}
									<Check class="h-3 w-3 text-status-open-bg" />
									<span>Tersalin</span>
								{:else if wifiCopied === 'failed'}
									<span>Gagal</span>
								{:else}
									<Copy class="h-3 w-3" />
									<span>Salin</span>
								{/if}
							</button>
						{/if}
					</div>
					<span class="sr-only" aria-live="polite">
						{wifiCopied === 'copied'
							? 'Password Wi-Fi tersalin'
							: wifiCopied === 'failed'
								? 'Gagal menyalin password Wi-Fi'
								: ''}
					</span>
				{/if}
			</div>
		</div>
	</div>
</header>
