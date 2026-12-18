import { ApiError, fetchPublicCafe } from '#lib/api/client';
import type { PublicCafeResponse } from '#lib/api/types';
import type { PageLoad } from './$types';

export type PublicCafeLoadResult =
	| { status: 'ok'; slug: string; payload: PublicCafeResponse; errorMessage: '' }
	| { status: 'not_found'; slug: string; payload: null; errorMessage: string }
	| { status: 'error'; slug: string; payload: null; errorMessage: string };

export const load: PageLoad = async ({ params, fetch }): Promise<PublicCafeLoadResult> => {
	try {
		const payload = await fetchPublicCafe(params.slug, fetch);
		return {
			status: 'ok',
			slug: params.slug,
			payload,
			errorMessage: ''
		};
	} catch (err) {
		if (err instanceof ApiError && err.status === 404) {
			return {
				status: 'not_found',
				slug: params.slug,
				payload: null,
				errorMessage: err.message
			};
		}
		return {
			status: 'error',
			slug: params.slug,
			payload: null,
			errorMessage:
				err instanceof ApiError
					? err.message
					: 'Tidak dapat terhubung ke server API MejaQR.'
		};
	}
};
