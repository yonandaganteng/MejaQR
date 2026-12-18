<script lang="ts">
	import { AlertCircle, CheckCircle2, ExternalLink, Send, Star } from '@lucide/svelte';
	import { ApiError, submitInternalReview, trackAnalyticsEvent } from '#lib/api/client';
	import type { CafeProfile } from '#lib/api/types';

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

	function chooseRating(star: number) {
		selectedRating = star;
		submitted = false;
		formError = '';
	}

	async function handleInternalReviewSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!comment.trim()) {
			formError = 'Tuliskan sedikit masukan agar kami bisa segera menindaklanjuti.';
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
				err instanceof ApiError ? err.message : 'Gagal mengirim masukan. Coba beberapa saat lagi.';
		} finally {
			submitting = false;
		}
	}
</script>

<section
	aria-label="Quick Review"
	class="rounded-2xl border border-border-hairline bg-surface-card p-5 shadow-card"
>
	<div class="flex flex-col items-start text-left">
		<p class="text-xs font-extrabold uppercase tracking-wider text-action-accent">
			Ulasan Singkat
		</p>
		<h2 class="mt-1 text-lg font-extrabold text-ink-primary">
			Bagaimana pengalamanmu hari ini?
		</h2>
		<p class="mt-1 max-w-[65ch] text-xs leading-relaxed text-ink-secondary">
			Ketuk bintang di bawah untuk memberi penilaian langsung.
		</p>

		<!-- 5-Star Selector (48x48px touch targets) -->
		<div class="mt-4 flex w-full items-center justify-between gap-2 sm:justify-start sm:gap-3">
			{#each [1, 2, 3, 4, 5] as star (star)}
				<button
					type="button"
					aria-label={`Beri ${star} bintang`}
					aria-pressed={selectedRating === star}
					onmouseenter={() => (hoverRating = star)}
					onmouseleave={() => (hoverRating = 0)}
					onclick={() => chooseRating(star)}
					class={`motion-micro flex h-12 w-12 items-center justify-center rounded-full border active:scale-95 ${
						selectedRating === star
							? 'border-border-featured bg-surface-featured shadow-card'
							: 'border-border-hairline bg-surface-card shadow-card hover:bg-surface-subtle'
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
			class="animate-sheet-in mt-5 rounded-2xl border border-status-open-border bg-status-open-soft p-4"
			aria-live="polite"
		>
			<div class="flex items-start gap-2.5">
				<CheckCircle2 class="mt-0.5 h-5 w-5 shrink-0 text-status-open-ink" />
				<div>
					<p class="text-sm font-bold text-status-open-ink">
						Terima kasih atas {selectedRating} bintangnya!
					</p>
					<p class="mt-1 text-xs leading-relaxed text-status-open-ink">
						Bantu tim {cafe.name} dengan membagikan ulasan singkat di Google Maps.
					</p>
				</div>
			</div>
			<a
				href={cafe.google_review_url || cafe.google_maps_url}
				target="_blank"
				rel="noopener noreferrer"
				onclick={() =>
					trackAnalyticsEvent(cafe.slug, {
						event_type: 'review_redirect',
						metadata: { rating: selectedRating }
					})}
				class="motion-micro mt-3.5 inline-flex min-h-11 w-full items-center justify-center gap-2 rounded-full bg-action-whatsapp px-4 py-2.5 text-sm font-extrabold text-ink-on-dark shadow-card hover:bg-action-whatsapp-hover active:scale-[0.98]"
			>
				<span>Tulis Ulasan di Google Maps</span>
				<ExternalLink class="h-4 w-4" />
			</a>
		</div>
	{/if}

	<!-- Rating 1-3: Internal Feedback Form -->
	{#if isNegative}
		{#if submitted}
			<div
				class="animate-sheet-in mt-5 rounded-2xl border border-status-open-border bg-status-open-soft p-4"
				aria-live="polite"
			>
				<div class="flex items-start gap-2.5">
					<CheckCircle2 class="mt-0.5 h-5 w-5 shrink-0 text-status-open-ink" />
					<div>
						<p class="text-sm font-bold text-status-open-ink">
							Masukanmu sudah diterima langsung oleh owner.
						</p>
						<p class="mt-1 text-xs text-status-open-ink">
							Terima kasih sudah membantu kami menjaga kualitas layanan.
						</p>
					</div>
				</div>
			</div>
		{:else}
			<form
				onsubmit={handleInternalReviewSubmit}
				class="animate-sheet-in mt-5 space-y-3 border-t border-border-hairline pt-4"
			>
				<div>
					<p class="text-sm font-bold text-ink-primary">
						Maaf jika ada yang kurang berkenan
					</p>
					<p class="text-xs text-ink-secondary">
						Kirim masukan langsung ke tim internal kami agar segera diperbaiki.
					</p>
				</div>

				<div>
					<label for="review-comment" class="block text-xs font-bold text-ink-primary">
						Masukan atau Saran *
					</label>
					<textarea
						id="review-comment"
						rows="3"
						aria-invalid={Boolean(formError)}
						bind:value={comment}
						placeholder="Contoh: Minuman kurang dingin, meja belum sempat dilap..."
						class={`mt-1.5 w-full rounded-xl border bg-surface-card px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-ink-primary ${
							formError ? 'border-action-destructive' : 'border-border-strong'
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

				<div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
					<div>
						<label for="review-name" class="block text-xs font-semibold text-ink-secondary">
							Nama (opsional)
						</label>
						<input
							id="review-name"
							type="text"
							bind:value={customerName}
							placeholder="Nama kamu"
							class="mt-1 h-11 w-full rounded-xl border border-border-strong bg-surface-card px-3.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-ink-primary"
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
							class="mt-1 h-11 w-full rounded-xl border border-border-strong bg-surface-card px-3.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-ink-primary"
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
					<span>{submitting ? 'Mengirim...' : 'Kirim Masukan ke Kafe'}</span>
				</button>
			</form>
		{/if}
	{/if}
</section>
