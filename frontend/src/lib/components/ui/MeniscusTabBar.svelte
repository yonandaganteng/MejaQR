<script lang="ts">
	import type { Component } from 'svelte';

	export interface MeniscusTabItem {
		id: string;
		label: string;
		icon: Component<{ class?: string }>;
		badge?: number;
	}

	interface Props {
		tabs: MeniscusTabItem[];
		activeId: string;
		ariaLabel?: string;
		onSelect: (id: string) => void;
	}

	let { tabs, activeId, ariaLabel = 'Navigasi utama', onSelect }: Props = $props();

	const BAR_HEIGHT = 76;
	const Y_TOP = 18;
	const CORNER_R = 24;
	const BEAD_Y = 20;
	const BEAD_R = 20;
	const SPRING_OMEGA = 19; // Critically damped natural frequency (rad/s)

	let trackEl = $state<HTMLDivElement | null>(null);
	let trackWidth = $state(390);
	let reducedMotion = $state(false);

	// Spring animation state
	let beadX = $state(0);
	let beadVel = $state(0);
	let initialized = false;

	// Touch / pointer drag state
	let pointerActive = false;
	let isDragging = $state(false);
	let dragStartX = 0;
	let dragStartBeadX = 0;
	let suppressNextClick = false;

	let tabButtons = $state<(HTMLButtonElement | null)[]>([]);

	let activeIndex = $derived(
		Math.max(
			0,
			tabs.findIndex((t) => t.id === activeId)
		)
	);

	function slotCenterFor(index: number, width: number, count: number): number {
		if (count <= 0) return width / 2;
		const slotW = width / count;
		return slotW * index + slotW / 2;
	}

	let targetX = $derived(slotCenterFor(activeIndex, trackWidth, tabs.length));

	// Measure responsive track width & reduced-motion preference
	$effect(() => {
		if (typeof window === 'undefined') return;

		const mq = window.matchMedia('(prefers-reduced-motion: reduce)');
		reducedMotion = mq.matches;
		const onMotionChange = (ev: MediaQueryListEvent) => {
			reducedMotion = ev.matches;
		};
		mq.addEventListener('change', onMotionChange);

		let ro: ResizeObserver | null = null;
		if (trackEl) {
			trackWidth = trackEl.clientWidth || 390;
			ro = new ResizeObserver((entries) => {
				for (const entry of entries) {
					const w = entry.contentRect.width;
					if (w > 0) trackWidth = w;
				}
			});
			ro.observe(trackEl);
		}

		return () => {
			mq.removeEventListener('change', onMotionChange);
			ro?.disconnect();
		};
	});

	// Critically damped spring loop via requestAnimationFrame
	$effect(() => {
		const goal = targetX;
		if (isDragging) return;

		if (!initialized || reducedMotion) {
			initialized = true;
			beadX = goal;
			beadVel = 0;
			return;
		}

		if (Math.abs(beadX - goal) < 0.15 && Math.abs(beadVel) < 0.5) {
			beadX = goal;
			beadVel = 0;
			return;
		}

		let rafId = 0;
		let lastTime = performance.now();

		const step = (now: number) => {
			const dt = Math.min(0.032, Math.max(0.001, (now - lastTime) / 1000));
			lastTime = now;

			const displacement = beadX - goal;
			const accel = -SPRING_OMEGA * SPRING_OMEGA * displacement - 2 * SPRING_OMEGA * beadVel;

			beadVel += accel * dt;
			beadX += beadVel * dt;

			if (Math.abs(beadX - goal) < 0.15 && Math.abs(beadVel) < 0.5) {
				beadX = goal;
				beadVel = 0;
				return;
			}

			rafId = requestAnimationFrame(step);
		};

		rafId = requestAnimationFrame(step);
		return () => cancelAnimationFrame(rafId);
	});

	function buildMeniscusPath(w: number, h: number, cx: number, vel: number): string {
		const yTop = Y_TOP;
		const yBot = h - 2;
		const r = Math.min(CORNER_R, w / 4);
		const safeCx = Math.max(r + 10, Math.min(w - r - 10, cx));

		const spread = 43;
		const dip = 26 + Math.min(3.5, Math.abs(vel) * 0.0025);
		const innerShoulder = 17;

		const leftX = Math.max(r, safeCx - spread);
		const rightX = Math.min(w - r, safeCx + spread);
		const leftSpan = safeCx - leftX;
		const rightSpan = rightX - safeCx;

		const c1x = safeCx - leftSpan * 0.56;
		const c2x = safeCx - Math.min(innerShoulder, leftSpan * 0.68);
		const c3x = safeCx + Math.min(innerShoulder, rightSpan * 0.68);
		const c4x = safeCx + rightSpan * 0.56;

		return [
			`M 0 ${yTop + r}`,
			`Q 0 ${yTop} ${r} ${yTop}`,
			`L ${leftX.toFixed(2)} ${yTop}`,
			`C ${c1x.toFixed(2)} ${yTop} ${c2x.toFixed(2)} ${(yTop + dip).toFixed(2)} ${safeCx.toFixed(2)} ${(yTop + dip).toFixed(2)}`,
			`C ${c3x.toFixed(2)} ${(yTop + dip).toFixed(2)} ${c4x.toFixed(2)} ${yTop} ${rightX.toFixed(2)} ${yTop}`,
			`L ${(w - r).toFixed(2)} ${yTop}`,
			`Q ${w} ${yTop} ${w} ${yTop + r}`,
			`L ${w} ${yBot - r}`,
			`Q ${w} ${yBot} ${(w - r).toFixed(2)} ${yBot}`,
			`L ${r} ${yBot}`,
			`Q 0 ${yBot} 0 ${yBot - r}`,
			'Z'
		].join(' ');
	}

	let platePath = $derived(buildMeniscusPath(trackWidth, BAR_HEIGHT, beadX || targetX, beadVel));
	let beadScaleX = $derived(
		reducedMotion ? 1 : 1 + Math.min(0.14, Math.abs(beadVel) * 0.00018)
	);
	let beadScaleY = $derived(reducedMotion ? 1 : 1 - (beadScaleX - 1) * 0.45);
	let displayBeadX = $derived(beadX || targetX);

	function clampDragX(rawX: number): number {
		const minX = slotCenterFor(0, trackWidth, tabs.length);
		const maxX = slotCenterFor(tabs.length - 1, trackWidth, tabs.length);
		if (rawX < minX) return minX - (minX - rawX) * 0.28;
		if (rawX > maxX) return maxX + (rawX - maxX) * 0.28;
		return rawX;
	}

	function nearestTabIndex(x: number): number {
		if (tabs.length === 0) return 0;
		const slotW = trackWidth / tabs.length;
		const idx = Math.floor(x / slotW);
		return Math.max(0, Math.min(tabs.length - 1, idx));
	}

	function handlePointerDown(e: PointerEvent) {
		if (e.button !== 0 || !trackEl) return;
		pointerActive = true;
		isDragging = false;
		dragStartX = e.clientX;
		dragStartBeadX = displayBeadX;
		beadVel = 0;
	}

	function handlePointerMove(e: PointerEvent) {
		if (!pointerActive || !trackEl) return;
		const dx = e.clientX - dragStartX;
		if (!isDragging && Math.abs(dx) > 6) {
			isDragging = true;
			trackEl.setPointerCapture?.(e.pointerId);
		}
		if (isDragging) {
			const nextX = clampDragX(dragStartBeadX + dx);
			beadVel = (nextX - beadX) * 35;
			beadX = nextX;
		}
	}

	function finishPointer(e: PointerEvent) {
		if (!pointerActive) return;
		const wasDragging = isDragging;
		pointerActive = false;
		isDragging = false;

		if (trackEl?.hasPointerCapture?.(e.pointerId)) {
			trackEl.releasePointerCapture(e.pointerId);
		}

		if (wasDragging) {
			suppressNextClick = true;
			setTimeout(() => {
				suppressNextClick = false;
			}, 60);
			const targetIdx = nearestTabIndex(beadX);
			const chosen = tabs[targetIdx];
			if (chosen && chosen.id !== activeId) {
				onSelect(chosen.id);
			}
		}
	}

	// Attach touch/pointer drag listeners cleanly on trackEl
	$effect(() => {
		const el = trackEl;
		if (!el) return;

		el.addEventListener('pointerdown', handlePointerDown);
		el.addEventListener('pointermove', handlePointerMove);
		el.addEventListener('pointerup', finishPointer);
		el.addEventListener('pointercancel', finishPointer);

		return () => {
			el.removeEventListener('pointerdown', handlePointerDown);
			el.removeEventListener('pointermove', handlePointerMove);
			el.removeEventListener('pointerup', finishPointer);
			el.removeEventListener('pointercancel', finishPointer);
		};
	});

	function handleTabClick(id: string) {
		if (suppressNextClick) return;
		if (id !== activeId) {
			onSelect(id);
		}
	}

	function handleKeyDown(e: KeyboardEvent, currentIdx: number) {
		if (tabs.length === 0) return;
		let nextIdx: number | null = null;

		switch (e.key) {
			case 'ArrowRight':
				nextIdx = (currentIdx + 1) % tabs.length;
				break;
			case 'ArrowLeft':
				nextIdx = (currentIdx - 1 + tabs.length) % tabs.length;
				break;
			case 'Home':
				nextIdx = 0;
				break;
			case 'End':
				nextIdx = tabs.length - 1;
				break;
		}

		if (nextIdx !== null) {
			e.preventDefault();
			const target = tabs[nextIdx];
			if (target) {
				onSelect(target.id);
				tabButtons[nextIdx]?.focus();
			}
		}
	}
</script>

<nav
	aria-label={ariaLabel}
	class="pointer-events-none fixed bottom-4 left-1/2 z-30 w-[calc(100%-1.5rem)] max-w-[460px] -translate-x-1/2 pb-[env(safe-area-inset-bottom)]"
>
	<div
		bind:this={trackEl}
		class="meniscus-shell pointer-events-auto relative mx-auto select-none"
	>
		<!-- Parametric Liquid Meniscus SVG Surface & Bead -->
		<svg
			width={trackWidth}
			height={BAR_HEIGHT}
			viewBox={`0 0 ${trackWidth} ${BAR_HEIGHT}`}
			aria-hidden="true"
			class="pointer-events-none block h-full w-full overflow-visible"
		>
			<defs>
				<linearGradient id="meniscus-plate-grad" x1="0" y1="0" x2="0" y2="1">
					<stop offset="0%" stop-color="var(--color-meniscus-plate-hi)" />
					<stop offset="100%" stop-color="var(--color-meniscus-plate-lo)" />
				</linearGradient>

				<linearGradient id="meniscus-bead-grad" x1="0" y1="0" x2="0" y2="1">
					<stop offset="0%" stop-color="var(--color-meniscus-bead)" />
					<stop offset="100%" stop-color="var(--color-meniscus-bead-lo)" />
				</linearGradient>
			</defs>

			<!-- Liquid Plate with concave socket -->
			<path
				d={platePath}
				fill="url(#meniscus-plate-grad)"
				stroke="var(--color-meniscus-rim)"
				stroke-width="1.25"
			/>

			<!-- Floating Caramel Espresso Bead -->
			<g
				transform={`translate(${displayBeadX.toFixed(2)}, ${BEAD_Y}) scale(${beadScaleX.toFixed(3)}, ${beadScaleY.toFixed(3)})`}
			>
				<circle
					cx="0"
					cy="0"
					r={BEAD_R}
					fill="url(#meniscus-bead-grad)"
					stroke="var(--color-meniscus-rim)"
					stroke-opacity="0.45"
					stroke-width="1"
				/>
			</g>
		</svg>

		<!-- Interactive Tab Buttons Overlay -->
		<div
			role="tablist"
			aria-label={ariaLabel}
			class="absolute inset-0 grid"
			style={`grid-template-columns: repeat(${tabs.length}, minmax(0, 1fr));`}
		>
			{#each tabs as tab, idx (tab.id)}
				{@const IconComponent = tab.icon}
				{@const slotW = trackWidth / Math.max(1, tabs.length)}
				{@const slotX = slotCenterFor(idx, trackWidth, tabs.length)}
				{@const proximity = Math.max(0, 1 - Math.abs(displayBeadX - slotX) / (slotW * 0.65))}
				{@const inBead = proximity > 0.52}
				{@const isSelected = tab.id === activeId}
				{@const iconRiseY = (1 - proximity) * 15}
				{@const iconScale = 1 + proximity * 0.08}

				<button
					bind:this={tabButtons[idx]}
					type="button"
					role="tab"
					aria-selected={isSelected}
					tabindex={isSelected ? 0 : -1}
					onclick={() => handleTabClick(tab.id)}
					onkeydown={(e) => handleKeyDown(e, idx)}
					class="meniscus-tab-btn relative h-full w-full cursor-pointer select-none"
				>
					<span
						class={`meniscus-icon-slot absolute top-0 left-1/2 flex h-10 w-10 items-center justify-center ${
							inBead ? 'text-ink-on-dark' : 'text-ink-secondary'
						}`}
						style={`transform: translate(-50%, ${iconRiseY.toFixed(2)}px) scale(${iconScale.toFixed(3)});`}
					>
						<IconComponent class="h-5 w-5" />

						{#if tab.badge && tab.badge > 0}
							<span
								class="absolute top-0.5 right-0 flex h-4 min-w-4 items-center justify-center rounded-full bg-action-destructive px-1 text-[10px] font-extrabold text-ink-on-dark tabular-nums"
							>
								{tab.badge}
							</span>
						{/if}
					</span>

					<span
						class={`meniscus-tab-label absolute inset-x-1 bottom-2 mx-auto w-fit rounded-full px-2 py-0.5 text-[11px] leading-none tracking-tight motion-micro ${
							isSelected
								? 'font-extrabold text-ink-primary'
								: 'font-semibold text-ink-secondary'
						}`}
					>
						{tab.label}
					</span>
				</button>
			{/each}
		</div>
	</div>
</nav>
