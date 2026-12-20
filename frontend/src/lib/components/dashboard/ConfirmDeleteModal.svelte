<script lang="ts">
	import { AlertCircle, Trash2, X } from '@lucide/svelte';

	interface Props {
		open: boolean;
		title: string;
		message: string;
		confirmLabel?: string;
		busy?: boolean;
		error?: string;
		onConfirm: () => void;
		onCancel: () => void;
	}

	let {
		open,
		title,
		message,
		confirmLabel = 'Hapus',
		busy = false,
		error = '',
		onConfirm,
		onCancel
	}: Props = $props();

	function handleKeydown(e: KeyboardEvent) {
		if (!open) return;
		if (e.key === 'Escape' && !busy) {
			e.preventDefault();
			onCancel();
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label="Batal hapus"
			disabled={busy}
			onclick={onCancel}
			class="fixed inset-0 bg-surface-scrim"
		></button>

		<div
			role="alertdialog"
			aria-modal="true"
			aria-labelledby="confirm-delete-title"
			aria-describedby="confirm-delete-desc"
			class="animate-sheet-in relative z-10 w-full max-w-sm rounded-3xl bg-surface-card p-6 shadow-floating"
		>
			<div class="flex items-start justify-between gap-3">
				<div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-status-closed-soft text-action-destructive">
					<Trash2 class="h-5 w-5" />
				</div>
				<button
					type="button"
					aria-label="Tutup"
					disabled={busy}
					onclick={onCancel}
					class="motion-micro flex h-9 w-9 items-center justify-center rounded-full text-ink-muted hover:bg-surface-subtle hover:text-ink-primary"
				>
					<X class="h-4 w-4" />
				</button>
			</div>

			<h2 id="confirm-delete-title" class="mt-4 text-base font-extrabold text-ink-primary">
				{title}
			</h2>
			<p id="confirm-delete-desc" class="mt-1.5 text-sm leading-relaxed text-ink-secondary">
				{message}
			</p>

			{#if error}
				<div
					role="alert"
					class="mt-4 flex items-start gap-2 rounded-2xl bg-status-closed-soft px-3.5 py-2.5 text-xs font-semibold text-status-closed-ink"
				>
					<AlertCircle class="mt-0.5 h-4 w-4 shrink-0" />
					<span>{error}</span>
				</div>
			{/if}

			<div class="mt-6 flex items-center justify-end gap-2.5">
				<button
					type="button"
					disabled={busy}
					onclick={onCancel}
					class="motion-micro min-h-11 rounded-full bg-surface-subtle px-5 py-2.5 text-xs font-bold text-ink-primary hover:bg-surface-subtle-hover active:scale-[0.98]"
				>
					Batal
				</button>
				<button
					type="button"
					disabled={busy}
					aria-busy={busy}
					onclick={onConfirm}
					class="motion-micro min-h-11 rounded-full bg-action-destructive px-5 py-2.5 text-xs font-extrabold text-ink-on-dark shadow-card hover:bg-action-destructive-hover active:scale-[0.98]"
				>
					{busy ? 'Menghapus...' : confirmLabel}
				</button>
			</div>
		</div>
	</div>
{/if}
