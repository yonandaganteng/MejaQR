<script lang="ts">
	import { Sparkles } from '@lucide/svelte';
	import { resolveMediaUrl } from '#lib/api/client';
	import type { CafeProfile } from '#lib/api/types';

	interface Props {
		cafe: CafeProfile;
	}

	let { cafe }: Props = $props();

	let bannerUrl = $derived(resolveMediaUrl(cafe.promo_image_url));
	let hasImage = $derived(Boolean(bannerUrl));
	let displayTitle = $derived(cafe.promo_title.trim() || `Promo hari ini di ${cafe.name}`);
</script>

{#if cafe.promo_active}
	<section aria-label="Promo Kafe" class="mx-auto max-w-5xl px-4 pt-6 pb-2 md:px-6 lg:px-8">
		{#if hasImage}
			<article
				class="bg-latte-panel relative overflow-hidden rounded-3xl shadow-raised md:grid md:grid-cols-[1.15fr_1fr] md:items-stretch"
			>
				<img
					src={bannerUrl}
					alt={displayTitle}
					width="800"
					height="450"
					class="aspect-[16/9] max-h-56 w-full object-cover md:h-full md:max-h-72"
				/>

				<div class="promo-scrim absolute inset-0 flex flex-col justify-between p-5 md:static md:justify-center md:bg-none md:p-8">
					<div>
						<span
							class="inline-flex items-center gap-1.5 rounded-full bg-surface-card/95 px-3 py-1 text-xs font-extrabold text-action-primary shadow-card"
						>
							<Sparkles class="h-3.5 w-3.5" />
							<span>Promo Hari Ini</span>
						</span>
					</div>

					<div class="md:mt-4">
						<h2 class="text-xl font-extrabold leading-tight tracking-tight text-ink-on-dark md:text-2xl md:text-ink-primary">
							{displayTitle}
						</h2>
						{#if cafe.promo_description}
							<p class="mt-1.5 line-clamp-2 max-w-[65ch] text-xs leading-relaxed text-ink-on-dark-muted sm:text-sm md:mt-2.5 md:line-clamp-3 md:text-ink-secondary">
								{cafe.promo_description}
							</p>
						{/if}
					</div>
				</div>
			</article>
		{:else}
			<article
				class="bg-latte-panel rounded-3xl p-6 shadow-card md:flex md:items-center md:justify-between md:gap-8 md:p-8"
			>
				<div class="min-w-0 flex-1">
					<span
						class="inline-flex items-center gap-1.5 rounded-full bg-surface-card px-3 py-1 text-xs font-extrabold text-action-primary shadow-card"
					>
						<Sparkles class="h-3.5 w-3.5" />
						<span>Promo Hari Ini</span>
					</span>

					<h2 class="mt-3.5 text-xl font-extrabold leading-snug tracking-tight text-ink-primary md:text-2xl">
						{displayTitle}
					</h2>

					{#if cafe.promo_description}
						<p class="mt-2 max-w-[65ch] text-sm leading-relaxed text-ink-secondary">
							{cafe.promo_description}
						</p>
					{/if}
				</div>
			</article>
		{/if}
	</section>
{/if}
