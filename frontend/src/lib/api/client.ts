import { browser } from '$app/env';
import { PUBLIC_API_URL } from '$app/env/public';
import type {
	AnalyticsEventInput,
	AnalyticsSummary,
	AuthMeResponse,
	AuthResponse,
	CafeProfile,
	Category,
	CreateCategoryInput,
	CreateMenuItemInput,
	InternalReview,
	InternalReviewInput,
	MenuItem,
	PublicCafeResponse,
	RegisterOwnerInput,
	ToggleSoldOutResponse,
	UpdateCafeInput,
	UpdateCategoryInput,
	UpdateMenuItemInput,
	UploadedImageResponse
} from '#lib/api/types';

const DEV_API_BASE = 'http://localhost:8080/api/v1';
const PROD_API_BASE = 'https://mejaqr-api-xi.vercel.app/api/v1';
const DEFAULT_API_BASE = import.meta.env.DEV ? DEV_API_BASE : PROD_API_BASE;
const TOKEN_STORAGE_KEY = 'mejaqr_owner_token';

export class ApiError extends Error {
	status: number;

	constructor(status: number, message: string) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
	}
}

export function getApiBaseUrl(): string {
	const raw = (PUBLIC_API_URL ?? '').trim().replace(/\/+$/, '');
	if (!raw) {
		return DEFAULT_API_BASE;
	}
	if (import.meta.env.PROD && (raw.includes('localhost') || raw.includes('127.0.0.1'))) {
		return PROD_API_BASE;
	}
	return raw;
}

export function getBackendOrigin(): string {
	try {
		return new URL(getApiBaseUrl()).origin;
	} catch {
		return import.meta.env.DEV ? 'http://localhost:8080' : 'https://mejaqr-api-xi.vercel.app';
	}
}

export function extractMediaAssetId(raw: string): string {
	const trimmed = raw?.trim() || '';
	if (!trimmed) return '';
	let path = trimmed;
	if (trimmed.startsWith('http://') || trimmed.startsWith('https://')) {
		try {
			path = new URL(trimmed).pathname;
		} catch {
			return '';
		}
	} else {
		path = path.split(/[?#]/)[0] ?? '';
	}
	const prefix = '/api/v1/media/';
	if (!path.startsWith(prefix)) return '';
	const id = path.slice(prefix.length);
	return /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(id) ? id : '';
}

export function resolveMediaUrl(path: string, fallback = ''): string {
	const raw = path?.trim() || fallback;
	if (!raw) return '';
	if (raw.startsWith('http://') || raw.startsWith('https://') || raw.startsWith('data:')) {
		return raw;
	}
	if (raw.startsWith('/api/') || raw.startsWith('/uploads/')) {
		return `${getBackendOrigin()}${raw}`;
	}
	return raw;
}

export function getOwnerToken(): string {
	if (!browser) return '';
	try {
		return window.localStorage.getItem(TOKEN_STORAGE_KEY) ?? '';
	} catch {
		return '';
	}
}

export function setOwnerToken(token: string): void {
	if (!browser) return;
	try {
		if (token) {
			window.localStorage.setItem(TOKEN_STORAGE_KEY, token);
		}
	} catch {
		// Ignore storage restrictions
	}
}

export function clearOwnerToken(): void {
	if (!browser) return;
	try {
		window.localStorage.removeItem(TOKEN_STORAGE_KEY);
	} catch {
		// Ignore storage restrictions
	}
}

interface RequestOptions {
	method?: 'GET' | 'POST' | 'PATCH' | 'DELETE';
	body?: unknown;
	auth?: boolean;
	fetcher?: typeof fetch;
}

async function requestJSON<T>(path: string, opts: RequestOptions = {}): Promise<T> {
	const fetcher = opts.fetcher ?? fetch;
	const headers: Record<string, string> = {};

	if (opts.body !== undefined) {
		headers['Content-Type'] = 'application/json';
	}

	if (opts.auth) {
		const token = getOwnerToken();
		if (token) {
			headers['Authorization'] = `Bearer ${token}`;
		}
	}

	let res: Response;
	try {
		res = await fetcher(`${getApiBaseUrl()}${path}`, {
			method: opts.method ?? 'GET',
			headers,
			credentials: 'same-origin',
			body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined
		});
	} catch {
		throw new ApiError(0, 'Tidak dapat terhubung ke server API MejaQR.');
	}

	if (res.status === 204) {
		return undefined as T;
	}

	const payload = await res.json().catch(() => null);
	if (!res.ok) {
		const msg =
			payload && typeof payload === 'object' && 'error' in payload && typeof payload.error === 'string'
				? payload.error
				: `Permintaan gagal (${res.status})`;
		throw new ApiError(res.status, msg);
	}

	return payload as T;
}

// --- Public Catalog Endpoints ---

export function fetchPublicCafe(
	slug: string,
	fetcher: typeof fetch = fetch
): Promise<PublicCafeResponse> {
	return requestJSON<PublicCafeResponse>(`/public/cafes/${encodeURIComponent(slug)}`, { fetcher });
}

export function submitInternalReview(
	slug: string,
	payload: InternalReviewInput,
	fetcher: typeof fetch = fetch
): Promise<{ id: string; message: string }> {
	return requestJSON<{ id: string; message: string }>(
		`/public/cafes/${encodeURIComponent(slug)}/reviews`,
		{
			method: 'POST',
			body: payload,
			fetcher
		}
	);
}

export async function trackAnalyticsEvent(
	slug: string,
	payload: AnalyticsEventInput,
	fetcher: typeof fetch = fetch
): Promise<void> {
	await requestJSON(`/public/cafes/${encodeURIComponent(slug)}/events`, {
		method: 'POST',
		body: payload,
		fetcher
	}).catch(() => {
		// Fire-and-forget analytics
	});
}

// --- Owner Auth Endpoints ---

export async function loginOwner(email: string, password: string): Promise<AuthResponse> {
	const data = await requestJSON<AuthResponse>('/auth/login', {
		method: 'POST',
		body: { email, password }
	});
	setOwnerToken(data.token);
	return data;
}

export async function registerOwner(input: RegisterOwnerInput): Promise<AuthResponse> {
	const data = await requestJSON<AuthResponse>('/auth/register', {
		method: 'POST',
		body: input
	});
	setOwnerToken(data.token);
	return data;
}

export async function logoutOwner(): Promise<void> {
	try {
		await requestJSON('/auth/logout', { method: 'POST', auth: true });
	} finally {
		clearOwnerToken();
	}
}

export function fetchAuthMe(): Promise<AuthMeResponse> {
	return requestJSON<AuthMeResponse>('/auth/me', { auth: true });
}

// --- Owner Dashboard Endpoints ---

export function fetchOwnerCafe(): Promise<CafeProfile> {
	return requestJSON<CafeProfile>('/owner/cafe', { auth: true });
}

export function updateOwnerCafe(patch: UpdateCafeInput): Promise<CafeProfile> {
	return requestJSON<CafeProfile>('/owner/cafe', {
		method: 'PATCH',
		body: patch,
		auth: true
	});
}

export function fetchOwnerCategories(): Promise<Category[]> {
	return requestJSON<Category[]>('/owner/categories', { auth: true });
}

export function createOwnerCategory(input: CreateCategoryInput): Promise<Category> {
	return requestJSON<Category>('/owner/categories', {
		method: 'POST',
		body: input,
		auth: true
	});
}

export function updateOwnerCategory(id: string, patch: UpdateCategoryInput): Promise<Category> {
	return requestJSON<Category>(`/owner/categories/${encodeURIComponent(id)}`, {
		method: 'PATCH',
		body: patch,
		auth: true
	});
}

export function deleteOwnerCategory(id: string): Promise<void> {
	return requestJSON<void>(`/owner/categories/${encodeURIComponent(id)}`, {
		method: 'DELETE',
		auth: true
	});
}

export function fetchOwnerMenuItems(): Promise<MenuItem[]> {
	return requestJSON<MenuItem[]>('/owner/menu-items', { auth: true });
}

export function createOwnerMenuItem(input: CreateMenuItemInput): Promise<MenuItem> {
	return requestJSON<MenuItem>('/owner/menu-items', {
		method: 'POST',
		body: input,
		auth: true
	});
}

export function updateOwnerMenuItem(id: string, patch: UpdateMenuItemInput): Promise<MenuItem> {
	return requestJSON<MenuItem>(`/owner/menu-items/${encodeURIComponent(id)}`, {
		method: 'PATCH',
		body: patch,
		auth: true
	});
}

export function toggleOwnerSoldOut(
	id: string,
	isSoldOut: boolean
): Promise<ToggleSoldOutResponse> {
	return requestJSON<ToggleSoldOutResponse>(
		`/owner/menu-items/${encodeURIComponent(id)}/sold-out`,
		{
			method: 'PATCH',
			body: { is_sold_out: isSoldOut },
			auth: true
		}
	);
}

export function deleteOwnerMenuItem(id: string): Promise<void> {
	return requestJSON<void>(`/owner/menu-items/${encodeURIComponent(id)}`, {
		method: 'DELETE',
		auth: true
	});
}

export async function uploadOwnerImage(
	file: File,
	type: 'menu' | 'logo' | 'promo' = 'menu'
): Promise<UploadedImageResponse> {
	const form = new FormData();
	form.append('file', file);
	form.append('type', type);

	const headers: Record<string, string> = {};
	const token = getOwnerToken();
	if (token) {
		headers['Authorization'] = `Bearer ${token}`;
	}

	let res: Response;
	try {
		res = await fetch(`${getApiBaseUrl()}/owner/uploads/image`, {
			method: 'POST',
			headers,
			credentials: 'same-origin',
			body: form
		});
	} catch {
		throw new ApiError(0, 'Gagal mengunggah gambar ke server.');
	}

	const payload = await res.json().catch(() => null);
	if (!res.ok) {
		if (res.status === 413) {
			throw new ApiError(413, 'Ukuran gambar melebihi batas maksimum 4 MB. Coba pilih file yang lebih kecil.');
		}
		const msg =
			payload && typeof payload === 'object' && 'error' in payload && typeof payload.error === 'string'
				? payload.error
				: `Upload gagal (${res.status})`;
		throw new ApiError(res.status, msg);
	}
	return payload as UploadedImageResponse;
}

export async function deleteUnusedOwnerMedia(id: string): Promise<void> {
	if (!id) return;
	await requestJSON<void>(`/owner/media/${encodeURIComponent(id)}`, {
		method: 'DELETE',
		auth: true
	}).catch(() => {
		// Best-effort orphan cleanup
	});
}

export function fetchOwnerReviews(resolved?: boolean): Promise<InternalReview[]> {
	const query = resolved === undefined ? '' : `?resolved=${resolved}`;
	return requestJSON<InternalReview[]>(`/owner/reviews${query}`, { auth: true });
}

export function resolveOwnerReview(
	id: string,
	isResolved: boolean
): Promise<{ id: string; is_resolved: boolean }> {
	return requestJSON<{ id: string; is_resolved: boolean }>(
		`/owner/reviews/${encodeURIComponent(id)}/resolve`,
		{
			method: 'PATCH',
			body: { is_resolved: isResolved },
			auth: true
		}
	);
}

export function fetchOwnerAnalytics(days = 7): Promise<AnalyticsSummary> {
	return requestJSON<AnalyticsSummary>(`/owner/analytics/summary?days=${days}`, { auth: true });
}
