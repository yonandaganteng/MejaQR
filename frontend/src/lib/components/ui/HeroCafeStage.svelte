<script lang="ts">
	import { Check, QrCode, Smartphone, Sparkles, ToggleRight } from '@lucide/svelte';
	import type { Component } from 'svelte';

	interface HotspotItem {
		id: string;
		index: string;
		title: string;
		shortLabel: string;
		description: string;
		leftPct: number;
		topPct: number;
		alignLabel: 'left' | 'right';
		icon: Component<{ class?: string }>;
	}

	interface PresetItem {
		id: string;
		label: string;
		spotIds: string[];
	}

	const hotspots: HotspotItem[] = [
		{
			id: 'menu-qr',
			index: '1',
			title: 'Menu Digital QR',
			shortLabel: 'Menu QR',
			description: 'Papan menu kertas diganti katalog foto rapi, scan sekali langsung kebuka.',
			leftPct: 18,
			topPct: 76,
			alignLabel: 'right',
			icon: Smartphone
		},
		{
			id: 'promo-wifi',
			index: '2',
			title: 'Hero Promo & Wi-Fi',
			shortLabel: 'Promo & Wi-Fi',
			description: 'Sorot promo harian dan bagikan password Wi-Fi dengan tombol salin 1-klik.',
			leftPct: 63,
			topPct: 52,
			alignLabel: 'left',
			icon: Sparkles
		},
		{
			id: 'stok-kasir',
			index: '3',
			title: 'Stok 1-Klik Kasir',
			shortLabel: 'Stok 1-Klik',
			description: 'Menu habis di tengah shift? Geser statusnya langsung dari HP kasir.',
			leftPct: 72,
			topPct: 69,
			alignLabel: 'left',
			icon: ToggleRight
		},
		{
			id: 'reservasi-qr',
			index: '4',
			title: 'Reservasi WA & QR Cetak',
			shortLabel: 'Reservasi & QR',
			description: 'Terima reservasi lewat WhatsApp dan unduh QR PNG/SVG sekali cetak.',
			leftPct: 88,
			topPct: 76,
			alignLabel: 'left',
			icon: QrCode
		}
	];

	const presets: PresetItem[] = [
		{
			id: 'all',
			label: 'Semua fitur',
			spotIds: ['menu-qr', 'promo-wifi', 'stok-kasir', 'reservasi-qr']
		},
		{
			id: 'kopi',
			label: 'Kedai Kopi',
			spotIds: ['menu-qr', 'promo-wifi', 'stok-kasir']
		},
		{
			id: 'resto',
			label: 'Kafe & Resto',
			spotIds: ['menu-qr', 'promo-wifi', 'reservasi-qr']
		},
		{
			id: 'takeaway',
			label: 'Takeaway',
			spotIds: ['menu-qr', 'stok-kasir', 'reservasi-qr']
		}
	];

	let selectedIds = $state<string[]>([...presets[0].spotIds]);
	let focusedId = $state<string>(hotspots[0].id);

	function setsEqual(a: string[], b: string[]): boolean {
		if (a.length !== b.length) return false;
		return b.every((item) => a.includes(item));
	}

	let activePresetId = $derived(
		presets.find((preset) => setsEqual(selectedIds, preset.spotIds))?.id ?? ''
	);

	let focusedSpot = $derived(
		hotspots.find((spot) => spot.id === focusedId) ?? hotspots[0]
	);

	function selectPreset(preset: PresetItem) {
		selectedIds = [...preset.spotIds];
		if (preset.spotIds.length > 0 && !preset.spotIds.includes(focusedId)) {
			focusedId = preset.spotIds[0];
		}
	}

	function toggleHotspot(spotId: string) {
		focusedId = spotId;
		if (selectedIds.includes(spotId)) {
			selectedIds = selectedIds.filter((id) => id !== spotId);
		} else {
			selectedIds = [...selectedIds, spotId];
		}
	}
</script>

<div class="w-full space-y-3.5">
	<!-- Stage Top Bar: Prompt + Preset Pills -->
	<div class="flex flex-col gap-2.5 sm:flex-row sm:items-center sm:justify-between">
		<p class="font-mono-token text-[11px] font-bold uppercase tracking-[0.14em] text-hero-ink-muted">
			Cocok untuk kafemu?
		</p>

		<div
			role="group"
			aria-label="Filter kebutuhan kafe"
			class="flex flex-wrap items-center gap-1.5"
		>
			{#each presets as preset (preset.id)}
				{@const isActive = activePresetId === preset.id}
				<button
					type="button"
					aria-pressed={isActive}
					onclick={() => selectPreset(preset)}
					class={`motion-micro cursor-pointer rounded-full px-3 py-1.5 text-[11px] font-bold active:scale-[0.97] ${
						isActive
							? 'bg-hero-accent text-hero-bg shadow-card'
							: 'border border-hero-border bg-hero-surface text-hero-ink-muted hover:text-ink-on-dark'
					}`}
				>
					{preset.label}
				</button>
			{/each}
		</div>
	</div>

	<!-- Framed Cafe Photo Stage with Ruler Ticks -->
	<div class="overflow-hidden rounded-xl border border-hero-border bg-hero-surface shadow-floating">
		<!-- Top Ruler Scale -->
		<div class="flex items-stretch border-b border-hero-border">
			<div class="w-5 shrink-0 border-r border-hero-border bg-hero-bg"></div>
			<div class="relative h-5 flex-1 overflow-hidden bg-hero-bg">
				<div aria-hidden="true" class="hero-ruler-top h-2.5 w-full opacity-75"></div>
				<div
					aria-hidden="true"
					class="font-mono-token pointer-events-none absolute inset-x-2 bottom-0 flex justify-between text-[9px] leading-none text-hero-ink-muted/70 tabular-nums"
				>
					<span>00</span>
					<span>25</span>
					<span>50</span>
					<span>75</span>
					<span>100</span>
				</div>
			</div>
		</div>

		<div class="flex items-stretch">
			<!-- Left Ruler Scale -->
			<div class="relative w-5 shrink-0 overflow-hidden border-r border-hero-border bg-hero-bg">
				<div aria-hidden="true" class="hero-ruler-left h-full w-2.5 opacity-75"></div>
			</div>

			<!-- Cafe Interior Photo + Interactive Hotspots -->
			<div class="relative min-w-0 flex-1 overflow-hidden bg-hero-bg">
				<img
					src="/images/hero-cafe.jpg"
					alt="Interior kafe lokal dengan papan menu, papan promo hitam, mesin espresso, dan area kasir"
					width="1600"
					height="1000"
					class="aspect-[16/10] w-full object-cover"
				/>

				<div aria-hidden="true" class="hero-vignette pointer-events-none absolute inset-0"></div>

				{#each hotspots as spot (spot.id)}
					{@const isSelected = selectedIds.includes(spot.id)}
					{@const isFocused = focusedId === spot.id}
					<div
						class="absolute z-10 -translate-x-1/2 -translate-y-1/2"
						style={`left: ${spot.leftPct}%; top: ${spot.topPct}%;`}
					>
						<button
							type="button"
							aria-pressed={isSelected}
							aria-label={`${spot.title}: ${isSelected ? 'aktif' : 'nonaktif'}`}
							onclick={() => toggleHotspot(spot.id)}
							class={`motion-micro group relative flex h-8 w-8 cursor-pointer items-center justify-center rounded-full text-xs font-extrabold tabular-nums active:scale-95 ${
								isSelected
									? 'bg-hero-accent text-hero-bg shadow-raised ring-4 ring-hero-accent/25'
									: 'border border-hero-border bg-hero-bg/80 text-ink-on-dark hover:bg-hero-surface'
							} ${isFocused ? 'scale-110' : ''}`}
						>
							{#if isSelected}
								<Check class="h-3.5 w-3.5" />
							{:else}
								<span>{spot.index}</span>
							{/if}

							<span
								class={`pointer-events-none absolute hidden whitespace-nowrap rounded-full px-2.5 py-1 text-[10px] font-bold shadow-card sm:block ${
									spot.alignLabel === 'right' ? 'left-full ml-2' : 'right-full mr-2'
								} ${
									isSelected
										? 'bg-hero-bg/92 text-ink-on-dark ring-1 ring-hero-accent/50'
										: 'bg-hero-bg/80 text-hero-ink-muted ring-1 ring-hero-border'
								}`}
							>
								{spot.shortLabel}
							</span>
						</button>
					</div>
				{/each}
			</div>
		</div>

		<!-- Bottom Hardware-Style Inspector Bar -->
		<div class="flex flex-col gap-2 border-t border-hero-border bg-hero-bg px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
			<div class="flex min-w-0 items-center gap-3">
				<span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-hero-surface text-hero-accent">
					<focusedSpot.icon class="h-4 w-4" />
				</span>
				<div class="min-w-0">
					<p class="truncate text-xs font-extrabold text-ink-on-dark">{focusedSpot.title}</p>
					<p class="truncate text-[11px] text-hero-ink-muted sm:whitespace-normal">
						{focusedSpot.description}
					</p>
				</div>
			</div>

			<span class="font-mono-token shrink-0 rounded-full border border-hero-border bg-hero-surface px-2.5 py-1 text-[10px] font-bold text-hero-accent tabular-nums">
				{selectedIds.length} / {hotspots.length} aktif
			</span>
		</div>
	</div>
</div>
