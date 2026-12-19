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
	<section aria-label="Promo Kafe" class="mx-auto max-w-6xl px-4 pb-6 md:px-6 lg:px-8 lg:pb-8">
		{#if hasImage}
			<article
				class="bg-latte-panel overflow-hidden rounded-3xl shadow-card md:grid md:grid-cols-[1fr_1.1fr] md:items-stretch"
			>
				<div class="flex flex-col justify-center p-6 sm:p-8 lg:p-10">
					<div>
						<span
							class="inline-flex items-center gap-1.5 rounded-full bg-surface-card px-3.5 py-1 text-xs font-extrabold text-action-primary shadow-card"
						>
							<Sparkles class="h-3.5 w-3.5" />
							<span>Promo Hari Ini</span>
						</span>
					</div>

					<h2 class="mt-4 text-2xl font-extrabold leading-[1.14] tracking-tight text-ink-primary sm:text-3xl">
						{displayTitle}
					</h2>

					{#if cafe.promo_description}
						<p class="mt-3 max-w-[46ch] text-sm leading-relaxed text-ink-secondary">
							{cafe.promo_description}
						</p>
					{/if}
				</div>

				<div class="overflow-hidden bg-surface-subtle">
					<img
						src={bannerUrl}
						alt={displayTitle}
						width="800"
						height="450"
						class="aspect-video w-full object-cover md:aspect-auto md:h-full md:min-h-64"
					/>
				</div>
			</article>
		{:else}
			<article
				class="bg-latte-panel rounded-3xl p-6 shadow-card sm:p-8 lg:p-10"
			>
				<span
					class="inline-flex items-center gap-1.5 rounded-full bg-surface-card px-3.5 py-1 text-xs font-extrabold text-action-primary shadow-card"
				>
					<Sparkles class="h-3.5 w-3.5" />
					<span>Promo Hari Ini</span>
				</span>

				<h2 class="mt-4 max-w-2xl text-2xl font-extrabold leading-[1.14] tracking-tight text-ink-primary sm:text-3xl">
					{displayTitle}
				</h2>

				{#if cafe.promo_description}
					<p class="mt-3 max-w-[56ch] text-sm leading-relaxed text-ink-secondary">
						{cafe.promo_description}
					</p>
				{/if}
			</article>
		{/if}
	</section>
{/if}
