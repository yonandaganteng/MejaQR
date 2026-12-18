<script lang="ts">
	import { CheckCircle2, Clock, ExternalLink, MapPin, Star, XCircle } from '@lucide/svelte';
	import { resolveMediaUrl } from '#lib/api/client';
	import type { CafeProfile } from '#lib/api/types';
	import { computeOpenStatus } from '#lib/utils/open-status';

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
</script>

<header class="border-b border-border-hairline bg-surface-card">
	<!-- High-contrast top status bar for instant outdoor glanceability -->
	<div class="bg-surface-ink px-4 py-2.5 text-ink-on-dark">
		<div class="mx-auto flex max-w-lg items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<span
					class={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-bold ${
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
				<span class="text-xs font-medium text-ink-on-dark-muted">
					{openStatus.detailText}
				</span>
			</div>

			<span class="text-xs font-semibold text-ink-on-dark-muted tabular-nums">
				{openStatus.todayHours}
			</span>
		</div>
	</div>

	<!-- Asymmetric editorial brand identity -->
	<div class="mx-auto max-w-lg px-4 pt-5 pb-5">
		<div class="flex items-start gap-4">
			<img
				src={resolveMediaUrl(cafe.logo_url, '/images/kopi-senja-logo.svg')}
				alt={`Logo ${cafe.name}`}
				width="64"
				height="64"
				class="h-16 w-16 shrink-0 rounded-2xl border border-border-hairline bg-surface-ink object-cover shadow-card"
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

		<!-- Info & Google Maps row -->
		<div class="mt-4 flex flex-wrap items-center justify-between gap-2.5 border-t border-border-hairline pt-3.5">
			<div class="flex flex-wrap items-center gap-3">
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

			{#if cafe.google_maps_url}
				<a
					href={cafe.google_maps_url}
					target="_blank"
					rel="noopener noreferrer"
					onclick={() => onGmapsClick?.()}
					class="motion-micro inline-flex min-h-11 items-center gap-1.5 rounded-full border border-border-hairline bg-surface-card px-4 py-2 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97]"
				>
					<MapPin class="h-4 w-4 text-action-destructive" />
					<span>Google Maps</span>
					<ExternalLink class="h-3.5 w-3.5 text-ink-muted" />
				</a>
			{/if}
		</div>
	</div>
</header>
