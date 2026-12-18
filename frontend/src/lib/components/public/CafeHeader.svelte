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
	import { buildReservationWhatsappUrl, normalizeInstagramUrl } from '#lib/utils/social';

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
	let instagramUrl = $derived(normalizeInstagramUrl(cafe.instagram_url));
	let wifiSsid = $derived((cafe.wifi_ssid ?? '').trim());
	let wifiPassword = $derived((cafe.wifi_password ?? '').trim());
	let wifiCopied = $state(false);

	async function copyWifiPassword() {
		if (!wifiPassword || typeof navigator === 'undefined' || !navigator.clipboard) return;
		try {
			await navigator.clipboard.writeText(wifiPassword);
			wifiCopied = true;
			setTimeout(() => (wifiCopied = false), 1800);
		} catch {
			// Ignore clipboard permission errors
		}
	}
</script>

<header class="border-b border-border-hairline bg-surface-card">
	<!-- High-contrast top status bar for instant outdoor glanceability -->
	<div class="bg-surface-ink px-4 py-2.5 text-ink-on-dark md:px-6 lg:px-8">
		<div class="mx-auto flex max-w-5xl items-center justify-between gap-2">
			<span
				class={`inline-flex shrink-0 items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-bold ${
					openStatus.isOpen
						? 'bg-status-open-bg text-ink-on-dark'
						: 'bg-status-closed-bg text-ink-on-dark'
				}`}
			>
				{#if openStatus.isOpen}
					<CheckCircle2 class="h-3.5 w-3.5" />
				{:else}
					<XCircle class="h-3.5 w-3.5" />
				{/if}
				<span>{openStatus.statusText}</span>
			</span>

			<span class="truncate text-xs font-medium text-ink-on-dark-muted tabular-nums">
				{openStatus.detailText}
			</span>
		</div>
	</div>

	<!-- Asymmetric editorial brand identity -->
	<div class="mx-auto max-w-5xl px-4 py-6 md:px-6 lg:flex lg:items-center lg:justify-between lg:gap-8 lg:px-8 lg:py-8">
		<div class="min-w-0 flex-1">
			<div class="flex items-start gap-4 md:items-center md:gap-5">
				<img
					src={resolveMediaUrl(cafe.logo_url, '/images/kopi-senja-logo.svg')}
					alt={`Logo ${cafe.name}`}
					width="80"
					height="80"
					class="h-16 w-16 shrink-0 rounded-2xl border border-border-hairline bg-surface-ink object-cover shadow-card md:h-20 md:w-20"
				/>

				<div class="min-w-0 flex-1">
					<h1 class="display-title text-ink-primary">
						{cafe.name}
					</h1>
					{#if cafe.description}
						<p class="mt-2 max-w-[65ch] text-sm leading-relaxed text-ink-secondary">
							{cafe.description}
						</p>
					{/if}
				</div>
			</div>

			<!-- Info Rating & Jam -->
			<div class="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 border-t border-border-hairline pt-3.5 lg:mt-5 lg:border-t-0 lg:pt-0">
				<span class="inline-flex items-center gap-1.5 text-sm font-bold text-ink-primary tabular-nums">
					<Star class="h-4 w-4 fill-star-filled text-star-filled" />
					<span>{cafe.google_rating.toFixed(1)}</span>
					<span class="text-xs font-medium text-ink-muted">
						({cafe.google_review_count} ulasan)
					</span>
				</span>

				<span class="inline-flex items-center gap-1 text-xs font-semibold text-ink-muted tabular-nums">
					<Clock class="h-3.5 w-3.5" />
					<span>{openStatus.todayHours}</span>
				</span>
			</div>

			{#if wifiSsid}
				<div class="mt-3 flex flex-wrap items-center gap-2">
					<div class="inline-flex min-w-0 max-w-full items-center gap-2 rounded-full bg-surface-featured px-3.5 py-1.5 text-xs text-ink-primary">
						<Wifi class="h-3.5 w-3.5 shrink-0 text-action-primary" />
						<span class="truncate font-bold">{wifiSsid}</span>
						{#if wifiPassword}
							<span class="shrink-0 text-ink-muted">·</span>
							<span class="font-mono-token truncate text-ink-secondary">{wifiPassword}</span>
							<button
								type="button"
								onclick={copyWifiPassword}
								class="motion-micro ml-0.5 inline-flex min-h-7 shrink-0 items-center gap-1 rounded-full bg-surface-card px-2.5 py-1 text-[11px] font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.96]"
							>
								{#if wifiCopied}
									<Check class="h-3 w-3 text-status-open-bg" />
									<span>Tersalin</span>
								{:else}
									<Copy class="h-3 w-3" />
									<span>Salin</span>
								{/if}
							</button>
						{/if}
					</div>
					<span class="sr-only" aria-live="polite">
						{wifiCopied ? 'Password Wi-Fi tersalin' : ''}
					</span>
				</div>
			{/if}
		</div>

		<!-- Action Pills: Reservasi, Google Maps, Instagram -->
		{#if reservationUrl || cafe.google_maps_url || instagramUrl}
			<div class="mt-4 flex flex-wrap items-center gap-2 lg:mt-0 lg:shrink-0 lg:justify-end">
				{#if reservationUrl}
					<a
						href={reservationUrl}
						target="_blank"
						rel="noopener noreferrer"
						class="motion-micro inline-flex min-h-11 items-center gap-1.5 rounded-full bg-action-primary px-4 py-2 text-xs font-extrabold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.97]"
					>
						<CalendarCheck class="h-4 w-4" />
						<span>Reservasi</span>
					</a>
				{/if}

				{#if cafe.google_maps_url}
					<a
						href={cafe.google_maps_url}
						target="_blank"
						rel="noopener noreferrer"
						onclick={() => onGmapsClick?.()}
						class="motion-micro inline-flex min-h-11 items-center gap-1.5 rounded-full bg-surface-subtle px-4 py-2 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover active:scale-[0.97]"
					>
						<MapPin class="h-4 w-4 text-action-destructive" />
						<span>Google Maps</span>
						<ExternalLink class="h-3.5 w-3.5 text-ink-muted" />
					</a>
				{/if}

				{#if instagramUrl}
					<a
						href={instagramUrl}
						target="_blank"
						rel="noopener noreferrer"
						class="motion-micro inline-flex min-h-11 items-center gap-1.5 rounded-full bg-surface-subtle px-4 py-2 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover active:scale-[0.97]"
					>
						<svg
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
							aria-hidden="true"
							class="h-4 w-4 text-action-primary"
						>
							<rect width="20" height="20" x="2" y="2" rx="5" ry="5" />
							<path d="M16 11.37A4 4 0 1 1 12.63 8 4 4 0 0 1 16 11.37z" />
							<line x1="17.5" x2="17.51" y1="6.5" y2="6.5" />
						</svg>
						<span>Instagram</span>
					</a>
				{/if}
			</div>
		{/if}
	</div>
</header>
