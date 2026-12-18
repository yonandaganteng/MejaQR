<script lang="ts">
	import { goto } from '$app/navigation';
	import {
		AlertCircle,
		ArrowLeft,
		CheckCircle2,
		Eye,
		EyeOff,
		QrCode,
		Star,
		User
	} from '@lucide/svelte';
	import {
		ApiError,
		fetchAuthMe,
		getOwnerToken,
		loginOwner,
		registerOwner
	} from '#lib/api/client';

	let mode = $state<'login' | 'register'>('login');
	let showPassword = $state(false);

	// Login & Register fields
	let email = $state('');
	let password = $state('');
	let cafeName = $state('');
	let slug = $state('');
	let whatsappNumber = $state('');

	let loading = $state(false);
	let errorMsg = $state('');

	$effect(() => {
		if (!getOwnerToken()) return;
		fetchAuthMe()
			.then(() => goto('/dashboard'))
			.catch(() => {
				// Stay on login page if session expired
			});
	});

	function switchMode(nextMode: 'login' | 'register') {
		mode = nextMode;
		errorMsg = '';
		showPassword = false;
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorMsg = '';
		loading = true;

		try {
			if (mode === 'login') {
				await loginOwner(email.trim(), password);
			} else {
				await registerOwner({
					cafe_name: cafeName.trim(),
					slug: slug.trim() || undefined,
					whatsapp_number: whatsappNumber.trim() || undefined,
					email: email.trim(),
					password
				});
			}
			await goto('/dashboard');
		} catch (err) {
			if (err instanceof ApiError) {
				errorMsg = err.message;
			} else {
				errorMsg = 'Terjadi kesalahan saat memproses autentikasi.';
			}
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>{mode === 'login' ? 'Masuk ke Dashboard' : 'Daftar Kafe'} · MejaQR</title>
</svelte:head>

<main class="grid min-h-screen grid-cols-1 overflow-x-clip bg-surface-page lg:grid-cols-2">
	<!-- Kiri: Form Login / Register -->
	<section
		aria-label="Form Autentikasi Owner"
		class="flex flex-col justify-between px-4 py-6 sm:px-8 sm:py-8 lg:px-14 xl:px-20"
	>
		<div>
			<a
				href="/"
				class="motion-micro inline-flex min-h-10 items-center gap-1.5 rounded-full border border-border-hairline bg-surface-card px-4 py-1.5 text-xs font-bold text-ink-primary shadow-card hover:bg-surface-subtle active:scale-[0.97]"
			>
				<ArrowLeft class="h-3.5 w-3.5" />
				<span>Kembali ke Beranda</span>
			</a>
		</div>

		<div class="mx-auto my-8 w-full max-w-md">
			<!-- Ikon User dalam lingkaran lembut -->
			<div
				class="flex h-14 w-14 items-center justify-center rounded-full border border-border-hairline bg-surface-subtle text-action-primary shadow-card"
			>
				<User class="h-6 w-6" />
			</div>

			<h1 class="mt-5 text-3xl font-extrabold tracking-tight text-ink-primary sm:text-4xl">
				{mode === 'login' ? 'Masuk ke Dashboard MejaQR' : 'Daftarkan Kafe ke MejaQR'}
			</h1>
			<p class="mt-2.5 max-w-[65ch] text-sm leading-relaxed text-ink-secondary">
				{mode === 'login'
					? 'Atur daftar menu, geser stok yang habis, dan baca masukan tamu langsung dari HP.'
					: 'Bikin halaman menu digital dan QR siap cetak buat kafemu dalam hitungan menit.'}
			</p>

			{#if errorMsg}
				<div
					role="alert"
					class="animate-sheet-in mt-5 flex items-start gap-2.5 rounded-2xl border border-status-closed-border bg-status-closed-soft p-3.5 text-xs font-semibold text-status-closed-ink"
				>
					<AlertCircle class="mt-0.5 h-4 w-4 shrink-0" />
					<span>{errorMsg}</span>
				</div>
			{/if}

			<form onsubmit={handleSubmit} class="mt-6 space-y-4">
				{#if mode === 'register'}
					<div class="flex flex-col gap-1.5">
						<label for="auth-cafe-name" class="block text-xs font-bold text-ink-secondary">
							Nama Kafe *
						</label>
						<input
							id="auth-cafe-name"
							type="text"
							required
							bind:value={cafeName}
							placeholder="Contoh: Kopi Senja Kemang"
							class="motion-micro h-12 w-full rounded-2xl border border-border-hairline bg-surface-card px-4 text-sm font-semibold text-ink-primary shadow-card placeholder:text-ink-muted focus:border-action-primary"
						/>
					</div>

					<div class="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
						<div class="flex flex-col gap-1.5">
							<label for="auth-slug" class="block text-xs font-bold text-ink-secondary">
								URL Slug (opsional)
							</label>
							<input
								id="auth-slug"
								type="text"
								bind:value={slug}
								placeholder="kopi-senja"
								class="motion-micro h-12 w-full rounded-2xl border border-border-hairline bg-surface-card px-4 text-sm font-semibold text-ink-primary shadow-card placeholder:text-ink-muted focus:border-action-primary"
							/>
						</div>

						<div class="flex flex-col gap-1.5">
							<label for="auth-wa" class="block text-xs font-bold text-ink-secondary">
								No. WhatsApp (opsional)
							</label>
							<input
								id="auth-wa"
								type="text"
								bind:value={whatsappNumber}
								placeholder="6281234567890"
								class="motion-micro h-12 w-full rounded-2xl border border-border-hairline bg-surface-card px-4 text-sm font-semibold text-ink-primary shadow-card tabular-nums placeholder:text-ink-muted focus:border-action-primary"
							/>
						</div>
					</div>
				{/if}

				<div class="flex flex-col gap-1.5">
					<label for="auth-email" class="block text-xs font-bold text-ink-secondary">
						Email
					</label>
					<input
						id="auth-email"
						type="email"
						required
						autocomplete="email"
						bind:value={email}
						placeholder="owner@kopisenja.id"
						class="motion-micro h-12 w-full rounded-2xl border border-border-hairline bg-surface-card px-4 text-sm font-semibold text-ink-primary shadow-card placeholder:text-ink-muted focus:border-action-primary"
					/>
				</div>

				<div class="flex flex-col gap-1.5">
					<label for="auth-password" class="block text-xs font-bold text-ink-secondary">
						Password
					</label>
					<div class="relative">
						<input
							id="auth-password"
							type={showPassword ? 'text' : 'password'}
							required
							minlength="8"
							autocomplete={mode === 'login' ? 'current-password' : 'new-password'}
							bind:value={password}
							placeholder="Masukkan password"
							class="motion-micro h-12 w-full rounded-2xl border border-border-hairline bg-surface-card pr-12 pl-4 text-sm font-semibold text-ink-primary shadow-card placeholder:text-ink-muted focus:border-action-primary"
						/>
						<button
							type="button"
							aria-label={showPassword ? 'Sembunyikan password' : 'Tampilkan password'}
							aria-pressed={showPassword}
							onclick={() => (showPassword = !showPassword)}
							class="motion-micro absolute top-1/2 right-1.5 flex h-9 w-9 -translate-y-1/2 items-center justify-center rounded-full text-ink-muted hover:bg-surface-subtle hover:text-ink-primary"
						>
							{#if showPassword}
								<EyeOff class="h-4 w-4" />
							{:else}
								<Eye class="h-4 w-4" />
							{/if}
						</button>
					</div>
				</div>

				<button
					type="submit"
					disabled={loading}
					aria-busy={loading}
					class="motion-micro mt-2 inline-flex min-h-12 w-full items-center justify-center rounded-full bg-action-primary px-6 py-3 text-sm font-extrabold text-ink-on-dark shadow-raised hover:bg-action-primary-hover active:scale-[0.98]"
				>
					{loading
						? 'Memproses...'
						: mode === 'login'
							? 'Masuk'
							: 'Buat Akun Kafe'}
				</button>
			</form>

			<!-- Link Register / Kembali ke Login -->
			<p class="mt-6 text-center text-sm text-ink-secondary">
				{#if mode === 'login'}
					Belum mendaftarkan kafe?{' '}
					<button
						type="button"
						onclick={() => switchMode('register')}
						class="font-extrabold text-action-primary underline-offset-4 hover:underline"
					>
						Daftar gratis
					</button>
				{:else}
					Sudah punya akun kafe?{' '}
					<button
						type="button"
						onclick={() => switchMode('login')}
						class="font-extrabold text-action-primary underline-offset-4 hover:underline"
					>
						Masuk di sini
					</button>
				{/if}
			</p>
		</div>

		<p class="text-center text-xs font-semibold text-ink-muted lg:text-left">
			Powered by <span class="font-extrabold text-ink-primary">MejaQR</span>
		</p>
	</section>

	<!-- Kanan: Panel Visual / Testimoni (hanya tampil di lg: ke atas) -->
	<aside
		aria-label="Testimoni Pemilik Kafe"
		class="hidden p-6 lg:flex lg:items-stretch xl:p-10"
	>
		<div
			class="bg-latte-panel flex w-full flex-col justify-between rounded-3xl border border-border-hairline p-10 shadow-raised xl:p-12"
		>
			<div class="flex items-center justify-between gap-3">
				<span
					class="inline-flex items-center gap-2 rounded-full border border-border-hairline bg-surface-card/90 px-3.5 py-1.5 text-xs font-extrabold text-ink-primary shadow-card"
				>
					<QrCode class="h-4 w-4 text-action-primary" />
					<span>MejaQR untuk Kafe Lokal</span>
				</span>

				<span class="text-xs font-bold text-ink-secondary">
					v0.1 Katalog Digital
				</span>
			</div>

			<div class="my-auto max-w-lg py-10">
				<!-- 5 Bintang -->
				<div class="flex items-center gap-1.5" aria-label="Rating 5 dari 5 bintang">
					{#each [1, 2, 3, 4, 5] as star (star)}
						<Star class="h-5 w-5 fill-star-filled text-star-filled" />
					{/each}
				</div>

				<blockquote class="mt-6 text-2xl font-bold leading-snug tracking-tight text-ink-primary xl:text-3xl">
					"Pelanggan jadi nggak perlu zoom-zoom IG lagi buat lihat menu dan harga. Setup-nya cuma 5 menit!"
				</blockquote>

				<div class="mt-8 flex items-center gap-3.5">
					<div
						class="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-action-primary text-sm font-extrabold text-ink-on-dark shadow-card"
					>
						AR
					</div>
					<div>
						<p class="text-sm font-extrabold text-ink-primary">Alya Rahma</p>
						<p class="text-xs font-semibold text-ink-secondary">
							Pemilik Kopi Senja Kemang, Jakarta Selatan
						</p>
					</div>
				</div>
			</div>

			<div
				class="grid grid-cols-1 gap-2.5 border-t border-border-hairline pt-6 text-xs font-semibold text-ink-secondary sm:grid-cols-3"
			>
				<div class="flex items-center gap-2">
					<CheckCircle2 class="h-4 w-4 shrink-0 text-status-open-bg" />
					<span>Tanpa login pelanggan</span>
				</div>
				<div class="flex items-center gap-2">
					<CheckCircle2 class="h-4 w-4 shrink-0 text-status-open-bg" />
					<span>Toggle Sold Out 1 klik</span>
				</div>
				<div class="flex items-center gap-2">
					<CheckCircle2 class="h-4 w-4 shrink-0 text-status-open-bg" />
					<span>QR cetak PNG & SVG</span>
				</div>
			</div>
		</div>
	</aside>
</main>
