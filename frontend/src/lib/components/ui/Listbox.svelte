<script lang="ts">
	import { Check, ChevronDown } from '@lucide/svelte';

	export interface ListboxOption {
		value: string;
		label: string;
	}

	interface Props {
		id: string;
		label: string;
		options: ListboxOption[];
		value: string;
		placeholder?: string;
		disabled?: boolean;
		error?: string;
		onChange: (value: string) => void;
	}

	let {
		id,
		label,
		options,
		value,
		placeholder = 'Pilih opsi',
		disabled = false,
		error = '',
		onChange
	}: Props = $props();

	let isOpen = $state(false);
	let activeIndex = $state(0);
	let containerRef = $state<HTMLDivElement | null>(null);
	let triggerRef = $state<HTMLButtonElement | null>(null);

	let selectedOption = $derived(options.find((opt) => opt.value === value) ?? null);
	let listboxId = $derived(`${id}-listbox`);
	let labelId = $derived(`${id}-label`);

	function syncActiveIndex() {
		const idx = options.findIndex((opt) => opt.value === value);
		activeIndex = idx >= 0 ? idx : 0;
	}

	function openMenu() {
		if (disabled || options.length === 0) return;
		syncActiveIndex();
		isOpen = true;
	}

	function closeMenu(returnFocus = false) {
		isOpen = false;
		if (returnFocus) {
			triggerRef?.focus();
		}
	}

	function selectOption(opt: ListboxOption) {
		onChange(opt.value);
		closeMenu(true);
	}

	function handleTriggerKeydown(e: KeyboardEvent) {
		if (disabled) return;

		if (!isOpen) {
			if (['Enter', ' ', 'ArrowDown', 'ArrowUp'].includes(e.key)) {
				e.preventDefault();
				openMenu();
			}
			return;
		}

		switch (e.key) {
			case 'ArrowDown':
				e.preventDefault();
				activeIndex = (activeIndex + 1) % options.length;
				break;
			case 'ArrowUp':
				e.preventDefault();
				activeIndex = (activeIndex - 1 + options.length) % options.length;
				break;
			case 'Home':
				e.preventDefault();
				activeIndex = 0;
				break;
			case 'End':
				e.preventDefault();
				activeIndex = options.length - 1;
				break;
			case 'Enter':
			case ' ':
				e.preventDefault();
				if (options[activeIndex]) {
					selectOption(options[activeIndex]);
				}
				break;
			case 'Escape':
				e.preventDefault();
				closeMenu(true);
				break;
			case 'Tab':
				closeMenu(false);
				break;
		}
	}

	$effect(() => {
		if (!isOpen || typeof window === 'undefined') return;

		function onDocumentClick(ev: MouseEvent) {
			if (containerRef && !containerRef.contains(ev.target as Node)) {
				closeMenu(false);
			}
		}

		document.addEventListener('mousedown', onDocumentClick);
		return () => document.removeEventListener('mousedown', onDocumentClick);
	});
</script>

<div bind:this={containerRef} class="relative flex flex-col gap-1">
	<span id={labelId} class="block text-xs font-bold text-ink-secondary">
		{label}
	</span>

	<button
		{id}
		bind:this={triggerRef}
		type="button"
		role="combobox"
		aria-labelledby={labelId}
		aria-haspopup="listbox"
		aria-expanded={isOpen}
		aria-controls={listboxId}
		aria-activedescendant={isOpen && options[activeIndex] ? `${id}-opt-${activeIndex}` : undefined}
		{disabled}
		onclick={() => (isOpen ? closeMenu(false) : openMenu())}
		onkeydown={handleTriggerKeydown}
		class={`motion-micro flex h-11 w-full items-center justify-between gap-2 rounded-2xl border bg-surface-card px-4 text-left text-sm font-semibold text-ink-primary shadow-card active:scale-[0.99] disabled:pointer-events-none disabled:opacity-50 ${
			error
				? 'border-action-destructive'
				: isOpen
					? 'border-action-primary'
					: 'border-border-hairline hover:bg-surface-subtle/60'
		}`}
	>
		<span class={`truncate ${selectedOption ? 'text-ink-primary' : 'text-ink-muted'}`}>
			{selectedOption ? selectedOption.label : placeholder}
		</span>
		<ChevronDown
			class={`h-4 w-4 shrink-0 text-ink-secondary motion-micro ${isOpen ? 'rotate-180' : ''}`}
		/>
	</button>

	{#if error}
		<p class="text-xs font-semibold text-action-destructive">{error}</p>
	{/if}

	{#if isOpen}
		<ul
			id={listboxId}
			role="listbox"
			aria-labelledby={labelId}
			class="animate-sheet-in absolute top-full right-0 left-0 z-40 mt-1.5 max-h-56 overflow-y-auto rounded-2xl border border-border-hairline bg-surface-card p-1.5 shadow-raised"
		>
			{#each options as option, index (option.value)}
				{@const isSelected = option.value === value}
				{@const isActive = index === activeIndex}
				<li
					id={`${id}-opt-${index}`}
					role="option"
					aria-selected={isSelected}
					onmouseenter={() => (activeIndex = index)}
					onclick={() => selectOption(option)}
					onkeydown={(e) => {
						if (e.key === 'Enter' || e.key === ' ') {
							e.preventDefault();
							selectOption(option);
						}
					}}
					class={`flex min-h-10 cursor-pointer items-center justify-between gap-2 rounded-lg px-3 py-2 text-sm font-semibold motion-micro ${
						isSelected
							? 'bg-action-accent-soft text-action-accent-ink'
							: isActive
								? 'bg-surface-subtle text-ink-primary'
								: 'text-ink-primary hover:bg-surface-subtle'
					}`}
				>
					<span class="truncate">{option.label}</span>
					{#if isSelected}
						<Check class="h-4 w-4 shrink-0 text-action-accent" />
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</div>
