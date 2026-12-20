<script lang="ts">
	import { AlertCircle, CheckCircle2, ExternalLink, Send, Star } from '@lucide/svelte';
	import { ApiError, submitInternalReview, trackAnalyticsEvent } from '#lib/api/client';
	import type { CafeProfile } from '#lib/api/types';
	import { safeExternalUrl } from '#lib/utils/social';

	interface Props {
		cafe: CafeProfile;
	}

	let { cafe }: Props = $props();

	let selectedRating = $state<number>(0);
	let hoverRating = $state<number>(0);
	let comment = $state('');
	let customerName = $state('');
	let customerContact = $state('');
	let submitting = $state(false);
	let submitted = $state(false);
	let formError = $state('');

	let activeRating = $derived(hoverRating || selectedRating);
	let isPositive = $derived(selectedRating >= 4);
	let isNegative = $derived(selectedRating >= 1 && selectedRating <= 3);
	let reviewUrl = $derived(
		safeExternalUrl(cafe.google_review_url) || safeExternalUrl(cafe.google_maps_url)
	);

	function chooseRating(star: number) {
		selectedRating = star;
		submitted = false;
		formError = '';
	}

	async function handleInternalReviewSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!comment.trim()) {
			formError = 'Tulis singkat aja ya biar bisa langsung kami beresin.';
			return;
		}

		formError = '';
		submitting = true;
		try {
			await submitInternalReview(cafe.slug, {
				rating: selectedRating,
				comment: comment.trim(),
				customer_name: customerName.trim(),
				customer_contact: customerContact.trim()
			});
			submitted = true;
			comment = '';
			customerName = '';
			customerContact = '';
		} catch (err) {
			formError =
				err instanceof ApiError ? err.message : 'Belum kekirim nih. Coba sebentar lagi ya.';
		} finally {
			submitting = false;
		}
	}
</script>

<section
	aria-label="Quick Review"
	class="rounded-3xl bg-surface-card p-5 shadow-card sm:p-6"
>
	<div class="flex flex-col items-start text-left">
		<h2 class="text-lg font-extrabold text-ink-primary">
			Gimana mampirnya hari ini?
		</h2>
		<p class="mt-1.5 max-w-[65ch] text-xs leading-relaxed text-ink-secondary">
			Ketuk bintangnya, nggak sampai 10 detik.
		</p>

		<!-- 5-Star Selector (44-48px touch targets) -->
		<div class="mt-5 flex w-full items-center justify-between gap-1.5 sm:justify-start sm:gap-3">
			{#each [1, 2, 3, 4, 5] as star (star)}
				<button
					type="button"
					aria-label={`Beri ${star} bintang`}
					aria-pressed={selectedRating === star}
					onmouseenter={() => (hoverRating = star)}
					onmouseleave={() => (hoverRating = 0)}
					onclick={() => chooseRating(star)}
					class={`motion-micro flex h-11 w-11 items-center justify-center rounded-full active:scale-95 sm:h-12 sm:w-12 ${
						selectedRating === star
							? 'bg-surface-featured shadow-card'
							: 'bg-surface-page hover:bg-surface-subtle'
					}`}
				>
					<Star
						class={`h-6 w-6 motion-micro ${
							star <= activeRating
								? 'fill-star-filled text-star-filled'
								: 'text-star-empty'
						}`}
					/>
				</button>
			{/each}
		</div>
	</div>

	<!-- Rating 4-5: Google Maps Review CTA -->
	{#if isPositive}
		<div
			class="animate-sheet-in mt-6 rounded-2xl border border-status-open-border bg-status-open-soft p-4"
			aria-live="polite"
		>
			<div class="flex items-start gap-2.5">
				<CheckCircle2 class="mt-0.5 h-5 w-5 shrink-0 text-status-open-ink" />
				<div>
					<p class="text-sm font-bold text-status-open-ink">
						Makasih banyak buat {selectedRating} bintangnya!
					</p>
					<p class="mt-1 max-w-[65ch] text-xs leading-relaxed text-status-open-ink">
						Kalau berkenan, bantu tinggalin ulasan singkat buat {cafe.name} di Google Maps ya.
					</p>
				</div>
			</div>
			{#if reviewUrl}
				<a
					href={reviewUrl}
					target="_blank"
					rel="noopener noreferrer"
					onclick={() =>
						trackAnalyticsEvent(cafe.slug, {
							event_type: 'review_redirect',
							metadata: { rating: selectedRating }
						})}
					class="motion-micro mt-4 inline-flex min-h-11 w-full items-center justify-center gap-2 rounded-full bg-action-whatsapp px-4 py-2.5 text-sm font-extrabold text-ink-on-dark shadow-card hover:bg-action-whatsapp-hover active:scale-[0.98]"
				>
					<span>Ulas di Google Maps</span>
					<ExternalLink class="h-4 w-4" />
				</a>
			{/if}
		</div>
	{/if}

	<!-- Rating 1-3: Internal Feedback Form -->
	{#if isNegative}
		{#if submitted}
			<div
				class="animate-sheet-in mt-6 rounded-2xl border border-status-open-border bg-status-open-soft p-4"
				aria-live="polite"
			>
				<div class="flex items-start gap-2.5">
					<CheckCircle2 class="mt-0.5 h-5 w-5 shrink-0 text-status-open-ink" />
					<div>
						<p class="text-sm font-bold text-status-open-ink">
							Udah masuk ke pemilik kafe.
						</p>
						<p class="mt-1 text-xs text-status-open-ink">
							Makasih ya udah mau kasih tau langsung.
						</p>
					</div>
				</div>
			</div>
		{:else}
			<form
				onsubmit={handleInternalReviewSubmit}
				class="animate-sheet-in mt-6 space-y-4 border-t border-border-hairline pt-5"
			>
				<div>
					<p class="text-sm font-bold text-ink-primary">
						Ada masukan buat kami? Ceritain di sini.
					</p>
					<p class="mt-0.5 max-w-[65ch] text-xs leading-relaxed text-ink-secondary">
						Pesan ini langsung dibaca pemilik kafe, jadi nggak usah sungkan.
					</p>
				</div>

				<div>
					<label for="review-comment" class="block text-xs font-bold text-ink-secondary">
						Ceritain di sini *
					</label>
					<textarea
						id="review-comment"
						rows="3"
						aria-invalid={Boolean(formError)}
						bind:value={comment}
						placeholder="Contoh: Kopinya kurang dingin, meja pojok belum sempat dilap..."
						class={`motion-micro mt-1.5 w-full rounded-2xl border bg-surface-page px-4 py-3 text-sm text-ink-primary placeholder:text-ink-muted focus:border-action-primary ${
							formError ? 'border-action-destructive' : 'border-border-hairline'
						}`}
					></textarea>
					{#if formError}
						<p
							role="alert"
							class="mt-1.5 inline-flex items-center gap-1 text-xs font-semibold text-action-destructive"
						>
							<AlertCircle class="h-3.5 w-3.5" />
							<span>{formError}</span>
						</p>
					{/if}
				</div>

				<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
					<div>
						<label for="review-name" class="block text-xs font-semibold text-ink-secondary">
							Nama (opsional)
						</label>
						<input
							id="review-name"
							type="text"
							bind:value={customerName}
							placeholder="Nama kamu"
							class="motion-micro mt-1 h-11 w-full rounded-2xl border border-border-hairline bg-surface-page px-4 text-sm text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
						/>
					</div>
					<div>
						<label for="review-contact" class="block text-xs font-semibold text-ink-secondary">
							WA atau IG (opsional)
						</label>
						<input
							id="review-contact"
							type="text"
							bind:value={customerContact}
							placeholder="0812..."
							class="motion-micro mt-1 h-11 w-full rounded-2xl border border-border-hairline bg-surface-page px-4 text-sm text-ink-primary placeholder:text-ink-muted focus:border-action-primary"
						/>
					</div>
				</div>

				<button
					type="submit"
					disabled={submitting}
					aria-busy={submitting}
					class="motion-micro inline-flex min-h-11 w-full items-center justify-center gap-2 rounded-full bg-action-primary px-4 py-3 text-sm font-bold text-ink-on-dark shadow-card hover:bg-action-primary-hover active:scale-[0.98]"
				>
					<Send class="h-4 w-4" />
					<span>{submitting ? 'Mengirim...' : 'Kirim ke Kafe'}</span>
				</button>
			</form>
		{/if}
	{/if}
</section>
